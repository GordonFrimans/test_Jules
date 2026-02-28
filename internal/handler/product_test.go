package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/handler"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func setupRouter() (*chi.Mux, *repository.MemoryProductRepository) {
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	r := chi.NewRouter()
	h.SetupRoutes(r)
	return r, repo
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupRouter()

	product := map[string]interface{}{
		"name":  "Test Product",
		"price": 9.99,
	}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/products/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var p domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if p.Name != "Test Product" || p.Price != 9.99 {
		t.Errorf("Unexpected product data: %+v", p)
	}
	if p.ID == "" {
		t.Errorf("Expected product ID to be set")
	}
}

func TestGetAllProducts(t *testing.T) {
	r, repo := setupRouter()

	repo.Create(&domain.Product{Name: "P1", Price: 1.0})
	repo.Create(&domain.Product{Name: "P2", Price: 2.0})

	req, _ := http.NewRequest("GET", "/products/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &products); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestGetProduct(t *testing.T) {
	r, repo := setupRouter()

	p := &domain.Product{Name: "P1", Price: 1.0}
	repo.Create(p)

	req, _ := http.NewRequest("GET", "/products/"+p.ID, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var respProduct domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &respProduct); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if respProduct.ID != p.ID || respProduct.Name != p.Name {
		t.Errorf("Unexpected product: %+v", respProduct)
	}
}

func TestGetProductNotFound(t *testing.T) {
	r, _ := setupRouter()

	req, _ := http.NewRequest("GET", "/products/invalid-id", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupRouter()

	p := &domain.Product{Name: "P1", Price: 1.0}
	repo.Create(p)

	updateData := map[string]interface{}{
		"name":  "Updated P1",
		"price": 2.5,
	}
	body, _ := json.Marshal(updateData)

	req, _ := http.NewRequest("PUT", "/products/"+p.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var updatedProduct domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &updatedProduct); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if updatedProduct.Name != "Updated P1" || updatedProduct.Price != 2.5 {
		t.Errorf("Unexpected product data: %+v", updatedProduct)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupRouter()

	p := &domain.Product{Name: "P1", Price: 1.0}
	repo.Create(p)

	req, _ := http.NewRequest("DELETE", "/products/"+p.ID, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify it's deleted
	_, err := repo.GetByID(p.ID)
	if err != repository.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
