package handlers

import (
	"context"
	"net/http"

	"netflix-backend/config"
	"netflix-backend/middleware"
	"netflix-backend/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// GetPopularMovies returns most watched movies using aggregation
func GetPopularMovies(w http.ResponseWriter, r *http.Request) {
	collection := config.DB.Collection("movies")

	// Multi-stage aggregation pipeline
	pipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"view_count": -1}}},
		{{Key: "$limit", Value: 10}},
		{{Key: "$project", Value: bson.M{
			"_id":          1,
			"title":        1,
			"type":         1,
			"release_year": 1,
			"view_count":   1,
			"rating":       1,
			"genres":       1,
		}}},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch popular movies")
		return
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err = cursor.All(context.Background(), &results); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode results")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Popular movies retrieved successfully", results)
}

// GetMoviesByGenre returns movie count and average rating by genre using aggregation
func GetMoviesByGenre(w http.ResponseWriter, r *http.Request) {
	collection := config.DB.Collection("movies")

	// Complex aggregation pipeline with $unwind, $group, and $sort
	pipeline := mongo.Pipeline{
		{{Key: "$unwind", Value: "$genres"}},
		{{Key: "$group", Value: bson.M{
			"_id":           "$genres",
			"count":         bson.M{"$sum": 1},
			"total_views":   bson.M{"$sum": "$view_count"},
			"avg_views":     bson.M{"$avg": "$view_count"},
			"latest_year":   bson.M{"$max": "$release_year"},
			"earliest_year": bson.M{"$min": "$release_year"},
		}}},
		{{Key: "$sort", Value: bson.M{"count": -1}}},
		{{Key: "$project", Value: bson.M{
			"genre":         "$_id",
			"_id":           0,
			"count":         1,
			"total_views":   1,
			"avg_views":     1,
			"latest_year":   1,
			"earliest_year": 1,
		}}},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch genre statistics")
		return
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err = cursor.All(context.Background(), &results); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode results")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Genre statistics retrieved successfully", results)
}

// GetTopRatedMovies returns top rated movies based on reviews using aggregation
func GetTopRatedMovies(w http.ResponseWriter, r *http.Request) {
	collection := config.DB.Collection("reviews")

	// Aggregation pipeline with $lookup, $group, and filtering
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id":          "$movie_id",
			"avg_rating":   bson.M{"$avg": "$rating"},
			"review_count": bson.M{"$sum": 1},
		}}},
		{{Key: "$match", Value: bson.M{
			"review_count": bson.M{"$gte": 3}, // Minimum 3 reviews
		}}},
		{{Key: "$sort", Value: bson.M{"avg_rating": -1}}},
		{{Key: "$limit", Value: 10}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "movies",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "movie",
		}}},
		{{Key: "$unwind", Value: "$movie"}},
		{{Key: "$project", Value: bson.M{
			"movie_id":     "$_id",
			"title":        "$movie.title",
			"type":         "$movie.type",
			"release_year": "$movie.release_year",
			"avg_rating":   1,
			"review_count": 1,
			"genres":       "$movie.genres",
		}}},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch top rated movies")
		return
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err = cursor.All(context.Background(), &results); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode results")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Top rated movies retrieved successfully", results)
}

// GetUserStats returns user's watching statistics using aggregation
func GetUserStats(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Aggregate watch history
	historyCollection := config.DB.Collection("watch_history")
	historyPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"user_id": userID}}},
		{{Key: "$group", Value: bson.M{
			"_id":            nil,
			"total_watched":  bson.M{"$sum": 1},
			"total_completed": bson.M{"$sum": bson.M{"$cond": []interface{}{"$completed", 1, 0}}},
		}}},
	}

	var historyStats []bson.M
	cursor, err := historyCollection.Aggregate(context.Background(), historyPipeline)
	if err == nil {
		cursor.All(context.Background(), &historyStats)
		cursor.Close(context.Background())
	}

	// Aggregate watchlist count
	watchlistCollection := config.DB.Collection("watchlist")
	watchlistCount, _ := watchlistCollection.CountDocuments(context.Background(), bson.M{"user_id": userID})

	// Aggregate reviews
	reviewsCollection := config.DB.Collection("reviews")
	reviewsPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"user_id": userID}}},
		{{Key: "$group", Value: bson.M{
			"_id":        nil,
			"total":      bson.M{"$sum": 1},
			"avg_rating": bson.M{"$avg": "$rating"},
		}}},
	}

	var reviewsStats []bson.M
	cursor2, err := reviewsCollection.Aggregate(context.Background(), reviewsPipeline)
	if err == nil {
		cursor2.All(context.Background(), &reviewsStats)
		cursor2.Close(context.Background())
	}

	// Compile results
	result := bson.M{
		"watchlist_count": watchlistCount,
		"history":         bson.M{},
		"reviews":         bson.M{},
	}

	if len(historyStats) > 0 {
		result["history"] = historyStats[0]
	}

	if len(reviewsStats) > 0 {
		result["reviews"] = reviewsStats[0]
	}

	utils.SendSuccess(w, http.StatusOK, "User statistics retrieved successfully", result)
}
