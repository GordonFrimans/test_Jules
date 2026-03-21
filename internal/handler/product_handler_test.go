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

	// Helper function to make requests
	makeRequest := func(method, target string, body []byte) *httptest.ResponseRecorder {
		var req *http.Request
		if body != nil {
			req = httptest.NewRequest(method, target, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(method, target, nil)
		}
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	// 1. Test List Empty Products
	t.Run("ListEmptyProducts", func(t *testing.T) {
		rr := makeRequest("GET", "/", nil)
		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
		if rr.Body.String() != "[]\n" {
			t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), "[]\n")
		}
	})

	// 2. Test Create Product
	var createdProduct domain.Product
	t.Run("CreateProduct", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)
		rr := makeRequest("POST", "/", body)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if createdProduct.ID == "" {
			t.Errorf("Expected product ID to be set")
		}
		if createdProduct.Name != product.Name {
			t.Errorf("Expected name %v, got %v", product.Name, createdProduct.Name)
		}
		if createdProduct.Price != product.Price {
			t.Errorf("Expected price %v, got %v", product.Price, createdProduct.Price)
		}
	})

	// 3. Test Get Product
	t.Run("GetProduct", func(t *testing.T) {
		rr := makeRequest("GET", "/"+createdProduct.ID, nil)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var retrievedProduct domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&retrievedProduct); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if retrievedProduct.ID != createdProduct.ID {
			t.Errorf("Expected ID %v, got %v", createdProduct.ID, retrievedProduct.ID)
		}
	})

	// 4. Test Update Product
	t.Run("UpdateProduct", func(t *testing.T) {
		updatedData := domain.Product{Name: "Updated Product", Price: 15.0}
		body, _ := json.Marshal(updatedData)
		rr := makeRequest("PUT", "/"+createdProduct.ID, body)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updatedProduct domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if updatedProduct.Name != updatedData.Name {
			t.Errorf("Expected name %v, got %v", updatedData.Name, updatedProduct.Name)
		}
	})

	// 5. Test Delete Product
	t.Run("DeleteProduct", func(t *testing.T) {
		rr := makeRequest("DELETE", "/"+createdProduct.ID, nil)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		rrGet := makeRequest("GET", "/"+createdProduct.ID, nil)
		if status := rrGet.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code for deleted product: got %v want %v", status, http.StatusNotFound)
		}
	})
}
