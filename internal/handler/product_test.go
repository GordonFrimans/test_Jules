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

func TestCreateProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var responseProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&responseProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if responseProduct.ID == "" {
		t.Error("Expected product ID to be generated")
	}
	if responseProduct.Name != product.Name {
		t.Errorf("Expected product name %s, got %s", product.Name, responseProduct.Name)
	}
}

func TestGetAllProducts(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestGetProductByID(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	repo.Create(product)

	req := httptest.NewRequest(http.MethodGet, "/1", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var responseProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&responseProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if responseProduct.ID != product.ID {
		t.Errorf("Expected product ID %s, got %s", product.ID, responseProduct.ID)
	}
}

func TestGetProductByIDNotFound(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/999", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestUpdateProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	repo.Create(product)

	updateProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(updateProduct)
	req := httptest.NewRequest(http.MethodPut, "/1", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	updated, _ := repo.GetByID("1")
	if updated.Name != "Updated Product" {
		t.Errorf("Expected name to be updated, got %s", updated.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	repo.Create(product)

	req := httptest.NewRequest(http.MethodDelete, "/1", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	_, err := repo.GetByID("1")
	if err == nil {
		t.Error("Expected product to be deleted")
	}
}
