package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler_CreateAndGet(t *testing.T) {
	// Setup
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	r.Mount("/products", NewRouter(h))

	// 1. Create Product
	newProduct := domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}
	body, _ := json.Marshal(newProduct)
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d", w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Error("Expected ID to be generated")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("Expected name %s, got %s", newProduct.Name, createdProduct.Name)
	}

	// 2. Get Product
	req, _ = http.NewRequest("GET", "/products/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("Expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}
}
