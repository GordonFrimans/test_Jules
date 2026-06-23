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
	router := h.Routes()

	// 1. Test Create
	newProduct := domain.Product{
		Name:  "Test Product",
		Price: 19.99,
	}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status %v, got %v", http.StatusCreated, rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be generated")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("expected name %v, got %v", newProduct.Name, createdProduct.Name)
	}

	// 2. Test GetByID
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %v, got %v", createdProduct.ID, fetchedProduct.ID)
	}

	// 3. Test GetAll
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}

	// 4. Test Update
	updatedProduct := domain.Product{
		Name:  "Updated Product",
		Price: 29.99,
	}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
	}

	// Verify Update
	got, _ := repo.GetByID(context.Background(), createdProduct.ID)
	if got.Name != updatedProduct.Name {
		t.Errorf("expected name %v, got %v", updatedProduct.Name, got.Name)
	}

	// 5. Test Delete
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status %v, got %v", http.StatusNoContent, rr.Code)
	}

	// Verify Delete
	_, err := repo.GetByID(context.Background(), createdProduct.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
