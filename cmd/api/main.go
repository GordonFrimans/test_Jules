package main

import (
	"crud-app/internal/handler"
	"crud-app/internal/repository"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize repository
	repo := repository.NewProductRepository()

	// Initialize handler
	productHandler := handler.NewProductHandler(repo)

	// Setup Chi router
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Mount the product handlers under /products
	r.Route("/products", func(r chi.Router) {
		productHandler.RegisterRoutes(r)
	})

	// Start the server
	port := 8080
	fmt.Printf("Server starting on port %d...\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), r); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}
