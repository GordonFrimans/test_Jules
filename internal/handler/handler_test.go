package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"github.com/go-chi/chi/v5"
)

func TestProductCRUD(t *testing.T) {
	// Setup
	repo := repository.NewMemoryRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()

	r.Route("/products", func(r chi.Router) {
		r.Post("/", h.CreateProduct)
		r.Get("/{id}", h.GetProduct)
		r.Put("/{id}", h.UpdateProduct)
		r.Delete("/{id}", h.DeleteProduct)
	})

	// 1. Create Product
	product := domain.Product{
		Name:  "Test Product",
		Price: 100.0,
	}
	body, _ := json.Marshal(product)
	req, _ := http.NewRequest("POST", "/products/", bytes.NewBuffer(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201 Created, got %d", w.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(w.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Error("Expected product ID to be generated")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, createdProduct.Name)
	}

	// 2. Get Product
	req, _ = http.NewRequest("GET", "/products/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %d", w.Code)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("Expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}

	// 3. Update Product
	createdProduct.Price = 150.0
	body, _ = json.Marshal(createdProduct)
	req, _ = http.NewRequest("PUT", "/products/"+createdProduct.ID, bytes.NewBuffer(body))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %d", w.Code)
	}

	var updatedProduct domain.Product
	json.NewDecoder(w.Body).Decode(&updatedProduct)
	if updatedProduct.Price != 150.0 {
		t.Errorf("Expected price 150.0, got %f", updatedProduct.Price)
	}

	// 4. Delete Product
	req, _ = http.NewRequest("DELETE", "/products/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Expected status 204 No Content, got %d", w.Code)
	}

	// 5. Verify Deletion
	req, _ = http.NewRequest("GET", "/products/"+createdProduct.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 Not Found, got %d", w.Code)
	}
}
