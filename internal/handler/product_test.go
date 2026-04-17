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
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Helper function to create a new request
	makeRequest := func(method, path string, body interface{}) *http.Response {
		var buf bytes.Buffer
		if body != nil {
			json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr.Result()
	}

	var createdProductID string

	t.Run("List Products Empty", func(t *testing.T) {
		resp := makeRequest("GET", "/", nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}
		var products []domain.Product
		json.NewDecoder(resp.Body).Decode(&products)
		if len(products) != 0 {
			t.Errorf("Expected 0 products, got %d", len(products))
		}
	})

	t.Run("Create Product", func(t *testing.T) {
		newProduct := domain.Product{Name: "Test Product", Price: 99.99}
		resp := makeRequest("POST", "/", newProduct)
		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status %d, got %d", http.StatusCreated, resp.StatusCode)
		}
		var p domain.Product
		json.NewDecoder(resp.Body).Decode(&p)
		if p.ID == "" {
			t.Error("Expected product ID to be set")
		}
		if p.Name != newProduct.Name {
			t.Errorf("Expected name %s, got %s", newProduct.Name, p.Name)
		}
		createdProductID = p.ID
	})

	t.Run("Get Product", func(t *testing.T) {
		resp := makeRequest("GET", "/"+createdProductID, nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}
		var p domain.Product
		json.NewDecoder(resp.Body).Decode(&p)
		if p.ID != createdProductID {
			t.Errorf("Expected ID %s, got %s", createdProductID, p.ID)
		}
	})

	t.Run("Update Product", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 149.99}
		resp := makeRequest("PUT", "/"+createdProductID, updatedProduct)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}
		var p domain.Product
		json.NewDecoder(resp.Body).Decode(&p)
		if p.Name != updatedProduct.Name {
			t.Errorf("Expected name %s, got %s", updatedProduct.Name, p.Name)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		resp := makeRequest("DELETE", "/"+createdProductID, nil)
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status %d, got %d", http.StatusNoContent, resp.StatusCode)
		}

		// Verify deletion
		getResp := makeRequest("GET", "/"+createdProductID, nil)
		if getResp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status %d after deletion, got %d", http.StatusNotFound, getResp.StatusCode)
		}
	})
}
