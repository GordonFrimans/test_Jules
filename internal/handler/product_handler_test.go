package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)

	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	product := &domain.Product{ID: "123", Name: "Test Product", Price: 10.5}
	repo.Create(context.Background(), product)

	req, err := http.NewRequest("GET", "/123", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var retrievedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&retrievedProduct)

	if retrievedProduct.ID != product.ID {
		t.Errorf("expected ID %s, got %s", product.ID, retrievedProduct.ID)
	}
}
