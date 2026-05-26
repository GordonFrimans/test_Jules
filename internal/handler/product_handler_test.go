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

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Routes()

	// 1. Create a Product
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Errorf("Expected status %d, got %d", http.StatusCreated, rec.Code)
		}

		var createdProduct domain.Product
		json.Unmarshal(rec.Body.Bytes(), &createdProduct)

		if createdProduct.ID == "" {
			t.Error("Expected product ID to be generated")
		}
		if createdProduct.Name != "Test Product" {
			t.Errorf("Expected name %s, got %s", "Test Product", createdProduct.Name)
		}

		// Save the ID for subsequent tests
		t.Setenv("TEST_PRODUCT_ID", createdProduct.ID)
	})

	// 2. Get All Products
	t.Run("Get All Products", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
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

	// 3. Get Product by ID
	t.Run("Get Product by ID", func(t *testing.T) {
		// Get ID from repo to be sure
		products, _ := repo.GetAll()
		id := products[0].ID

		req := httptest.NewRequest(http.MethodGet, "/"+id, nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var product domain.Product
		json.Unmarshal(rec.Body.Bytes(), &product)

		if product.ID != id {
			t.Errorf("Expected product ID %s, got %s", id, product.ID)
		}
	})

	// 4. Update Product
	t.Run("Update Product", func(t *testing.T) {
		products, _ := repo.GetAll()
		id := products[0].ID

		updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(updatedProduct)

		req := httptest.NewRequest(http.MethodPut, "/"+id, bytes.NewReader(body))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var product domain.Product
		json.Unmarshal(rec.Body.Bytes(), &product)

		if product.Name != "Updated Product" {
			t.Errorf("Expected updated name %s, got %s", "Updated Product", product.Name)
		}
		if product.Price != 20.0 {
			t.Errorf("Expected updated price %f, got %f", 20.0, product.Price)
		}
	})

	// 5. Delete Product
	t.Run("Delete Product", func(t *testing.T) {
		products, _ := repo.GetAll()
		id := products[0].ID

		req := httptest.NewRequest(http.MethodDelete, "/"+id, nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Errorf("Expected status %d, got %d", http.StatusNoContent, rec.Code)
		}

		// Verify it's deleted
		reqGet := httptest.NewRequest(http.MethodGet, "/"+id, nil)
		recGet := httptest.NewRecorder()
		router.ServeHTTP(recGet, reqGet)

		if recGet.Code != http.StatusNotFound {
			t.Errorf("Expected status %d after delete, got %d", http.StatusNotFound, recGet.Code)
		}
	})
}
