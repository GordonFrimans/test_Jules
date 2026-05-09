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

func setupTestEnvironment() (*chi.Mux, *repository.MemoryRepository) {
	repo := repository.NewMemoryRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r, repo
}

func TestProductHandler_Create(t *testing.T) {
	r, _ := setupTestEnvironment()

	p := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(p)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var resp domain.Product
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.ID == "" {
		t.Error("Expected product ID to be set")
	}
	if resp.Name != p.Name {
		t.Errorf("Expected name %s, got %s", p.Name, resp.Name)
	}
	if resp.Price != p.Price {
		t.Errorf("Expected price %f, got %f", p.Price, resp.Price)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	r, repo := setupTestEnvironment()

	p1 := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	p2 := domain.Product{ID: "2", Name: "Product 2", Price: 20.0}
	repo.Create(p1)
	repo.Create(p2)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var resp []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(resp) != 2 {
		t.Errorf("Expected 2 products, got %d", len(resp))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	r, repo := setupTestEnvironment()

	p := domain.Product{ID: "123", Name: "Test Product", Price: 50.0}
	repo.Create(p)

	req := httptest.NewRequest("GET", "/123", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var resp domain.Product
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.ID != p.ID {
		t.Errorf("Expected ID %s, got %s", p.ID, resp.ID)
	}

	// Test Not Found
	reqNotFound := httptest.NewRequest("GET", "/999", nil)
	wNotFound := httptest.NewRecorder()
	r.ServeHTTP(wNotFound, reqNotFound)

	if wNotFound.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, wNotFound.Code)
	}
}

func TestProductHandler_Update(t *testing.T) {
	r, repo := setupTestEnvironment()

	p := domain.Product{ID: "123", Name: "Old Product", Price: 50.0}
	repo.Create(p)

	updatedP := domain.Product{Name: "New Product", Price: 75.0}
	body, _ := json.Marshal(updatedP)

	req := httptest.NewRequest("PUT", "/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var resp domain.Product
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.Name != updatedP.Name {
		t.Errorf("Expected name %s, got %s", updatedP.Name, resp.Name)
	}
	if resp.Price != updatedP.Price {
		t.Errorf("Expected price %f, got %f", updatedP.Price, resp.Price)
	}
	if resp.ID != p.ID {
		t.Errorf("Expected ID %s, got %s", p.ID, resp.ID)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	r, repo := setupTestEnvironment()

	p := domain.Product{ID: "123", Name: "Test Product", Price: 50.0}
	repo.Create(p)

	req := httptest.NewRequest("DELETE", "/123", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify it's deleted
	_, err := repo.GetByID("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected error %v, got %v", domain.ErrProductNotFound, err)
	}

	// Test Not Found
	reqNotFound := httptest.NewRequest("DELETE", "/999", nil)
	wNotFound := httptest.NewRecorder()
	r.ServeHTTP(wNotFound, reqNotFound)

	if wNotFound.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, wNotFound.Code)
	}
}
