package main

import (
	"fmt"
	"net/http"

	"crud-app/internal/handler"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	repo := repository.NewMemoryRepository()
	productHandler := handler.NewProductHandler(repo)

	r.Mount("/products", productHandler.Routes())

	fmt.Println("Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}
