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

func TestProductHandler(t *testing.T) {
	repo := repository.NewMemoryRepository()
	handler := NewProductHandler(repo)

	r := chi.NewRouter()
	r.Route("/", handler.RegisterRoutes)

	// Test Create
	newProduct := domain.Product{Name: "Monitor", Price: 300.0}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var created domain.Product
	json.NewDecoder(w.Body).Decode(&created)
	if created.ID == "" {
		t.Error("expected non-empty ID")
	}
	if created.Name != newProduct.Name {
		t.Errorf("expected name %s, got %s", newProduct.Name, created.Name)
	}

	// Test GetByID
	req = httptest.NewRequest(http.MethodGet, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var fetched domain.Product
	json.NewDecoder(w.Body).Decode(&fetched)
	if fetched.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, fetched.ID)
	}

	// Test GetAll
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var all []domain.Product
	json.NewDecoder(w.Body).Decode(&all)
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Test Update
	created.Name = "Curved Monitor"
	body, _ = json.Marshal(created)
	req = httptest.NewRequest(http.MethodPut, "/"+created.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var updated domain.Product
	json.NewDecoder(w.Body).Decode(&updated)
	if updated.Name != "Curved Monitor" {
		t.Errorf("expected Curved Monitor, got %s", updated.Name)
	}

	// Test Delete
	req = httptest.NewRequest(http.MethodDelete, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	// Test GetByID NotFound after delete
	req = httptest.NewRequest(http.MethodGet, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
