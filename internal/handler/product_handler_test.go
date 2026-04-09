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

	// Test Create
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var responseProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&responseProduct)
		if responseProduct.ID == "" {
			t.Errorf("expected product ID to be set")
		}
		if responseProduct.Name != product.Name {
			t.Errorf("handler returned unexpected name: got %v want %v", responseProduct.Name, product.Name)
		}
	})

	// Test GetAll
	t.Run("Get All Products", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %v", len(products))
		}
	})

	// Setup for GetByID, Update, Delete
	var existingProductID string
	products, _ := repo.GetAll()
	if len(products) > 0 {
		existingProductID = products[0].ID
	} else {
		t.Fatal("Failed to get product for setup")
	}

	// Test GetByID
	t.Run("Get Product By ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+existingProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("Get Product By Invalid ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/invalid-id", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	// Test Update
	t.Run("Update Product", func(t *testing.T) {
		product := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("PUT", "/"+existingProductID, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	// Test Delete
	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+existingProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		_, err := repo.GetByID(existingProductID)
		if err != domain.ErrProductNotFound {
			t.Errorf("expected product to be deleted, got err: %v", err)
		}
	})
}
