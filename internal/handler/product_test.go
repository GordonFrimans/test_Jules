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

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Test Create
	newProduct := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status created, got %d", w.Code)
	}

	var created domain.Product
	json.NewDecoder(w.Body).Decode(&created)

	if created.ID == "" {
		t.Errorf("expected generated id")
	}

	// Test Get
	req = httptest.NewRequest(http.MethodGet, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status ok, got %d", w.Code)
	}

	var retrieved domain.Product
	json.NewDecoder(w.Body).Decode(&retrieved)

	if retrieved.ID != created.ID {
		t.Errorf("expected id %s, got %s", created.ID, retrieved.ID)
	}

	// Test Update
	updateProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ = json.Marshal(updateProduct)
	req = httptest.NewRequest(http.MethodPut, "/"+created.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status ok, got %d", w.Code)
	}

	var updated domain.Product
	json.NewDecoder(w.Body).Decode(&updated)

	if updated.Name != "Updated Product" {
		t.Errorf("expected name Updated Product, got %s", updated.Name)
	}

	// Test List
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status ok, got %d", w.Code)
	}

	var list []domain.Product
	json.NewDecoder(w.Body).Decode(&list)

	if len(list) != 1 {
		t.Errorf("expected list length 1, got %d", len(list))
	}

	// Test Delete
	req = httptest.NewRequest(http.MethodDelete, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status no content, got %d", w.Code)
	}

	// Test Get after Delete
	req = httptest.NewRequest(http.MethodGet, "/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status not found, got %d", w.Code)
	}
}
