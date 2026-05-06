package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"crud-app/internal/handler"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize the repository
	repo := repository.NewInMemoryProductRepository()

	// Initialize the handler
	productHandler := handler.NewProductHandler(repo)

	// Set up the router
	r := chi.NewRouter()

	// Add standard middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Mount the product handler under the /products path
	r.Mount("/products", productHandler.Routes())

	port := "8080"
	log.Printf("Starting server on port %s...", port)

	// Start the server in a goroutine
	go func() {
		if err := http.ListenAndServe(":"+port, r); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on port %s: %v", port, err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server gracefully shutting down...")
}
