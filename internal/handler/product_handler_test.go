package handler

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)

	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	// Helper to make requests
	makeRequest := func(method, path string, body interface{}) *httptest.ResponseRecorder {
		var reqBody []byte
		if body != nil {
			reqBody, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		return rr
	}

	// 1. Create a product
	createBody := map[string]interface{}{
		"name":  "Test Product",
		"price": 99.99,
	}
	rrCreate := makeRequest("POST", "/", createBody)
	if rrCreate.Code != http.StatusCreated {
		t.Errorf("expected status %v, got %v", http.StatusCreated, rrCreate.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rrCreate.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Error("expected product ID to be generated")
	}

	// 2. Get the product
	rrGet := makeRequest("GET", "/"+createdProduct.ID, nil)
	if rrGet.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rrGet.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rrGet.Body).Decode(&fetchedProduct)
	if fetchedProduct.Name != "Test Product" {
		t.Errorf("expected name 'Test Product', got %s", fetchedProduct.Name)
	}

	// 3. Update the product
	updateBody := map[string]interface{}{
		"name":  "Updated Product",
		"price": 149.99,
	}
	rrUpdate := makeRequest("PUT", "/"+createdProduct.ID, updateBody)
	if rrUpdate.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rrUpdate.Code)
	}

	var updatedProduct domain.Product
	json.NewDecoder(rrUpdate.Body).Decode(&updatedProduct)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected name 'Updated Product', got %s", updatedProduct.Name)
	}

	// 4. List products
	rrList := makeRequest("GET", "/", nil)
	if rrList.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rrList.Code)
	}

	var products []domain.Product
	json.NewDecoder(rrList.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// 5. Delete the product
	rrDelete := makeRequest("DELETE", "/"+createdProduct.ID, nil)
	if rrDelete.Code != http.StatusNoContent {
		t.Errorf("expected status %v, got %v", http.StatusNoContent, rrDelete.Code)
	}

	// 6. Get deleted product (should be not found)
	rrGetDeleted := makeRequest("GET", "/"+createdProduct.ID, nil)
	if rrGetDeleted.Code != http.StatusNotFound {
		t.Errorf("expected status %v, got %v", http.StatusNotFound, rrGetDeleted.Code)
	}
}
