package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectDB() {
	mongoURI := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("DB_NAME")

	if mongoURI == "" {
		log.Fatal("MONGODB_URI not set in environment")
	}

	if dbName == "" {
		dbName = "netflix_db"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ping the database
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	DB = client.Database(dbName)
	log.Println("Connected to MongoDB successfully!")

	// Create indexes
	createIndexes()
}

func createIndexes() {
	ctx := context.Background()

	// Movies collection indexes
	moviesCollection := DB.Collection("movies")

	// Compound index for title and type
	moviesCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{
			"title": 1,
			"type":  1,
		},
	})

	// Text index for search
	moviesCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{
			"title":       "text",
			"description": "text",
			"cast":        "text",
			"director":    "text",
		},
	})

	// Index on release_year for sorting
	moviesCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"release_year": -1},
	})

	// Index on genres for filtering
	moviesCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"genres": 1},
	})

	// Users collection indexes
	usersCollection := DB.Collection("users")
	usersCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    map[string]interface{}{"email": 1},
		Options: options.Index().SetUnique(true),
	})

	// Watchlist collection indexes
	watchlistCollection := DB.Collection("watchlist")
	watchlistCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{
			"user_id":  1,
			"movie_id": 1,
		},
		Options: options.Index().SetUnique(true),
	})

	// Watch history collection indexes
	historyCollection := DB.Collection("watch_history")
	historyCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{
			"user_id":    1,
			"watched_at": -1,
		},
	})

	// Reviews collection indexes
	reviewsCollection := DB.Collection("reviews")
	reviewsCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{
			"movie_id": 1,
			"user_id":  1,
		},
	})

	log.Println("Database indexes created successfully!")
}
