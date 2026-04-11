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
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Router()

	// 1. Test Create
	newProduct := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Error("expected non-empty ID")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("expected name %s, got %s", newProduct.Name, createdProduct.Name)
	}
	if createdProduct.Price != newProduct.Price {
		t.Errorf("expected price %f, got %f", newProduct.Price, createdProduct.Price)
	}

	// 2. Test Get
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}

	// 3. Test List
	req = httptest.NewRequest("GET", "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var productList []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&productList); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(productList) != 1 {
		t.Errorf("expected 1 product, got %d", len(productList))
	}

	// 4. Test Update
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.99}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Verify update in repo
	p, err := repo.GetByID(context.Background(), createdProduct.ID)
	if err != nil {
		t.Fatalf("failed to get updated product from repo: %v", err)
	}
	if p.Name != updatedProduct.Name {
		t.Errorf("expected updated name %s, got %s", updatedProduct.Name, p.Name)
	}

	// 5. Test Delete
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify delete in repo
	_, err = repo.GetByID(context.Background(), createdProduct.ID)
	if err == nil {
		t.Error("expected error getting deleted product, got nil")
	}
}
