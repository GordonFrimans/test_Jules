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
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	// Test Create
	p := domain.Product{Name: "Test Product", Price: 100.5}
	body, _ := json.Marshal(p)
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status code %d, got %d", http.StatusCreated, rr.Code)
	}

	var created domain.Product
	json.NewDecoder(rr.Body).Decode(&created)
	if created.ID == "" {
		t.Error("expected product ID to be generated")
	}

	// Test Get
	req = httptest.NewRequest("GET", "/"+created.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	// Test List
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}
	var list []domain.Product
	json.NewDecoder(rr.Body).Decode(&list)
	if len(list) != 1 {
		t.Errorf("expected 1 product, got %d", len(list))
	}

	// Test Update
	created.Name = "Updated Product"
	body, _ = json.Marshal(created)
	req = httptest.NewRequest("PUT", "/"+created.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	// Test Delete
	req = httptest.NewRequest("DELETE", "/"+created.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status code %d, got %d", http.StatusNoContent, rr.Code)
	}
}
