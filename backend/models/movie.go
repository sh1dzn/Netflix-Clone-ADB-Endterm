package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Movie struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	ShowID      string             `json:"show_id" bson:"show_id"`
	Type        string             `json:"type" bson:"type"` // "Movie" or "TV Show"
	Title       string             `json:"title" bson:"title"`
	Director    string             `json:"director" bson:"director"`
	Cast        []string           `json:"cast" bson:"cast"`
	Country     string             `json:"country" bson:"country"`
	DateAdded   string             `json:"date_added" bson:"date_added"`
	ReleaseYear int                `json:"release_year" bson:"release_year"`
	Rating      string             `json:"rating" bson:"rating"` // PG, R, TV-MA, etc.
	Duration    string             `json:"duration" bson:"duration"`
	Genres      []string           `json:"genres" bson:"genres"` // parsed from listed_in
	Description string             `json:"description" bson:"description"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
	ViewCount   int                `json:"view_count" bson:"view_count"`
	// Embedded reviews (for demonstration of embedded documents)
	Reviews []Review `json:"reviews,omitempty" bson:"reviews,omitempty"`
}

type MovieQueryParams struct {
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
	Type        string `json:"type"`
	Genre       string `json:"genre"`
	Country     string `json:"country"`
	ReleaseYear int    `json:"release_year"`
	Search      string `json:"search"`
	SortBy      string `json:"sort_by"`
	SortOrder   string `json:"sort_order"`
}

type MovieResponse struct {
	Movies     []Movie `json:"movies"`
	Total      int64   `json:"total"`
	Page       int     `json:"page"`
	Limit      int     `json:"limit"`
	TotalPages int     `json:"total_pages"`
}
