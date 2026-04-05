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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	router := h.Routes()

	product := domain.Product{
		Name:  "Test Product",
		Price: 9.99,
	}

	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if createdProduct.ID == "" {
		t.Errorf("Expected ID to be set, got empty string")
	}

	if createdProduct.Name != product.Name {
		t.Errorf("Expected Name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// Add some data
	repo.Create(&domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(&domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

	router := h.Routes()

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// Add a product
	product := domain.Product{ID: "test-id", Name: "Product 1", Price: 10.0}
	repo.Create(&product)

	router := h.Routes()

	// Test existing product
	req, _ := http.NewRequest(http.MethodGet, "/test-id", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if returnedProduct.ID != product.ID {
		t.Errorf("Expected ID %s, got %s", product.ID, returnedProduct.ID)
	}

	// Test non-existing product
	reqNotFound, _ := http.NewRequest(http.MethodGet, "/not-found-id", nil)
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for not found: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// Add a product
	product := domain.Product{ID: "test-id", Name: "Product 1", Price: 10.0}
	repo.Create(&product)

	router := h.Routes()

	// Update the product
	updatedProduct := domain.Product{Name: "Updated Product", Price: 15.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest(http.MethodPut, "/test-id", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Verify update in repo
	inRepoProduct, _ := repo.GetByID("test-id")
	if inRepoProduct.Name != updatedProduct.Name {
		t.Errorf("Expected Name %s, got %s", updatedProduct.Name, inRepoProduct.Name)
	}

	// Test non-existing product update
	reqNotFound, _ := http.NewRequest(http.MethodPut, "/not-found-id", bytes.NewBuffer(body))
	reqNotFound.Header.Set("Content-Type", "application/json")
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for not found: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// Add a product
	product := domain.Product{ID: "test-id", Name: "Product 1", Price: 10.0}
	repo.Create(&product)

	router := h.Routes()

	// Delete the product
	req, _ := http.NewRequest(http.MethodDelete, "/test-id", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Verify deletion in repo
	_, err := repo.GetByID("test-id")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// Test non-existing product delete
	reqNotFound, _ := http.NewRequest(http.MethodDelete, "/not-found-id", nil)
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for not found: got %v want %v", status, http.StatusNotFound)
	}
}
