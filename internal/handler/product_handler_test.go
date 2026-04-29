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

func TestProductCRUD(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Routes()

	var createdProductID string

	// Create a product
	t.Run("CreateProduct", func(t *testing.T) {
		p := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(p)
		req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %v; got %v", http.StatusCreated, rr.Code)
		}

		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)
		if created.ID == "" {
			t.Error("expected ID to be set")
		}
		if created.Name != p.Name {
			t.Errorf("expected Name %v; got %v", p.Name, created.Name)
		}

		createdProductID = created.ID
	})

	// Get all products
	t.Run("GetAllProducts", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v; got %v", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &products)
		if len(products) != 1 {
			t.Errorf("expected 1 product; got %v", len(products))
		}
	})

	// Get a specific product
	t.Run("GetProduct", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v; got %v", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.Unmarshal(rr.Body.Bytes(), &product)
		if product.ID != createdProductID {
			t.Errorf("expected ID %v; got %v", createdProductID, product.ID)
		}
	})

	// Update product
	t.Run("UpdateProduct", func(t *testing.T) {
		p := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(p)
		req := httptest.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v; got %v", http.StatusOK, rr.Code)
		}

		var updated domain.Product
		json.Unmarshal(rr.Body.Bytes(), &updated)
		if updated.Name != p.Name {
			t.Errorf("expected Name %v; got %v", p.Name, updated.Name)
		}
	})

	// Delete product
	t.Run("DeleteProduct", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %v; got %v", http.StatusNoContent, rr.Code)
		}
	})

	// Verify deletion
	t.Run("GetDeletedProduct", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("expected status %v; got %v", http.StatusNotFound, rr.Code)
		}
	})
}
