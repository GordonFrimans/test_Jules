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
	// Initialize the repository
	productRepo := repository.NewProductRepository()

	// Initialize the handler
	productHandler := handler.NewProductHandler(productRepo)

	// Setup the router
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Mount the product handlers under the /products route
	r.Mount("/products", productHandler.Routes())

	// Start the server
	log.Println("Starting server on :8080...")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
