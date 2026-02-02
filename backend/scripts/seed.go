package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"netflix-backend/models"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found")
	}

	mongoURI := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("DB_NAME")

	if mongoURI == "" {
		log.Fatal("MONGODB_URI not set")
	}

	if dbName == "" {
		dbName = "netflix_db"
	}

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(dbName)
	log.Println("Connected to MongoDB")

	// Clear existing movies
	collection := db.Collection("movies")
	collection.DeleteMany(context.Background(), bson.M{})
	log.Println("Cleared existing movies")

	// Read CSV file
	csvFile, err := os.Open("../../netflix_titles.csv")
	if err != nil {
		log.Fatal("Failed to open CSV file:", err)
	}
	defer csvFile.Close()

	reader := csv.NewReader(csvFile)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal("Failed to read CSV:", err)
	}

	// Skip header
	records = records[1:]

	var movies []interface{}
	for i, record := range records {
		if len(record) < 12 {
			log.Printf("Skipping incomplete record at line %d", i+2)
			continue
		}

		// Parse release year
		releaseYear, err := strconv.Atoi(record[7])
		if err != nil {
			releaseYear = 0
		}

		// Parse cast (split by comma)
		cast := []string{}
		if record[4] != "" {
			cast = strings.Split(record[4], ",")
			for i := range cast {
				cast[i] = strings.TrimSpace(cast[i])
			}
		}

		// Parse genres (from listed_in)
		genres := []string{}
		if record[10] != "" {
			genres = strings.Split(record[10], ",")
			for i := range genres {
				genres[i] = strings.TrimSpace(genres[i])
			}
		}

		movie := models.Movie{
			ID:          primitive.NewObjectID(),
			ShowID:      record[0],
			Type:        record[1],
			Title:       record[2],
			Director:    record[3],
			Cast:        cast,
			Country:     record[5],
			DateAdded:   record[6],
			ReleaseYear: releaseYear,
			Rating:      record[8],
			Duration:    record[9],
			Genres:      genres,
			Description: record[11],
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			ViewCount:   0,
			Reviews:     []models.Review{},
		}

		movies = append(movies, movie)

		// Batch insert every 100 records
		if len(movies) >= 100 {
			_, err := collection.InsertMany(context.Background(), movies)
			if err != nil {
				log.Printf("Failed to insert batch: %v", err)
			} else {
				log.Printf("Inserted %d movies", len(movies))
			}
			movies = []interface{}{}
		}
	}

	// Insert remaining movies
	if len(movies) > 0 {
		_, err := collection.InsertMany(context.Background(), movies)
		if err != nil {
			log.Printf("Failed to insert final batch: %v", err)
		} else {
			log.Printf("Inserted %d movies", len(movies))
		}
	}

	// Create test users
	usersCollection := db.Collection("users")
	usersCollection.DeleteMany(context.Background(), bson.M{})

	// Admin user (password: admin123)
	adminPasswordHash := "$2a$10$8K1p/a0dL3.HKoqq3lUZZ.KwMvF3Km3RjJtHkHnH2kOfjVJHr.vU2"
	adminUser := bson.M{
		"_id":        primitive.NewObjectID(),
		"email":      "admin@netflix.com",
		"password":   adminPasswordHash,
		"name":       "Admin User",
		"role":       "admin",
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}
	usersCollection.InsertOne(context.Background(), adminUser)

	// Regular user (password: user123)
	userPasswordHash := "$2a$10$8K1p/a0dL3.HKoqq3lUZZ.KwMvF3Km3RjJtHkHnH2kOfjVJHr.vU2"
	regularUser := bson.M{
		"_id":        primitive.NewObjectID(),
		"email":      "user@netflix.com",
		"password":   userPasswordHash,
		"name":       "Regular User",
		"role":       "user",
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}
	usersCollection.InsertOne(context.Background(), regularUser)

	log.Println("Test users created (admin@netflix.com and user@netflix.com, both with password: admin123)")

	fmt.Println("\n✅ Database seeded successfully!")
	fmt.Println("📊 Total movies imported:", len(records))
	fmt.Println("👥 Test users created: admin@netflix.com, user@netflix.com")
	fmt.Println("🔑 Password for both: admin123")
}
