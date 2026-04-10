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

func setupRouter() http.Handler {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	return handler.Routes()
}

func TestProductHandler_CreateProduct(t *testing.T) {
	r := setupRouter()

	product := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err := json.NewDecoder(rr.Body).Decode(&createdProduct)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Errorf("Expected product ID to be set, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected product Name to be %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProductByID_NotFound(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest(http.MethodGet, "/non-existent-id", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_CRUD(t *testing.T) {
	r := setupRouter()

	// 1. Create a product
	product := domain.Product{Name: "CRUD Product", Price: 49.50}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Failed to create product: %v", rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	id := createdProduct.ID

	// 2. Get the created product
	req, _ = http.NewRequest(http.MethodGet, "/"+id, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Failed to get product: got %v want %v", rr.Code, http.StatusOK)
	}

	// 3. Update the product
	createdProduct.Name = "Updated Product"
	createdProduct.Price = 50.00
	body, _ = json.Marshal(createdProduct)
	req, _ = http.NewRequest(http.MethodPut, "/"+id, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Failed to update product: got %v want %v", rr.Code, http.StatusOK)
	}

	// 4. Get all products (should be 1)
	req, _ = http.NewRequest(http.MethodGet, "/", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Failed to get all products: got %v want %v", rr.Code, http.StatusOK)
	}
	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %v", len(products))
	}

	// 5. Delete the product
	req, _ = http.NewRequest(http.MethodDelete, "/"+id, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("Failed to delete product: got %v want %v", rr.Code, http.StatusNoContent)
	}

	// 6. Get the deleted product (should be not found)
	req, _ = http.NewRequest(http.MethodGet, "/"+id, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected Not Found for deleted product: got %v want %v", rr.Code, http.StatusNotFound)
	}
}
