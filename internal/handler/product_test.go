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

func TestProductHandlers(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// 1. Create a Product
	t.Run("CreateProduct", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 99.99}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)

		if createdProduct.ID == "" {
			t.Errorf("expected product to have an ID")
		}
		if createdProduct.Name != product.Name {
			t.Errorf("handler returned unexpected name: got %v want %v", createdProduct.Name, product.Name)
		}
	})

	// Add a product directly to repo for subsequent tests
	testProduct := domain.Product{Name: "Existing Product", Price: 50.0}
	repo.Create(&testProduct)

	// 2. Get a Product
	t.Run("GetProduct", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+testProduct.ID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var retrievedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&retrievedProduct)

		if retrievedProduct.ID != testProduct.ID {
			t.Errorf("handler returned unexpected id: got %v want %v", retrievedProduct.ID, testProduct.ID)
		}
	})

	// 3. Update a Product
	t.Run("UpdateProduct", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 75.0}
		body, _ := json.Marshal(updatedProduct)

		req, _ := http.NewRequest("PUT", "/"+testProduct.ID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var result domain.Product
		json.NewDecoder(rr.Body).Decode(&result)

		if result.Name != updatedProduct.Name {
			t.Errorf("handler returned unexpected name: got %v want %v", result.Name, updatedProduct.Name)
		}
	})

	// 4. List Products
	t.Run("ListProducts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)

		if len(products) < 1 {
			t.Errorf("expected at least one product, got %v", len(products))
		}
	})

	// 5. Delete a Product
	t.Run("DeleteProduct", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+testProduct.ID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		reqVerify, _ := http.NewRequest("GET", "/"+testProduct.ID, nil)
		rrVerify := httptest.NewRecorder()
		router.ServeHTTP(rrVerify, reqVerify)

		if status := rrVerify.Code; status != http.StatusNotFound {
			t.Errorf("expected status NotFound after deletion, got %v", status)
		}
	})
}
