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

func TestProductCRUD(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	// 1. List empty products
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// 2. Create product
	productData := map[string]interface{}{
		"name":  "Test Product",
		"price": 99.99,
	}
	body, _ := json.Marshal(productData)
	req = httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if createdProduct.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got %v", createdProduct.Name)
	}

	// 3. Get created product
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// 4. Update product
	updateData := map[string]interface{}{
		"name":  "Updated Product",
		"price": 109.99,
	}
	body, _ = json.Marshal(updateData)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&updatedProduct)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected product name 'Updated Product', got %v", updatedProduct.Name)
	}

	// 5. Delete product
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// 6. Get deleted product (should be 404)
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
