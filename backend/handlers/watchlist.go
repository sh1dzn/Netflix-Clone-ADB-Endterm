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

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func AddToWatchlist(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req models.WatchlistRequest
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

	watchlist := models.Watchlist{
		ID:      primitive.NewObjectID(),
		UserID:  userID,
		MovieID: movieID,
		AddedAt: time.Now(),
	}

	collection := config.DB.Collection("watchlist")
	_, err = collection.InsertOne(context.Background(), watchlist)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			utils.SendError(w, http.StatusConflict, "Movie already in watchlist")
			return
		}
		utils.SendError(w, http.StatusInternalServerError, "Failed to add to watchlist")
		return
	}

	utils.SendSuccess(w, http.StatusCreated, "Added to watchlist successfully", watchlist)
}

func GetWatchlist(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Use aggregation pipeline to populate movie details
	collection := config.DB.Collection("watchlist")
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
		{{Key: "$sort", Value: bson.M{"added_at": -1}}},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch watchlist")
		return
	}
	defer cursor.Close(context.Background())

	var watchlist []models.Watchlist
	if err = cursor.All(context.Background(), &watchlist); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode watchlist")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Watchlist retrieved successfully", watchlist)
}

func RemoveFromWatchlist(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid watchlist ID")
		return
	}

	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Delete only if it belongs to the user
	collection := config.DB.Collection("watchlist")
	result, err := collection.DeleteOne(context.Background(), bson.M{
		"_id":     objectID,
		"user_id": userID,
	})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to remove from watchlist")
		return
	}

	if result.DeletedCount == 0 {
		utils.SendError(w, http.StatusNotFound, "Watchlist item not found")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Removed from watchlist successfully", nil)
}
