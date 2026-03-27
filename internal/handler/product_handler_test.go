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
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Router()

	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("Expected status %d, got %d", http.StatusCreated, rr.Code)
		}

		var createdProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &createdProduct)
		if createdProduct.Name != product.Name {
			t.Errorf("Expected product name %s, got %s", product.Name, createdProduct.Name)
		}
		if createdProduct.ID == "" {
			t.Error("Expected product ID to be set")
		}
	})

	t.Run("Get All Products", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &products)
		if len(products) != 1 {
			t.Errorf("Expected 1 product, got %d", len(products))
		}
	})

	t.Run("Get Product By ID", func(t *testing.T) {
		// First, get all products to find the ID of the created one
		reqAll := httptest.NewRequest(http.MethodGet, "/", nil)
		rrAll := httptest.NewRecorder()
		router.ServeHTTP(rrAll, reqAll)

		var products []domain.Product
		json.Unmarshal(rrAll.Body.Bytes(), &products)
		id := products[0].ID

		// Now, get by that ID
		req := httptest.NewRequest(http.MethodGet, "/"+id, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var retrievedProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &retrievedProduct)
		if retrievedProduct.ID != id {
			t.Errorf("Expected product ID %s, got %s", id, retrievedProduct.ID)
		}
	})

	t.Run("Update Product", func(t *testing.T) {
		// First, get all products to find the ID of the created one
		reqAll := httptest.NewRequest(http.MethodGet, "/", nil)
		rrAll := httptest.NewRecorder()
		router.ServeHTTP(rrAll, reqAll)

		var products []domain.Product
		json.Unmarshal(rrAll.Body.Bytes(), &products)
		id := products[0].ID

		// Now, update it
		updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(updatedProduct)
		req := httptest.NewRequest(http.MethodPut, "/"+id, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var returnedProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &returnedProduct)
		if returnedProduct.Name != updatedProduct.Name {
			t.Errorf("Expected product name %s, got %s", updatedProduct.Name, returnedProduct.Name)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		// First, get all products to find the ID of the created one
		reqAll := httptest.NewRequest(http.MethodGet, "/", nil)
		rrAll := httptest.NewRecorder()
		router.ServeHTTP(rrAll, reqAll)

		var products []domain.Product
		json.Unmarshal(rrAll.Body.Bytes(), &products)
		id := products[0].ID

		// Now, delete it
		req := httptest.NewRequest(http.MethodDelete, "/"+id, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNoContent {
			t.Errorf("Expected status %d, got %d", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		reqVerify := httptest.NewRequest(http.MethodGet, "/"+id, nil)
		rrVerify := httptest.NewRecorder()
		router.ServeHTTP(rrVerify, reqVerify)

		if rrVerify.Code != http.StatusNotFound {
			t.Errorf("Expected status %d, got %d", http.StatusNotFound, rrVerify.Code)
		}
	})
}
