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

func setupRouter() (*chi.Mux, *handler.ProductHandler) {
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r, h
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupRouter()

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, "/products/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &createdProduct); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestGetProductByID(t *testing.T) {
	r, _ := setupRouter()

	// Create a product first
	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, "/products/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var createdProduct domain.Product
	json.Unmarshal(w.Body.Bytes(), &createdProduct)

	// Get the created product
	req, _ = http.NewRequest(http.MethodGet, "/products/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	if err := json.Unmarshal(w.Body.Bytes(), &fetchedProduct); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}
}
