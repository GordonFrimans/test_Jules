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

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	// Create
	createReqBody, _ := json.Marshal(domain.Product{Name: "Test Product", Price: 10.5})
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(createReqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)

	if createdProduct.Name != "Test Product" || createdProduct.Price != 10.5 || createdProduct.ID == "" {
		t.Errorf("Unexpected created product: %+v", createdProduct)
	}

	// Read All
	req, _ = http.NewRequest("GET", "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	json.NewDecoder(w.Body).Decode(&products)
	if len(products) != 1 || products[0].ID != createdProduct.ID {
		t.Errorf("Unexpected products: %+v", products)
	}

	// Read One
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("Unexpected fetched product: %+v", fetchedProduct)
	}

	// Update
	updateReqBody, _ := json.Marshal(domain.Product{Name: "Updated Product", Price: 20.0})
	req, _ = http.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(updateReqBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var updatedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&updatedProduct)
	if updatedProduct.Name != "Updated Product" || updatedProduct.Price != 20.0 {
		t.Errorf("Unexpected updated product: %+v", updatedProduct)
	}

	// Delete
	req, _ = http.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify Deleted
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, w.Code)
	}
}
