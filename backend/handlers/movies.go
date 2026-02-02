package handlers

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"time"

	"netflix-backend/config"
	"netflix-backend/models"
	"netflix-backend/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetMovies(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 {
		limit = 20
	}

	movieType := query.Get("type")
	genre := query.Get("genre")
	country := query.Get("country")
	releaseYear, _ := strconv.Atoi(query.Get("release_year"))
	search := query.Get("search")
	sortBy := query.Get("sort_by")
	sortOrder := query.Get("sort_order")

	// Build filter
	filter := bson.M{}
	if movieType != "" {
		filter["type"] = movieType
	}
	if genre != "" {
		filter["genres"] = genre
	}
	if country != "" {
		filter["country"] = bson.M{"$regex": country, "$options": "i"}
	}
	if releaseYear > 0 {
		filter["release_year"] = releaseYear
	}
	if search != "" {
		filter["$or"] = []bson.M{
			{"title": bson.M{"$regex": search, "$options": "i"}},
			{"description": bson.M{"$regex": search, "$options": "i"}},
			{"cast": bson.M{"$regex": search, "$options": "i"}},
			{"director": bson.M{"$regex": search, "$options": "i"}},
		}
	}

	// Build sort
	sort := bson.D{}
	if sortBy != "" {
		order := 1
		if sortOrder == "desc" {
			order = -1
		}
		sort = append(sort, bson.E{Key: sortBy, Value: order})
	} else {
		sort = append(sort, bson.E{Key: "release_year", Value: -1})
	}

	// Query database
	collection := config.DB.Collection("movies")
	ctx := context.Background()

	// Count total documents
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to count movies")
		return
	}

	// Find movies with pagination
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(sort)

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch movies")
		return
	}
	defer cursor.Close(ctx)

	var movies []models.Movie
	if err = cursor.All(ctx, &movies); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode movies")
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	response := models.MovieResponse{
		Movies:     movies,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	utils.SendSuccess(w, http.StatusOK, "Movies retrieved successfully", response)
}

func GetMovieByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	collection := config.DB.Collection("movies")
	var movie models.Movie
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&movie)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Movie not found")
		return
	}

	// Fetch reviews for this movie
	reviewsCollection := config.DB.Collection("reviews")
	cursor, err := reviewsCollection.Find(context.Background(), bson.M{"movie_id": objectID})
	if err == nil {
		var reviews []models.Review
		cursor.All(context.Background(), &reviews)
		movie.Reviews = reviews
		cursor.Close(context.Background())
	}

	utils.SendSuccess(w, http.StatusOK, "Movie retrieved successfully", movie)
}

func CreateMovie(w http.ResponseWriter, r *http.Request) {
	var movie models.Movie
	if err := json.NewDecoder(r.Body).Decode(&movie); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	movie.ID = primitive.NewObjectID()
	movie.CreatedAt = time.Now()
	movie.UpdatedAt = time.Now()
	movie.ViewCount = 0

	collection := config.DB.Collection("movies")
	_, err := collection.InsertOne(context.Background(), movie)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create movie")
		return
	}

	utils.SendSuccess(w, http.StatusCreated, "Movie created successfully", movie)
}

func UpdateMovie(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	var updates bson.M
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Use $set operator for updates
	updates["updated_at"] = time.Now()
	update := bson.M{"$set": updates}

	collection := config.DB.Collection("movies")
	result, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		update,
	)

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to update movie")
		return
	}

	if result.MatchedCount == 0 {
		utils.SendError(w, http.StatusNotFound, "Movie not found")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Movie updated successfully", nil)
}

func DeleteMovie(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	collection := config.DB.Collection("movies")
	result, err := collection.DeleteOne(context.Background(), bson.M{"_id": objectID})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete movie")
		return
	}

	if result.DeletedCount == 0 {
		utils.SendError(w, http.StatusNotFound, "Movie not found")
		return
	}

	// Also delete related reviews, watchlist entries, and history
	config.DB.Collection("reviews").DeleteMany(context.Background(), bson.M{"movie_id": objectID})
	config.DB.Collection("watchlist").DeleteMany(context.Background(), bson.M{"movie_id": objectID})
	config.DB.Collection("watch_history").DeleteMany(context.Background(), bson.M{"movie_id": objectID})

	utils.SendSuccess(w, http.StatusOK, "Movie deleted successfully", nil)
}
