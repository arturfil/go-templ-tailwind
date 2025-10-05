package main

import (
	"fmt"
	"fullstack-url-manager/services"
	"fullstack-url-manager/services/session"
	"fullstack-url-manager/services/urls"
	"fullstack-url-manager/services/users"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Get configuration
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	// Initialize database
	db, err := services.NewDB(databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisURL,
		DB:   0,
	})
	defer redisClient.Close()

	// Initialize stores
	urlStore := urls.NewStore(db.Pool)
	userStore := users.NewStore(db.Pool)
	sessionStore := session.NewRedisStore(redisClient)

	// Initialize handlers
	userHandler := users.NewHandler(userStore, sessionStore)
	urlHandler := urls.NewHandler(urlStore, userStore, userHandler.GetUserIDFromSession)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	// Routes
	// Auth routes
	r.Get("/login", userHandler.HandleLoginPage)
	r.Post("/login", userHandler.HandleLogin)
	r.Get("/signup", userHandler.HandleSignupPage)
	r.Post("/signup", userHandler.HandleSignup)
	r.Post("/logout", userHandler.HandleLogout)

	// URL routes
	r.Get("/", urlHandler.HandleIndex)
	r.Post("/urls", urlHandler.HandleCreate)
	r.Get("/urls/{id}", urlHandler.HandleGet)
	r.Post("/urls/{id}/update", urlHandler.HandleUpdate)
	r.Post("/urls/{id}/delete", urlHandler.HandleDelete)

	// Static files
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
