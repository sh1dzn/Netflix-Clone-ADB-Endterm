package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Watchlist struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"user_id" bson:"user_id"`
	MovieID   primitive.ObjectID `json:"movie_id" bson:"movie_id"`
	Movie     *Movie             `json:"movie,omitempty" bson:"-"` // Populated via lookup
	AddedAt   time.Time          `json:"added_at" bson:"added_at"`
}

type WatchlistRequest struct {
	MovieID string `json:"movie_id"`
}
