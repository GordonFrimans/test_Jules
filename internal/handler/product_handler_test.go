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

func setupTestServer() (*handler.ProductHandler, *httptest.Server) {
	repo := repository.NewInMemoryProductRepository()
	h := handler.NewProductHandler(repo)

	server := httptest.NewServer(h.Routes())
	return h, server
}

func TestProductHandler_CreateProduct(t *testing.T) {
	_, server := setupTestServer()
	defer server.Close()

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)

	req, err := http.NewRequest(http.MethodPost, server.URL+"/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(resp.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Error("Expected product ID to be generated")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	_, server := setupTestServer()
	defer server.Close()

	// First create a product
	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/", bytes.NewBuffer(body))
	client := &http.Client{}
	resp, _ := client.Do(req)

	var createdProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&createdProduct)
	resp.Body.Close()

	// Now try to get it
	req, err := http.NewRequest(http.MethodGet, server.URL+"/"+createdProduct.ID, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(resp.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("Expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	_, server := setupTestServer()
	defer server.Close()

	// First create a product
	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/", bytes.NewBuffer(body))
	client := &http.Client{}
	resp, _ := client.Do(req)

	var createdProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&createdProduct)
	resp.Body.Close()

	// Now try to update it
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	updatedBody, _ := json.Marshal(updatedProduct)

	req, err := http.NewRequest(http.MethodPut, server.URL+"/"+createdProduct.ID, bytes.NewBuffer(updatedBody))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var resultProduct domain.Product
	if err := json.NewDecoder(resp.Body).Decode(&resultProduct); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resultProduct.Name != updatedProduct.Name {
		t.Errorf("Expected name %s, got %s", updatedProduct.Name, resultProduct.Name)
	}
	if resultProduct.Price != updatedProduct.Price {
		t.Errorf("Expected price %f, got %f", updatedProduct.Price, resultProduct.Price)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	_, server := setupTestServer()
	defer server.Close()

	// First create a product
	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/", bytes.NewBuffer(body))
	client := &http.Client{}
	resp, _ := client.Do(req)

	var createdProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&createdProduct)
	resp.Body.Close()

	// Now try to delete it
	req, err := http.NewRequest(http.MethodDelete, server.URL+"/"+createdProduct.ID, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, resp.StatusCode)
	}

	// Verify it's gone
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/"+createdProduct.ID, nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d after deletion, got %d", http.StatusNotFound, resp.StatusCode)
	}
}
