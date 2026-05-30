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

func TestProductHandler(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Test Create Product
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 100.0}
		body, _ := json.Marshal(product)

		req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Errorf("Expected status %d, got %d", http.StatusCreated, rec.Code)
		}

		var createdProduct domain.Product
		json.Unmarshal(rec.Body.Bytes(), &createdProduct)
		if createdProduct.ID == "" {
			t.Errorf("Expected product ID to be set")
		}
		if createdProduct.Name != product.Name {
			t.Errorf("Expected product name to be %s, got %s", product.Name, createdProduct.Name)
		}

		// Save the created product for further tests
		product = createdProduct

		// Test Get Product
		t.Run("Get Product", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/"+product.ID, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
			}

			var fetchedProduct domain.Product
			json.Unmarshal(rec.Body.Bytes(), &fetchedProduct)
			if fetchedProduct.ID != product.ID {
				t.Errorf("Expected product ID %s, got %s", product.ID, fetchedProduct.ID)
			}
		})

		// Test List Products
		t.Run("List Products", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
			}

			var products []domain.Product
			json.Unmarshal(rec.Body.Bytes(), &products)
			if len(products) != 1 {
				t.Errorf("Expected 1 product, got %d", len(products))
			}
		})

		// Test Update Product
		t.Run("Update Product", func(t *testing.T) {
			product.Name = "Updated Product"
			body, _ := json.Marshal(product)

			req := httptest.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
			}

			var updatedProduct domain.Product
			json.Unmarshal(rec.Body.Bytes(), &updatedProduct)
			if updatedProduct.Name != product.Name {
				t.Errorf("Expected product name to be %s, got %s", product.Name, updatedProduct.Name)
			}
		})

		// Test Delete Product
		t.Run("Delete Product", func(t *testing.T) {
			req := httptest.NewRequest("DELETE", "/"+product.ID, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNoContent {
				t.Errorf("Expected status %d, got %d", http.StatusNoContent, rec.Code)
			}
		})

		// Test Get Deleted Product
		t.Run("Get Deleted Product", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/"+product.ID, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
			}
		})
	})
}
