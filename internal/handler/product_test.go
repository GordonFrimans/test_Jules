package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/handler"
	"crud-app/internal/repository"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)
	router := h.Routes()

	// 1. Create a product
	productPayload := map[string]interface{}{
		"name":  "Test Product",
		"price": 99.99,
	}
	body, _ := json.Marshal(productPayload)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Expected status code %d, got %d", http.StatusCreated, rr.Code)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if createdProduct.Name != "Test Product" {
		t.Errorf("Expected product name 'Test Product', got %s", createdProduct.Name)
	}
	if createdProduct.ID == "" {
		t.Error("Expected generated product ID, got empty string")
	}

	productID := createdProduct.ID

	// 2. Get the product
	req = httptest.NewRequest("GET", "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if fetchedProduct.ID != productID {
		t.Errorf("Expected ID %s, got %s", productID, fetchedProduct.ID)
	}

	// 3. List products
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// 4. Update the product
	updatePayload := map[string]interface{}{
		"name":  "Updated Product",
		"price": 109.99,
	}
	body, _ = json.Marshal(updatePayload)
	req = httptest.NewRequest("PUT", "/"+productID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, rr.Code)
	}

	var updatedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("Expected 'Updated Product', got %s", updatedProduct.Name)
	}

	// 5. Delete the product
	req = httptest.NewRequest("DELETE", "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("Expected status code %d, got %d", http.StatusNoContent, rr.Code)
	}

	// 6. Get the deleted product
	req = httptest.NewRequest("GET", "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("Expected status code %d, got %d", http.StatusNotFound, rr.Code)
	}
}
