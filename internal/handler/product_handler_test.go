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

	t.Run("CreateProduct", func(t *testing.T) {
		p := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(p)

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
		if createdProduct.Name != p.Name || createdProduct.Price != p.Price {
			t.Errorf("created product data mismatch")
		}
		createdProductID = createdProduct.ID
	})

	t.Run("GetProduct", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var fetchedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&fetchedProduct)
		if fetchedProduct.ID != createdProductID {
			t.Errorf("expected product ID %s, got %s", createdProductID, fetchedProduct.ID)
		}
	})

	t.Run("ListProducts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %d", len(products))
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		p := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(p)

		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updatedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&updatedProduct)
		if updatedProduct.Name != p.Name || updatedProduct.Price != p.Price {
			t.Errorf("updated product data mismatch")
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		reqVerify, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rrVerify := httptest.NewRecorder()
		router.ServeHTTP(rrVerify, reqVerify)
		if status := rrVerify.Code; status != http.StatusNotFound {
			t.Errorf("expected 404 after deletion, got %v", status)
		}
	})
}
