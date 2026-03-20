package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	r.Mount("/", handler.Routes())

	var createdProductID string

	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{
			Name:  "Test Product",
			Price: 9.99,
		}
		body, _ := json.Marshal(product)
		req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var created domain.Product
		json.NewDecoder(rr.Body).Decode(&created)
		if created.ID == "" {
			t.Errorf("expected product ID to be set")
		}
		if created.Name != product.Name {
			t.Errorf("expected name %v, got %v", product.Name, created.Name)
		}

		createdProductID = created.ID
	})

	t.Run("Get All Products", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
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

	t.Run("Get Product By ID", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var product domain.Product
		json.NewDecoder(rr.Body).Decode(&product)
		if product.ID != createdProductID {
			t.Errorf("expected ID %v, got %v", createdProductID, product.ID)
		}
	})

	t.Run("Get Product By ID - Not Found", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/non-existent-id", nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	t.Run("Update Product", func(t *testing.T) {
		product := domain.Product{
			Name:  "Updated Product",
			Price: 19.99,
		}
		body, _ := json.Marshal(product)
		req, _ := http.NewRequest(http.MethodPut, "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updated domain.Product
		json.NewDecoder(rr.Body).Decode(&updated)
		if updated.Name != product.Name {
			t.Errorf("expected name %v, got %v", product.Name, updated.Name)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}
	})

	t.Run("Get Product By ID - After Delete", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}
