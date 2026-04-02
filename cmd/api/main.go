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
	// Initialize dependencies
	repo := repository.NewProductRepository()
	productHandler := handler.NewProductHandler(repo)

	// Configure router
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Set a timeout value on the request context
	r.Use(middleware.Timeout(60 * time.Second))

	// Mount product routes under /products
	r.Route("/products", func(r chi.Router) {
		productHandler.RegisterRoutes(r)
	})

	// Start server
	port := ":8080"
	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
