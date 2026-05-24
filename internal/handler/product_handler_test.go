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

func setupTestRouter() (*ProductHandler, *httptest.Server) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)

	server := httptest.NewServer(handler.Routes())
	return handler, server
}

func TestProductHandler_Create(t *testing.T) {
	_, server := setupTestRouter()
	defer server.Close()

	product := domain.Product{Name: "Test Product", Price: 100.50}
	body, _ := json.Marshal(product)

	resp, err := http.Post(server.URL+"/", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var createdProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Error("Expected generated ID, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	handler, server := setupTestRouter()
	defer server.Close()

	// Seed repository
	handler.repo.Create(&domain.Product{ID: "1", Name: "Product 1", Price: 10})
	handler.repo.Create(&domain.Product{ID: "2", Name: "Product 2", Price: 20})

	resp, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var products []domain.Product
	json.NewDecoder(resp.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	handler, server := setupTestRouter()
	defer server.Close()

	// Seed repository
	product := domain.Product{ID: "123", Name: "Specific Product", Price: 50}
	handler.repo.Create(&product)

	resp, err := http.Get(server.URL + "/123")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&fetchedProduct)

	if fetchedProduct.ID != "123" {
		t.Errorf("Expected product ID 123, got %s", fetchedProduct.ID)
	}

	// Test Not Found
	respNotFound, _ := http.Get(server.URL + "/999")
	if respNotFound.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d for missing product, got %d", http.StatusNotFound, respNotFound.StatusCode)
	}
}

func TestProductHandler_Update(t *testing.T) {
	handler, server := setupTestRouter()
	defer server.Close()

	// Seed repository
	product := domain.Product{ID: "123", Name: "Old Name", Price: 10}
	handler.repo.Create(&product)

	updateData := domain.Product{Name: "New Name", Price: 20}
	body, _ := json.Marshal(updateData)

	req, _ := http.NewRequest(http.MethodPut, server.URL+"/123", bytes.NewBuffer(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var updatedProduct domain.Product
	json.NewDecoder(resp.Body).Decode(&updatedProduct)

	if updatedProduct.Name != "New Name" {
		t.Errorf("Expected updated name 'New Name', got '%s'", updatedProduct.Name)
	}

	// Verify in repository
	p, _ := handler.repo.GetByID("123")
	if p.Name != "New Name" {
		t.Errorf("Expected repository product name to be updated")
	}
}

func TestProductHandler_Delete(t *testing.T) {
	handler, server := setupTestRouter()
	defer server.Close()

	// Seed repository
	product := domain.Product{ID: "123", Name: "To Be Deleted", Price: 10}
	handler.repo.Create(&product)

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/123", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status code %d, got %d", http.StatusNoContent, resp.StatusCode)
	}

	// Verify in repository
	_, err = handler.repo.GetByID("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
