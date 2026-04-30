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
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// 1. Create a new product
	createReq := productRequest{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(createReq)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code for create: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if createdProduct.Name != createReq.Name || createdProduct.Price != createReq.Price {
		t.Errorf("created product data mismatch: got %v want %v", createdProduct, createReq)
	}
	if createdProduct.ID == "" {
		t.Error("expected non-empty ID for created product")
	}

	// 2. Get the product by ID
	req, _ = http.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for get by ID: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("fetched product ID mismatch: got %v want %v", fetchedProduct.ID, createdProduct.ID)
	}

	// 3. Update the product
	updateReq := productRequest{Name: "Updated Product", Price: 15.0}
	body, _ = json.Marshal(updateReq)
	req, _ = http.NewRequest(http.MethodPut, "/"+createdProduct.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for update: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if updatedProduct.Name != updateReq.Name || updatedProduct.Price != updateReq.Price {
		t.Errorf("updated product data mismatch: got %v want %v", updatedProduct, updateReq)
	}

	// 4. Get all products
	req, _ = http.NewRequest(http.MethodGet, "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for get all: got %v want %v", status, http.StatusOK)
	}

	var allProducts []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&allProducts); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(allProducts) != 1 {
		t.Errorf("expected 1 product, got %d", len(allProducts))
	}

	// 5. Delete the product
	req, _ = http.NewRequest(http.MethodDelete, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code for delete: got %v want %v", status, http.StatusNoContent)
	}

	// 6. Get the deleted product
	req, _ = http.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("expected 404 for deleted product, got %v", status)
	}
}
