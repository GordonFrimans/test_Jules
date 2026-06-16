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
	repo := repository.NewProductRepository()

	// Initialize handler
	productHandler := handler.NewProductHandler(repo)

	// Initialize router
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Mount product routes
	r.Mount("/products", productHandler.Routes())

	// Start server
	port := ":8080"
	log.Printf("Starting server on port %s...\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Could not start server: %v\n", err)
	}
}
