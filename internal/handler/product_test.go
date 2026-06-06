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
	r := h.Router()

	var createdProductID string

	// Test Create
	t.Run("Create Product", func(t *testing.T) {
		p := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(p)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)
		if createdProduct.ID == "" {
			t.Errorf("expected product ID to be set")
		}
		if createdProduct.Name != "Test Product" {
			t.Errorf("expected name Test Product, got %v", createdProduct.Name)
		}

		createdProductID = createdProduct.ID
	})

	// Test Get
	t.Run("Get Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.ID != createdProductID {
			t.Errorf("expected ID %v, got %v", createdProductID, p.ID)
		}
	})

	// Test List
	t.Run("List Products", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %v", len(products))
		}
	})

	// Test Update
	t.Run("Update Product", func(t *testing.T) {
		p := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(p)

		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updatedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&updatedProduct)
		if updatedProduct.Name != "Updated Product" {
			t.Errorf("expected name Updated Product, got %v", updatedProduct.Name)
		}
	})

	// Test Delete
	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}
	})

	// Test Get After Delete
	t.Run("Get Deleted Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}
