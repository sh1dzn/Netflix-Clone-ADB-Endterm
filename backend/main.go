package main

import (
	"log"
	"net/http"
	"os"

	"netflix-backend/config"
	"netflix-backend/handlers"
	"netflix-backend/middleware"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Connect to MongoDB
	config.ConnectDB()

	// Initialize router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Auth routes (public)
	api.HandleFunc("/auth/register", handlers.Register).Methods("POST")
	api.HandleFunc("/auth/login", handlers.Login).Methods("POST")

	// Movie routes (public reads, protected writes)
	api.HandleFunc("/movies", handlers.GetMovies).Methods("GET")
	api.HandleFunc("/movies/{id}", handlers.GetMovieByID).Methods("GET")
	api.HandleFunc("/movies", middleware.AuthMiddleware(handlers.CreateMovie)).Methods("POST")
	api.HandleFunc("/movies/{id}", middleware.AuthMiddleware(handlers.UpdateMovie)).Methods("PUT")
	api.HandleFunc("/movies/{id}", middleware.AuthMiddleware(handlers.DeleteMovie)).Methods("DELETE")

	// Review routes
	api.HandleFunc("/movies/{id}/reviews", middleware.AuthMiddleware(handlers.AddReview)).Methods("POST")
	api.HandleFunc("/movies/{id}/reviews", handlers.GetMovieReviews).Methods("GET")
	api.HandleFunc("/reviews/{id}", middleware.AuthMiddleware(handlers.DeleteReview)).Methods("DELETE")

	// Watchlist routes (protected)
	api.HandleFunc("/watchlist", middleware.AuthMiddleware(handlers.AddToWatchlist)).Methods("POST")
	api.HandleFunc("/watchlist", middleware.AuthMiddleware(handlers.GetWatchlist)).Methods("GET")
	api.HandleFunc("/watchlist/{id}", middleware.AuthMiddleware(handlers.RemoveFromWatchlist)).Methods("DELETE")

	// Watch history routes (protected)
	api.HandleFunc("/history", middleware.AuthMiddleware(handlers.AddToHistory)).Methods("POST")
	api.HandleFunc("/history", middleware.AuthMiddleware(handlers.GetHistory)).Methods("GET")

	// Analytics routes (aggregation endpoints)
	api.HandleFunc("/analytics/popular", handlers.GetPopularMovies).Methods("GET")
	api.HandleFunc("/analytics/by-genre", handlers.GetMoviesByGenre).Methods("GET")
	api.HandleFunc("/analytics/top-rated", handlers.GetTopRatedMovies).Methods("GET")
	api.HandleFunc("/analytics/user-stats", middleware.AuthMiddleware(handlers.GetUserStats)).Methods("GET")

	// CORS configuration
	vitePort := os.Getenv("VITE_PORT")
	if vitePort == "" {
		vitePort = "5173"
	}

	allowedOrigins := []string{
		"http://localhost:" + vitePort,
		"http://localhost:5173",
		"http://localhost:3000",
	}

	c := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
