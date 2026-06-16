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
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	var createdProductID string

	// 1. Create a product
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdProduct domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
			t.Fatal(err)
		}

		if createdProduct.Name != product.Name || createdProduct.Price != product.Price {
			t.Errorf("handler returned unexpected body: got %v want %v", createdProduct, product)
		}

		if createdProduct.ID == "" {
			t.Error("expected ID to be generated")
		}
		createdProductID = createdProduct.ID
	})

	// 2. Get all products
	t.Run("Get All Products", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
			t.Fatal(err)
		}

		if len(products) != 1 {
			t.Errorf("expected 1 product, got %v", len(products))
		}
	})

	// 3. Get product by ID
	t.Run("Get Product by ID", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/"+createdProductID, nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var product domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&product); err != nil {
			t.Fatal(err)
		}

		if product.ID != createdProductID {
			t.Errorf("handler returned unexpected ID: got %v want %v", product.ID, createdProductID)
		}
	})

	// 4. Update product
	t.Run("Update Product", func(t *testing.T) {
		updatedProductData := domain.Product{Name: "Updated Product", Price: 20.0}
		body, _ := json.Marshal(updatedProductData)

		req, err := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var updatedProduct domain.Product
		if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
			t.Fatal(err)
		}

		if updatedProduct.Name != updatedProductData.Name || updatedProduct.Price != updatedProductData.Price {
			t.Errorf("handler returned unexpected body: got %v", updatedProduct)
		}
	})

	// 5. Delete product
	t.Run("Delete Product", func(t *testing.T) {
		req, err := http.NewRequest("DELETE", "/"+createdProductID, nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}
	})

	// 6. Get non-existent product
	t.Run("Get Non-existent Product", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/"+createdProductID, nil) // It was just deleted
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}
