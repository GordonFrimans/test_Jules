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
	h := NewProductHandler(repo)
	router := h.Routes()

	// Helper to make requests
	makeRequest := func(method, path string, body interface{}) *httptest.ResponseRecorder {
		var reqBody []byte
		if body != nil {
			reqBody, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	var createdProductID string

	// Test POST /
	t.Run("Create Product", func(t *testing.T) {
		productToCreate := domain.Product{Name: "Test Product", Price: 10.5}
		rr := makeRequest(http.MethodPost, "/", productToCreate)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %d, got %d", http.StatusCreated, rr.Code)
		}

		var createdProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &createdProduct)
		if createdProduct.ID == "" {
			t.Error("expected non-empty product ID")
		}
		if createdProduct.Name != productToCreate.Name || createdProduct.Price != productToCreate.Price {
			t.Error("created product does not match input")
		}
		createdProductID = createdProduct.ID
	})

	// Test GET /
	t.Run("Get All Products", func(t *testing.T) {
		rr := makeRequest(http.MethodGet, "/", nil)
		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %d", len(products))
		}
	})

	// Test GET /{id}
	t.Run("Get Product by ID", func(t *testing.T) {
		rr := makeRequest(http.MethodGet, "/"+createdProductID, nil)
		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.Unmarshal(rr.Body.Bytes(), &product)
		if product.ID != createdProductID {
			t.Errorf("expected product ID %s, got %s", createdProductID, product.ID)
		}
	})

	// Test GET /{id} (Not Found)
	t.Run("Get Product by ID - Not Found", func(t *testing.T) {
		rr := makeRequest(http.MethodGet, "/invalid-id", nil)
		if rr.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, rr.Code)
		}
	})

	// Test PUT /{id}
	t.Run("Update Product", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
		rr := makeRequest(http.MethodPut, "/"+createdProductID, updatedProduct)
		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.Unmarshal(rr.Body.Bytes(), &product)
		if product.Name != updatedProduct.Name || product.Price != updatedProduct.Price {
			t.Error("updated product does not match input")
		}
	})

	// Test DELETE /{id}
	t.Run("Delete Product", func(t *testing.T) {
		rr := makeRequest(http.MethodDelete, "/"+createdProductID, nil)
		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %d, got %d", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		rrGet := makeRequest(http.MethodGet, "/"+createdProductID, nil)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d after deletion", http.StatusNotFound, rrGet.Code)
		}
	})
}
