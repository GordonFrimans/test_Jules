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
)

func setupTestRouter() (*repository.ProductRepository, chi.Router) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return repo, r
}

func TestProductHandler_Create(t *testing.T) {
	_, r := setupTestRouter()

	product := domain.Product{Name: "Test Product", Price: 100.0}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var created domain.Product
	json.Unmarshal(w.Body.Bytes(), &created)
	if created.ID == "" {
		t.Errorf("Expected generated ID, got empty")
	}
	if created.Name != "Test Product" {
		t.Errorf("Expected Name 'Test Product', got %s", created.Name)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	repo, r := setupTestRouter()
	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	json.Unmarshal(w.Body.Bytes(), &products)
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo, r := setupTestRouter()
	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest(http.MethodGet, "/1", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	reqNotFound := httptest.NewRequest(http.MethodGet, "/2", nil)
	wNotFound := httptest.NewRecorder()

	r.ServeHTTP(wNotFound, reqNotFound)

	if wNotFound.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, wNotFound.Code)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo, r := setupTestRouter()
	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})

	product := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest(http.MethodPut, "/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	fetched, _ := repo.GetByID("1")
	if fetched.Name != "Updated Product" {
		t.Errorf("Expected updated name 'Updated Product', got %s", fetched.Name)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo, r := setupTestRouter()
	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})

	req := httptest.NewRequest(http.MethodDelete, "/1", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	_, err := repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
