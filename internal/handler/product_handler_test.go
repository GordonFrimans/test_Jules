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
	router := h.Routes()

	// Test Create
	createReqBody := CreateProductRequest{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(createReqBody)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.Name != "Test Product" || createdProduct.Price != 10.99 {
		t.Errorf("Expected created product to have name 'Test Product' and price 10.99, got %v", createdProduct)
	}

	// Test GetAll
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// Test GetByID
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	// Test Update
	updateReqBody := UpdateProductRequest{Name: "Updated Product", Price: 15.99}
	body, _ = json.Marshal(updateReqBody)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	// Test Delete
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, rr.Code)
	}

	// Verify Deletion
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, rr.Code)
	}
}
