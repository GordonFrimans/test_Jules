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
	router := h.Routes()

	// Helper to extract JSON from response
	getJson := func(res *http.Response, target interface{}) {
		json.NewDecoder(res.Body).Decode(target)
		res.Body.Close()
	}

	t.Run("GetAllProducts - Empty", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		getJson(rr.Result(), &products)
		if len(products) != 0 {
			t.Errorf("expected 0 products, got %d", len(products))
		}
	})

	var createdProduct domain.Product

	t.Run("CreateProduct", func(t *testing.T) {
		newProduct := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(newProduct)

		req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		getJson(rr.Result(), &createdProduct)
		if createdProduct.ID == "" {
			t.Error("expected non-empty ID")
		}
		if createdProduct.Name != newProduct.Name {
			t.Errorf("expected name %s, got %s", newProduct.Name, createdProduct.Name)
		}
	})

	t.Run("GetProductByID", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var p domain.Product
		getJson(rr.Result(), &p)
		if p.ID != createdProduct.ID {
			t.Errorf("expected ID %s, got %s", createdProduct.ID, p.ID)
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(updatedProduct)

		req := httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var p domain.Product
		getJson(rr.Result(), &p)
		if p.Name != updatedProduct.Name {
			t.Errorf("expected updated name %s, got %s", updatedProduct.Name, p.Name)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %v, got %v", http.StatusNoContent, rr.Code)
		}

		// Verify it's deleted
		reqGet := httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
		rrGet := httptest.NewRecorder()
		router.ServeHTTP(rrGet, reqGet)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("expected status %v, got %v", http.StatusNotFound, rrGet.Code)
		}
	})
}
