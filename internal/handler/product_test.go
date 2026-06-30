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
	router := handler.Routes() // Get the sub-router

	// 1. Create a product
	productPayload := map[string]interface{}{
		"name":  "Test Product",
		"price": 99.99,
	}
	body, _ := json.Marshal(productPayload)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body)) // Path relative to sub-router
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}

	// 2. Get the product
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil) // Path relative to sub-router
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var retrievedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&retrievedProduct)
	if retrievedProduct.Name != "Test Product" {
		t.Errorf("handler returned unexpected body: got %v want %v", retrievedProduct.Name, "Test Product")
	}

	// 3. Update the product
	updatePayload := map[string]interface{}{
		"name":  "Updated Product",
		"price": 199.99,
	}
	body, _ = json.Marshal(updatePayload)
	req, _ = http.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body)) // Path relative to sub-router
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// 4. Delete the product
	req, _ = http.NewRequest("DELETE", "/"+createdProduct.ID, nil) // Path relative to sub-router
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// 5. Get the deleted product (should fail)
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil) // Path relative to sub-router
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
