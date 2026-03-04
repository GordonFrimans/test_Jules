package handler

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	product := domain.Product{Name: "Test Product", Price: 100}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest("POST", "/products/", bytes.NewReader(body))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	err := json.NewDecoder(w.Body).Decode(&createdProduct)
	if err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if createdProduct.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	req := httptest.NewRequest("GET", "/products/"+product.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var foundProduct domain.Product
	json.NewDecoder(w.Body).Decode(&foundProduct)

	if foundProduct.ID != product.ID {
		t.Errorf("expected ID %v, got %v", product.ID, foundProduct.ID)
	}

	// Test Not Found
	req = httptest.NewRequest("GET", "/products/"+uuid.New().String(), nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected status code %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestProductHandler_GetAllProducts(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	product1 := &domain.Product{Name: "Test 1", Price: 10}
	product2 := &domain.Product{Name: "Test 2", Price: 20}
	repo.Create(product1)
	repo.Create(product2)

	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	req := httptest.NewRequest("GET", "/products/", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	json.NewDecoder(w.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	updatedProduct := domain.Product{Name: "Updated Product", Price: 200}
	body, _ := json.Marshal(updatedProduct)
	req := httptest.NewRequest("PUT", "/products/"+product.ID.String(), bytes.NewReader(body))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var result domain.Product
	json.NewDecoder(w.Body).Decode(&result)

	if result.Name != "Updated Product" {
		t.Errorf("expected name Updated Product, got %s", result.Name)
	}
	if result.Price != 200 {
		t.Errorf("expected price 200, got %f", result.Price)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	req := httptest.NewRequest("DELETE", "/products/"+product.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify it's deleted
	_, err := repo.GetByID(product.ID)
	if err != repository.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
