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

func setupTestHandler() (*ProductHandler, chi.Router) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return h, r
}

func TestCreateProduct(t *testing.T) {
	_, r := setupTestHandler()

	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)

	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Error("Expected ID to be set")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestGetAllProducts(t *testing.T) {
	h, r := setupTestHandler()

	// Add a product manually
	h.repo.Create(domain.Product{Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	json.NewDecoder(w.Body).Decode(&products)

	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}
}

func TestGetProductByID(t *testing.T) {
	h, r := setupTestHandler()

	createdProduct, _ := h.repo.Create(domain.Product{Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var product domain.Product
	json.NewDecoder(w.Body).Decode(&product)

	if product.ID != createdProduct.ID {
		t.Errorf("Expected ID %s, got %s", createdProduct.ID, product.ID)
	}
}

func TestUpdateProduct(t *testing.T) {
	h, r := setupTestHandler()

	createdProduct, _ := h.repo.Create(domain.Product{Name: "Product 1", Price: 10.0})

	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req := httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var product domain.Product
	json.NewDecoder(w.Body).Decode(&product)

	if product.Name != updatedProduct.Name {
		t.Errorf("Expected Name %s, got %s", updatedProduct.Name, product.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	h, r := setupTestHandler()

	createdProduct, _ := h.repo.Create(domain.Product{Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify deletion
	_, err := h.repo.GetByID(createdProduct.ID)
	if err == nil {
		t.Error("Expected error getting deleted product")
	}
}
