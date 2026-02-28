package main

import (
	"log"
	"net/http"
	"time"

	"crud-app/internal/handler"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize Repository
	productRepo := repository.NewMemoryProductRepository()

	// Initialize Handler
	productHandler := handler.NewProductHandler(productRepo)

	// Initialize Router
	r := chi.NewRouter()

	// Basic Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Register Routes
	productHandler.SetupRoutes(r)

	// Start Server
	port := ":8080"
	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Could not start server: %s\n", err.Error())
	}
}
