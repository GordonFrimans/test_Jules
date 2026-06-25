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

func setupTestRouter() (*repository.ProductRepository, chi.Router) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return repo, r
}

func TestProductHandler_CreateProduct(t *testing.T) {
	_, r := setupTestRouter()

	product := domain.Product{Name: "Mouse", Price: 25.50}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if p.ID == "" {
		t.Error("expected non-empty ID")
	}
	if p.Name != "Mouse" {
		t.Errorf("expected Mouse, got %s", p.Name)
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo, r := setupTestRouter()

	p := &domain.Product{ID: "test-id", Name: "Keyboard", Price: 100}
	repo.Create(p)

	req := httptest.NewRequest(http.MethodGet, "/test-id", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestProductHandler_GetProduct_NotFound(t *testing.T) {
	_, r := setupTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
