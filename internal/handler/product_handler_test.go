package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	router := chi.NewRouter()
	router.Mount("/products", h.Routes())

	t.Run("Create Product", func(t *testing.T) {
		body := []byte(`{"name":"Phone","price":500.0}`)
		req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("Expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)
		if createdProduct.Name != "Phone" {
			t.Errorf("Expected product name 'Phone', got '%s'", createdProduct.Name)
		}
		if createdProduct.ID == "" {
			t.Error("Expected ID to be set, got empty string")
		}
	})

	t.Run("Get All Products", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/products", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("Expected 1 product, got %d", len(products))
		}
	})

	t.Run("Get Single Product", func(t *testing.T) {
		// First, get all products to find an ID
		req, _ := http.NewRequest("GET", "/products", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		id := products[0].ID

		// Now, get the specific product
		req, _ = http.NewRequest("GET", "/products/"+id, nil)
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.NewDecoder(rr.Body).Decode(&product)
		if product.ID != id {
			t.Errorf("Expected ID %s, got %s", id, product.ID)
		}
	})

	t.Run("Get Non-Existent Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/products/invalid-id", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status %v, got %v", http.StatusNotFound, rr.Code)
		}
	})

	t.Run("Update Product", func(t *testing.T) {
		// First, get a product ID
		products, _ := repo.GetAll(context.Background())
		id := products[0].ID

		body := []byte(`{"name":"Updated Phone","price":600.0}`)
		req, _ := http.NewRequest("PUT", "/products/"+id, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var updatedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&updatedProduct)
		if updatedProduct.Name != "Updated Phone" {
			t.Errorf("Expected product name 'Updated Phone', got '%s'", updatedProduct.Name)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		// First, get a product ID
		products, _ := repo.GetAll(context.Background())
		id := products[0].ID

		req, _ := http.NewRequest("DELETE", "/products/"+id, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNoContent {
			t.Errorf("Expected status %v, got %v", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		req, _ = http.NewRequest("GET", "/products/"+id, nil)
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status %v after deletion, got %v", http.StatusNotFound, rr.Code)
		}
	})
}
