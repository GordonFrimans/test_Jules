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
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	r.Post("/products", h.CreateProduct)
	r.Get("/products", h.GetAllProducts)
	r.Get("/products/{id}", h.GetProductByID)
	r.Put("/products/{id}", h.UpdateProduct)
	r.Delete("/products/{id}", h.DeleteProduct)

	var createdProductID string

	t.Run("CreateProduct", func(t *testing.T) {
		product := domain.Product{
			Name:        "Test Product",
			Description: "Test Description",
			Price:       10.5,
		}
		body, _ := json.Marshal(product)
		req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d", w.Code)
		}

		var createdProduct domain.Product
		json.NewDecoder(w.Body).Decode(&createdProduct)
		if createdProduct.Name != product.Name {
			t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
		}
		if createdProduct.ID == "" {
			t.Error("expected product ID to be generated")
		}
		createdProductID = createdProduct.ID
	})

	t.Run("GetProductByID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/products/"+createdProductID, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		var product domain.Product
		json.NewDecoder(w.Body).Decode(&product)
		if product.ID != createdProductID {
			t.Errorf("expected ID %s, got %s", createdProductID, product.ID)
		}
	})

	t.Run("GetAllProducts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/products", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		var products []domain.Product
		json.NewDecoder(w.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %d", len(products))
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		product := domain.Product{
			Name:        "Updated Product",
			Description: "Updated Description",
			Price:       20.0,
		}
		body, _ := json.Marshal(product)
		req, _ := http.NewRequest("PUT", "/products/"+createdProductID, bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		var updatedProduct domain.Product
		json.NewDecoder(w.Body).Decode(&updatedProduct)
		if updatedProduct.Name != product.Name {
			t.Errorf("expected name %s, got %s", product.Name, updatedProduct.Name)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/products/"+createdProductID, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("expected status 204, got %d", w.Code)
		}

		// Verify deletion
		req, _ = http.NewRequest("GET", "/products/"+createdProductID, nil)
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("expected status 404 after deletion, got %d", w.Code)
		}
	})
}
