package main

import (
	"log"
	"net/http"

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

	// Setup router
	r := chi.NewRouter()

	// Use middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Mount product handler on /products
	r.Route("/products", func(r chi.Router) {
		productHandler.RegisterRoutes(r)
	})

	// Start server
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
