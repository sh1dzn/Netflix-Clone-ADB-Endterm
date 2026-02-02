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
)

func AddReview(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	movieID := vars["id"]

	movieObjectID, err := primitive.ObjectIDFromHex(movieID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req models.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		utils.SendError(w, http.StatusBadRequest, "Rating must be between 1 and 5")
		return
	}

	// Get user name
	usersCollection := config.DB.Collection("users")
	var user models.User
	err = usersCollection.FindOne(context.Background(), bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	review := models.Review{
		ID:        primitive.NewObjectID(),
		MovieID:   movieObjectID,
		UserID:    userID,
		UserName:  user.Name,
		Rating:    req.Rating,
		Comment:   req.Comment,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Insert review into reviews collection (referenced model)
	reviewsCollection := config.DB.Collection("reviews")
	_, err = reviewsCollection.InsertOne(context.Background(), review)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to add review")
		return
	}

	// Also add review to movie document (embedded model)
	moviesCollection := config.DB.Collection("movies")
	_, err = moviesCollection.UpdateOne(
		context.Background(),
		bson.M{"_id": movieObjectID},
		bson.M{"$push": bson.M{"reviews": review}},
	)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to update movie with review")
		return
	}

	utils.SendSuccess(w, http.StatusCreated, "Review added successfully", review)
}

func GetMovieReviews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	movieID := vars["id"]

	movieObjectID, err := primitive.ObjectIDFromHex(movieID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid movie ID")
		return
	}

	collection := config.DB.Collection("reviews")
	cursor, err := collection.Find(context.Background(), bson.M{"movie_id": movieObjectID})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch reviews")
		return
	}
	defer cursor.Close(context.Background())

	var reviews []models.Review
	if err = cursor.All(context.Background(), &reviews); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to decode reviews")
		return
	}

	utils.SendSuccess(w, http.StatusOK, "Reviews retrieved successfully", reviews)
}

func DeleteReview(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	reviewID := vars["id"]

	reviewObjectID, err := primitive.ObjectIDFromHex(reviewID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid review ID")
		return
	}

	// Get user from context
	claims := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Find the review
	collection := config.DB.Collection("reviews")
	var review models.Review
	err = collection.FindOne(context.Background(), bson.M{"_id": reviewObjectID}).Decode(&review)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Review not found")
		return
	}

	// Check if user owns the review or is admin
	if review.UserID != userID && claims.Role != "admin" {
		utils.SendError(w, http.StatusForbidden, "You don't have permission to delete this review")
		return
	}

	// Delete from reviews collection
	result, err := collection.DeleteOne(context.Background(), bson.M{"_id": reviewObjectID})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete review")
		return
	}

	if result.DeletedCount == 0 {
		utils.SendError(w, http.StatusNotFound, "Review not found")
		return
	}

	// Also remove from movie's embedded reviews using $pull
	moviesCollection := config.DB.Collection("movies")
	moviesCollection.UpdateOne(
		context.Background(),
		bson.M{"_id": review.MovieID},
		bson.M{"$pull": bson.M{"reviews": bson.M{"_id": reviewObjectID}}},
	)

	utils.SendSuccess(w, http.StatusOK, "Review deleted successfully", nil)
}
