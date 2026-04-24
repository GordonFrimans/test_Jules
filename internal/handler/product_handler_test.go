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
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// 1. Create Product
	productData := map[string]interface{}{
		"name":  "Test Handled Product",
		"price": 19.99,
	}
	body, _ := json.Marshal(productData)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %v", w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Error("expected non-empty product ID")
	}

	// 2. Get Product By ID
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %v", w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.Name != "Test Handled Product" {
		t.Errorf("expected product name 'Test Handled Product', got '%s'", fetchedProduct.Name)
	}

	// 3. Get All Products
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %v", w.Code)
	}

	var products []domain.Product
	json.NewDecoder(w.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// 4. Update Product
	updateData := map[string]interface{}{
		"name":  "Updated Handled Product",
		"price": 29.99,
	}
	body, _ = json.Marshal(updateData)
	req = httptest.NewRequest(http.MethodPut, "/"+createdProduct.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %v", w.Code)
	}

	// 5. Delete Product
	req = httptest.NewRequest(http.MethodDelete, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %v", w.Code)
	}

	// 6. Get Product By ID - Not Found
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %v", w.Code)
	}
}
