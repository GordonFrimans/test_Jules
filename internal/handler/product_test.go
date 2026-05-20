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

func setupRouter() (*chi.Mux, repository.ProductRepository) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return r, repo
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupRouter()

	reqBody := `{"name": "Test Product", "price": 99.99}`
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var product domain.Product
	if err := json.NewDecoder(w.Body).Decode(&product); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if product.Name != "Test Product" || product.Price != 99.99 {
		t.Errorf("unexpected product data: %+v", product)
	}
	if product.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}
}

func TestGetProduct(t *testing.T) {
	r, repo := setupRouter()

	// Pre-populate repo
	product := domain.Product{ID: "123", Name: "Existing Product", Price: 50.0}
	repo.Create(nil, product)

	req, _ := http.NewRequest(http.MethodGet, "/123", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var retrieved domain.Product
	if err := json.NewDecoder(w.Body).Decode(&retrieved); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if retrieved != product {
		t.Errorf("expected %+v, got %+v", product, retrieved)
	}
}

func TestGetProductNotFound(t *testing.T) {
	r, _ := setupRouter()

	req, _ := http.NewRequest(http.MethodGet, "/999", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestListProducts(t *testing.T) {
	r, repo := setupRouter()

	// Pre-populate repo
	repo.Create(nil, domain.Product{ID: "1", Name: "P1", Price: 10.0})
	repo.Create(nil, domain.Product{ID: "2", Name: "P2", Price: 20.0})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupRouter()

	// Pre-populate repo
	repo.Create(nil, domain.Product{ID: "123", Name: "Old Name", Price: 10.0})

	reqBody := `{"name": "New Name", "price": 15.0}`
	req, _ := http.NewRequest(http.MethodPut, "/123", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var product domain.Product
	if err := json.NewDecoder(w.Body).Decode(&product); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if product.Name != "New Name" || product.Price != 15.0 {
		t.Errorf("unexpected product data: %+v", product)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupRouter()

	// Pre-populate repo
	repo.Create(nil, domain.Product{ID: "123", Name: "To Delete", Price: 10.0})

	req, _ := http.NewRequest(http.MethodDelete, "/123", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify deletion
	_, err := repo.GetByID(nil, "123")
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
