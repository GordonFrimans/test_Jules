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

	var createdProductID string

	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)
		if createdProduct.Name != product.Name {
			t.Errorf("handler returned unexpected body: got %v want %v", createdProduct.Name, product.Name)
		}
		if createdProduct.ID == "" {
			t.Errorf("expected product ID to be set")
		}
		createdProductID = createdProduct.ID
	})

	t.Run("Get Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var fetchedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&fetchedProduct)
		if fetchedProduct.ID != createdProductID {
			t.Errorf("handler returned unexpected body: got %v want %v", fetchedProduct.ID, createdProductID)
		}
	})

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

	t.Run("Update Product", func(t *testing.T) {
		product := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updatedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&updatedProduct)
		if updatedProduct.Name != product.Name {
			t.Errorf("handler returned unexpected body: got %v want %v", updatedProduct.Name, product.Name)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		req, _ = http.NewRequest("GET", "/"+createdProductID, nil)
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("expected status not found, got %v", status)
		}
	})
}
