package handler

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Test valid creation
	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected ID to be set")
	}

	// Test invalid JSON
	req = httptest.NewRequest("POST", "/", bytes.NewBuffer([]byte("invalid json")))
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code for invalid json: got %v want %v", status, http.StatusBadRequest)
	}
}

func TestGetProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Create a product to get
	product := domain.Product{Name: "Test Product", Price: 10.5}
	repo.Create(&product)

	// Test getting existing product
	req := httptest.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Test getting non-existent product
	req = httptest.NewRequest("GET", "/non-existent-id", nil)
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestGetAllProducts(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	repo.Create(&domain.Product{Name: "Product 1", Price: 10})
	repo.Create(&domain.Product{Name: "Product 2", Price: 20})

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestUpdateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Create a product to update
	product := domain.Product{Name: "Original Product", Price: 10.5}
	repo.Create(&product)

	// Test valid update
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)
	req := httptest.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Test updating non-existent product
	req = httptest.NewRequest("PUT", "/non-existent-id", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestDeleteProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Create a product to delete
	product := domain.Product{Name: "Test Product", Price: 10.5}
	repo.Create(&product)

	// Test successful deletion
	req := httptest.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Test deleting non-existent product
	req = httptest.NewRequest("DELETE", "/non-existent-id", nil)
	rr = httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}
