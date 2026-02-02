package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"netflix-backend/config"
	"netflix-backend/middleware"
	"netflix-backend/models"
	"netflix-backend/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func AddToHistory(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req models.HistoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	movieID, err := primitive.ObjectIDFromHex(req.MovieID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	// Check if movie exists
	moviesCollection := config.DB.Collection("movies")
	var movie models.Movie
	err = moviesCollection.FindOne(context.Background(), bson.M{"_id": movieID}).Decode(&movie)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Movie not found")
		return
	}

	// Update view count using $inc operator
	moviesCollection.UpdateOne(
		context.Background(),
		bson.M{"_id": movieID},
		bson.M{"$inc": bson.M{"view_count": 1}},
	)

	history := models.WatchHistory{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		MovieID:   movieID,
		WatchedAt: time.Now(),
		Progress:  req.Progress,
		Completed: req.Completed,
	}

	collection := config.DB.Collection("watch_history")
	_, err = collection.InsertOne(context.Background(), history)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to add to history")
		return
	}

	utils.SendSuccess(w, http.StatusCreated, "Added to history successfully", history)
}

func GetHistory(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Use aggregation pipeline to populate movie details
	collection := config.DB.Collection("watch_history")
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"user_id": userID}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "movies",
			"localField":   "movie_id",
			"foreignField": "_id",
			"as":           "movie",
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$movie",
			"preserveNullAndEmptyArrays": true,
		}}},
		{{Key: "$sort", Value: bson.M{"watched_at": -1}}},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch history")
		return
	}
	defer cursor.Close(context.Background())

	var history []models.WatchHistory
	if err = cursor.All(context.Background(), &history); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode history")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "History retrieved successfully", history)
}
