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
	h := NewProductHandler(repo)
	r := h.Routes()

	// Helper function to perform requests
	executeRequest := func(req *http.Request) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		return rr
	}

	var createdProductID string

	t.Run("Create Product - Valid", func(t *testing.T) {
		payload := []byte(`{"name":"Test Product","price":99.99}`)
		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		response := executeRequest(req)

		if response.Code != http.StatusCreated {
			t.Errorf("Expected status code %d, got %d", http.StatusCreated, response.Code)
		}

		var product domain.Product
		json.NewDecoder(response.Body).Decode(&product)

		if product.ID == "" {
			t.Error("Expected product ID to be generated")
		}
		if product.Name != "Test Product" {
			t.Errorf("Expected name 'Test Product', got '%s'", product.Name)
		}
		if product.Price != 99.99 {
			t.Errorf("Expected price 99.99, got %v", product.Price)
		}

		createdProductID = product.ID
	})

	t.Run("Create Product - Invalid Payload", func(t *testing.T) {
		payload := []byte(`{"name":"","price":-10.0}`)
		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		response := executeRequest(req)

		if response.Code != http.StatusBadRequest {
			t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, response.Code)
		}
	})

	t.Run("Get Product - Existing", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		response := executeRequest(req)

		if response.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, response.Code)
		}

		var product domain.Product
		json.NewDecoder(response.Body).Decode(&product)

		if product.ID != createdProductID {
			t.Errorf("Expected ID %s, got %s", createdProductID, product.ID)
		}
	})

	t.Run("Get Product - Not Found", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/non-existent-id", nil)
		response := executeRequest(req)

		if response.Code != http.StatusNotFound {
			t.Errorf("Expected status code %d, got %d", http.StatusNotFound, response.Code)
		}
	})

	t.Run("List Products", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		response := executeRequest(req)

		if response.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, response.Code)
		}

		var products []domain.Product
		json.NewDecoder(response.Body).Decode(&products)

		if len(products) != 1 {
			t.Errorf("Expected 1 product in list, got %d", len(products))
		}
	})

	t.Run("Update Product - Valid", func(t *testing.T) {
		payload := []byte(`{"name":"Updated Product","price":149.99}`)
		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		response := executeRequest(req)

		if response.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, response.Code)
		}

		var product domain.Product
		json.NewDecoder(response.Body).Decode(&product)

		if product.Name != "Updated Product" {
			t.Errorf("Expected updated name 'Updated Product', got '%s'", product.Name)
		}
		if product.Price != 149.99 {
			t.Errorf("Expected updated price 149.99, got %v", product.Price)
		}
	})

	t.Run("Update Product - Not Found", func(t *testing.T) {
		payload := []byte(`{"name":"Updated Product","price":149.99}`)
		req, _ := http.NewRequest("PUT", "/non-existent-id", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		response := executeRequest(req)

		if response.Code != http.StatusNotFound {
			t.Errorf("Expected status code %d, got %d", http.StatusNotFound, response.Code)
		}
	})

	t.Run("Delete Product - Existing", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		response := executeRequest(req)

		if response.Code != http.StatusNoContent {
			t.Errorf("Expected status code %d, got %d", http.StatusNoContent, response.Code)
		}
	})

	t.Run("Delete Product - Not Found", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil) // Already deleted
		response := executeRequest(req)

		if response.Code != http.StatusNotFound {
			t.Errorf("Expected status code %d, got %d", http.StatusNotFound, response.Code)
		}
	})

	t.Run("List Products - After Delete", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		response := executeRequest(req)

		if response.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, response.Code)
		}

		var products []domain.Product
		json.NewDecoder(response.Body).Decode(&products)

		if len(products) != 0 {
			t.Errorf("Expected 0 products in list, got %d", len(products))
		}
	})
}
