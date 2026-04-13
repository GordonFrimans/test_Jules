package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes() // Testing directly against the sub-router

	// 1. Create a Product
	newProduct := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %v, got %v", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("expected name %v, got %v", newProduct.Name, createdProduct.Name)
	}
	if createdProduct.Price != newProduct.Price {
		t.Errorf("expected price %v, got %v", newProduct.Price, createdProduct.Price)
	}

	// 2. Get the created product
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %v, got %v", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %v, got %v", createdProduct.ID, fetchedProduct.ID)
	}

	// 3. Update the product
	updatedProduct := domain.Product{Name: "Updated Product", Price: 149.99}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest(http.MethodPut, "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %v, got %v", http.StatusOK, w.Code)
	}

	// Verify update via Get
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.Name != updatedProduct.Name {
		t.Errorf("expected name %v, got %v", updatedProduct.Name, fetchedProduct.Name)
	}

	// 4. Get all products
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %v, got %v", http.StatusOK, w.Code)
	}

	var allProducts []domain.Product
	json.NewDecoder(w.Body).Decode(&allProducts)
	if len(allProducts) != 1 {
		t.Errorf("expected 1 product, got %v", len(allProducts))
	}

	// 5. Delete the product
	req = httptest.NewRequest(http.MethodDelete, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %v, got %v", http.StatusNoContent, w.Code)
	}

	// Verify deletion via Get
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %v, got %v", http.StatusNotFound, w.Code)
	}
}
