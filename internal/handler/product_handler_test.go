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

	// 1. Create a Product
	newProduct := domain.Product{Name: "Laptop", Price: 1200.50}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if createdProduct.ID == "" {
		t.Fatal("expected non-empty ID")
	}

	productID := createdProduct.ID

	// 2. Get the Product
	req = httptest.NewRequest(http.MethodGet, "/"+productID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if fetchedProduct.ID != productID {
		t.Fatalf("expected ID %s, got %s", productID, fetchedProduct.ID)
	}

	// 3. Update the Product
	updatedProduct := domain.Product{Name: "Gaming Laptop", Price: 1500.00}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest(http.MethodPut, "/"+productID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// 4. Delete the Product
	req = httptest.NewRequest(http.MethodDelete, "/"+productID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status code %d, got %d", http.StatusNoContent, w.Code)
	}

	// 5. Verify the Product is deleted
	req = httptest.NewRequest(http.MethodGet, "/"+productID, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status code %d, got %d", http.StatusNotFound, w.Code)
	}
}
