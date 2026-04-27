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

	// 1. Create Product
	reqBody := []byte(`{"name": "Tablet", "price": 500.0}`)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(reqBody))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status Created, got %v", rr.Code)
	}

	var createdProduct domain.Product
	err := json.NewDecoder(rr.Body).Decode(&createdProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if createdProduct.Name != "Tablet" || createdProduct.Price != 500.0 {
		t.Errorf("unexpected product data: %v", createdProduct)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be generated")
	}

	productID := createdProduct.ID

	// 2. Get All Products
	req, _ = http.NewRequest(http.MethodGet, "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	var products []domain.Product
	err = json.NewDecoder(rr.Body).Decode(&products)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}

	// 3. Get Product By ID
	req, _ = http.NewRequest(http.MethodGet, "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	var fetchedProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if fetchedProduct.ID != productID {
		t.Errorf("expected ID %s, got %s", productID, fetchedProduct.ID)
	}

	// 4. Update Product
	updateBody := []byte(`{"name": "Tablet Pro", "price": 600.0}`)
	req, _ = http.NewRequest(http.MethodPut, "/"+productID, bytes.NewBuffer(updateBody))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	var updatedProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&updatedProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if updatedProduct.Name != "Tablet Pro" || updatedProduct.Price != 600.0 {
		t.Errorf("unexpected product data: %v", updatedProduct)
	}

	// 5. Delete Product
	req, _ = http.NewRequest(http.MethodDelete, "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status NoContent, got %v", rr.Code)
	}

	// Verify Deletion
	req, _ = http.NewRequest(http.MethodGet, "/"+productID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status NotFound, got %v", rr.Code)
	}
}
