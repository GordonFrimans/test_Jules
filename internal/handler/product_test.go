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
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Test Create
	p := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(p)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status created, got %d", rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Error("expected product ID to be generated")
	}
	if createdProduct.Name != p.Name {
		t.Errorf("expected name %s, got %s", p.Name, createdProduct.Name)
	}

	// Test Get
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", rr.Code)
	}

	// Test Update
	createdProduct.Name = "Updated Product"
	body, _ = json.Marshal(createdProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", rr.Code)
	}

	var updatedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&updatedProduct)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected name Updated Product, got %s", updatedProduct.Name)
	}

	// Test List
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", rr.Code)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Delete
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status no content, got %d", rr.Code)
	}

	// Verify Delete
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status not found, got %d", rr.Code)
	}
}
