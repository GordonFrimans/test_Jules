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

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	h.RegisterRoutes(r)

	product := domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, createdProduct.Name)
	}
	if createdProduct.Price != product.Price {
		t.Errorf("expected price %v, got %v", product.Price, createdProduct.Price)
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	h.RegisterRoutes(r)

	// Create a product first
	product := &domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}
	repo.Create(product)

	req, _ := http.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)

	if fetchedProduct.ID != product.ID {
		t.Errorf("expected ID %v, got %v", product.ID, fetchedProduct.ID)
	}
}
