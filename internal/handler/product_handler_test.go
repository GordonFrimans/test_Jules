package handler

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	// Test Create
	t.Run("CreateProduct", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusCreated)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)

		if createdProduct.Name != product.Name || createdProduct.Price != product.Price {
			t.Errorf("handler returned unexpected body: got %v", createdProduct)
		}
		if createdProduct.ID == "" {
			t.Errorf("expected product ID to be set")
		}
	})

	// Test GetAll
	t.Run("GetAllProducts", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)

		if len(products) != 1 {
			t.Errorf("expected 1 product, got %v", len(products))
		}
	})

	// Get first product to test Get, Update, Delete
	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	id := products[0].ID

	// Test Get
	t.Run("GetProduct", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/"+id, nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}
	})

	// Test Update
	t.Run("UpdateProduct", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(updatedProduct)

		req, err := http.NewRequest("PUT", "/"+id, bytes.NewBuffer(body))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}

		var returnedProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&returnedProduct)

		if returnedProduct.Name != updatedProduct.Name || returnedProduct.Price != updatedProduct.Price {
			t.Errorf("handler returned unexpected body: got %v", returnedProduct)
		}
	})

	// Test Delete
	t.Run("DeleteProduct", func(t *testing.T) {
		req, err := http.NewRequest("DELETE", "/"+id, nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusNoContent)
		}

		// Verify deletion
		reqGet, _ := http.NewRequest("GET", "/"+id, nil)
		rrGet := httptest.NewRecorder()
		r.ServeHTTP(rrGet, reqGet)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("expected status not found after deletion, got %v", rrGet.Code)
		}
	})
}
