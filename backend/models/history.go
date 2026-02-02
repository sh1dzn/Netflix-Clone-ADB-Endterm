package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WatchHistory struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID     primitive.ObjectID `json:"user_id" bson:"user_id"`
	MovieID    primitive.ObjectID `json:"movie_id" bson:"movie_id"`
	Movie      *Movie             `json:"movie,omitempty" bson:"-"` // Populated via lookup
	WatchedAt  time.Time          `json:"watched_at" bson:"watched_at"`
	Progress   int                `json:"progress" bson:"progress"` // percentage watched
	Completed  bool               `json:"completed" bson:"completed"`
}

type HistoryRequest struct {
	MovieID   string `json:"movie_id"`
	Progress  int    `json:"progress"`
	Completed bool   `json:"completed"`
}
