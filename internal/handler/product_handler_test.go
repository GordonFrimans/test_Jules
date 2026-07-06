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
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Helper function to make requests
	makeRequest := func(method, url string, body interface{}) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			json.NewEncoder(&buf).Encode(body)
		}
		req, _ := http.NewRequest(method, url, &buf)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	t.Run("CreateProduct", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		rr := makeRequest(http.MethodPost, "/", product)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		var createdProduct domain.Product
		json.NewDecoder(rr.Body).Decode(&createdProduct)
		if createdProduct.ID == "" {
			t.Errorf("expected product ID to be set")
		}
		if createdProduct.Name != product.Name {
			t.Errorf("expected product name to be %v, got %v", product.Name, createdProduct.Name)
		}
	})

	t.Run("GetAllProducts", func(t *testing.T) {
		rr := makeRequest(http.MethodGet, "/", nil)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) == 0 {
			t.Errorf("expected to get products")
		}
	})

	t.Run("GetProduct", func(t *testing.T) {
		// First get all products to find an ID
		rrAll := makeRequest(http.MethodGet, "/", nil)
		var products []domain.Product
		json.NewDecoder(rrAll.Body).Decode(&products)

		if len(products) == 0 {
			t.Fatal("no products to test get by id")
		}

		id := products[0].ID
		rr := makeRequest(http.MethodGet, "/"+id, nil)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.NewDecoder(rr.Body).Decode(&product)
		if product.ID != id {
			t.Errorf("expected product ID to be %v, got %v", id, product.ID)
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		// First get all products to find an ID
		rrAll := makeRequest(http.MethodGet, "/", nil)
		var products []domain.Product
		json.NewDecoder(rrAll.Body).Decode(&products)

		if len(products) == 0 {
			t.Fatal("no products to test update")
		}

		id := products[0].ID
		updatedProduct := domain.Product{Name: "Updated Name", Price: 20.5}
		rr := makeRequest(http.MethodPut, "/"+id, updatedProduct)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var product domain.Product
		json.NewDecoder(rr.Body).Decode(&product)
		if product.Name != updatedProduct.Name {
			t.Errorf("expected product name to be %v, got %v", updatedProduct.Name, product.Name)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		// First get all products to find an ID
		rrAll := makeRequest(http.MethodGet, "/", nil)
		var products []domain.Product
		json.NewDecoder(rrAll.Body).Decode(&products)

		if len(products) == 0 {
			t.Fatal("no products to test delete")
		}

		id := products[0].ID
		rr := makeRequest(http.MethodDelete, "/"+id, nil)

		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %v, got %v", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		rrGet := makeRequest(http.MethodGet, "/"+id, nil)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("expected status %v for deleted product, got %v", http.StatusNotFound, rrGet.Code)
		}
	})
}
