package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	r.Mount("/", h.Routes()) // Mount at root for sub-router testing

	// 1. Create Product
	newProduct := domain.Product{Name: "Laptop", Price: 999.99}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Fatalf("expected product ID to be generated")
	}

	// 2. Get All Products
	req = httptest.NewRequest("GET", "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	json.NewDecoder(w.Body).Decode(&products)
	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}

	// 3. Get Product By ID
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Fatalf("expected product ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}

	// 4. Update Product
	updatedProduct := domain.Product{Name: "Laptop Pro", Price: 1299.99}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Verify update in repo
	prod, _ := repo.GetByID(context.Background(), createdProduct.ID)
	if prod.Name != "Laptop Pro" {
		t.Fatalf("expected name to be Laptop Pro, got %s", prod.Name)
	}

	// 5. Delete Product
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify deletion
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
