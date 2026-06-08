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
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Test Create
	payload := []byte(`{"name":"Test Product","price":100.0}`)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(payload))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status code %d, got %d", http.StatusCreated, rr.Code)
	}

	var product domain.Product
	err := json.NewDecoder(rr.Body).Decode(&product)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if product.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got %s", product.Name)
	}
	if product.ID == "" {
		t.Errorf("expected product ID to not be empty")
	}

	// Test Get
	req = httptest.NewRequest("GET", "/"+product.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var gotProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&gotProduct)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if gotProduct.ID != product.ID {
		t.Errorf("expected product ID %s, got %s", product.ID, gotProduct.ID)
	}

	// Test Get Not Found
	req = httptest.NewRequest("GET", "/non-existent-id", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status code %d, got %d", http.StatusNotFound, rr.Code)
	}

	// Test List
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	err = json.NewDecoder(rr.Body).Decode(&products)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Update
	updatePayload := []byte(`{"name":"Updated Product","price":150.0}`)
	req = httptest.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(updatePayload))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var updatedProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&updatedProduct)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected product name 'Updated Product', got %s", updatedProduct.Name)
	}

	// Test Delete
	req = httptest.NewRequest("DELETE", "/"+product.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status code %d, got %d", http.StatusNoContent, rr.Code)
	}

	// Test Get after Delete
	req = httptest.NewRequest("GET", "/"+product.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status code %d, got %d", http.StatusNotFound, rr.Code)
	}
}
