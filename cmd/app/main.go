package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"go-otp-auth/internal/api/handlers"
	"go-otp-auth/internal/auth"
	"go-otp-auth/internal/config"
	"go-otp-auth/internal/middleware"
	"go-otp-auth/internal/store"
	"go-otp-auth/internal/user"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("could not load configuration: %v", err)
	}

	var appStore *store.Store
	for i := 0; i < 5; i++ {
		appStore, err = store.New(cfg)
		if err == nil {
			break
		}
		log.Printf("failed to connect to data stores (attempt %d/5): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("could not connect to data stores after multiple attempts: %v", err)
	}
	log.Println("Successfully connected to database and redis!")

	// --- Initialize Layers ---
	userRepo := user.NewRepository(appStore.DB)
	authService := auth.NewService(userRepo, appStore.Redis, cfg)
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userRepo)

	// --- Set up Router ---
	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	// --- API Routes ---
	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/request-otp", authHandler.RequestOTP)
			r.Post("/verify-otp", authHandler.VerifyOTP)
		})

		// Protected user routes
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.Get("/me", userHandler.GetMe)
			r.Get("/", userHandler.ListUsers)
			r.Get("/{id}", userHandler.GetUserByID)
		})
	})

	// --- Static File Server for Docs ---
	// This serves the Swagger UI from the /docs endpoint
	fileServer := http.FileServer(http.Dir("./docs"))
	r.Handle("/docs*", http.StripPrefix("/docs", fileServer))
	// Also serve the openapi.yaml at the root of the file server for the UI to fetch
	r.Handle("/openapi.yaml", http.FileServer(http.Dir("./docs")))

	// --- Start Server ---
	serverAddr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("Server starting on port %s...", cfg.AppPort)
	log.Printf("API documentation available at http://localhost:%s/docs/", cfg.AppPort) // Friendly log message

	if err := http.ListenAndServe(serverAddr, r); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
