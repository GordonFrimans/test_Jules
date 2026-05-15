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
	repo := repository.NewMemoryRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Test Create Product
	p := domain.Product{Name: "Test Product", Price: 15.5}
	body, _ := json.Marshal(p)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if createdProduct.Name != "Test Product" {
		t.Errorf("expected Test Product, got %v", createdProduct.Name)
	}

	// Test Get Product
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %v, got %v", createdProduct.ID, fetchedProduct.ID)
	}

	// Test Get Product Not Found
	req, _ = http.NewRequest("GET", "/non-existent-id", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	// Test List Products
	req, _ = http.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}

	// Test Update Product
	createdProduct.Name = "Updated Product"
	body, _ = json.Marshal(createdProduct)
	req, _ = http.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&updatedProduct)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected Updated Product, got %v", updatedProduct.Name)
	}

	// Test Update Product Not Found
	req, _ = http.NewRequest("PUT", "/non-existent-id", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	// Test Delete Product
	req, _ = http.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Test Delete Product Not Found
	req, _ = http.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
