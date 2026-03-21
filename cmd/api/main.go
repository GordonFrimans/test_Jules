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
	// Initialize repository
	repo := repository.NewInMemoryProductRepository()

	// Initialize handler
	productHandler := handler.NewProductHandler(repo)

	// Set up router
	r := chi.NewRouter()

	// Add middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Mount product handler under /products
	r.Mount("/products", productHandler.Routes())

	// Start server
	log.Println("Starting server on :8080...")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
