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

func setupTest() (*repository.MemoryRepository, *ProductHandler, *httptest.Server) {
	repo := repository.NewMemoryRepository()
	handler := NewProductHandler(repo)

	// Create a new httptest server with the handler's routes
	ts := httptest.NewServer(handler.Routes())
	return repo, handler, ts
}

func TestProductHandler_CreateProduct(t *testing.T) {
	_, _, ts := setupTest()
	defer ts.Close()

	product := domain.Product{
		Name:  "Test Product",
		Price: 19.99,
	}
	body, _ := json.Marshal(product)

	resp, err := http.Post(ts.URL+"/", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(resp.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Errorf("Expected product ID to be set")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo, _, ts := setupTest()
	defer ts.Close()

	product := domain.Product{
		ID:    "test-id",
		Name:  "Test Product",
		Price: 19.99,
	}
	repo.Create(product)

	resp, err := http.Get(ts.URL + "/" + product.ID)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(resp.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if fetchedProduct.ID != product.ID {
		t.Errorf("Expected ID %s, got %s", product.ID, fetchedProduct.ID)
	}
}

func TestProductHandler_GetProduct_NotFound(t *testing.T) {
	_, _, ts := setupTest()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/non-existent-id")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}
