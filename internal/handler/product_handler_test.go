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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Test case: valid request
	reqBody := []byte(`{"name": "Test Product", "price": 99.99}`)
	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(reqBody))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var product domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&product); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if product.Name != "Test Product" || product.Price != 99.99 {
		t.Errorf("handler returned unexpected body: got %v", product)
	}

	// Test case: invalid request (missing name)
	reqBodyInvalid := []byte(`{"price": 99.99}`)
	reqInvalid, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(reqBodyInvalid))
	rrInvalid := httptest.NewRecorder()

	r.ServeHTTP(rrInvalid, reqInvalid)

	if status := rrInvalid.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code for invalid req: got %v want %v", status, http.StatusBadRequest)
	}
}

func TestProductHandler_Get(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Setup: create a product first
	product := &domain.Product{ID: "123", Name: "Existing Product", Price: 50.0}
	_ = repo.Create(context.Background(), product)

	// Test case: get existing product
	req, _ := http.NewRequest(http.MethodGet, "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if returnedProduct.ID != "123" {
		t.Errorf("handler returned wrong product ID: got %v want 123", returnedProduct.ID)
	}

	// Test case: get non-existent product
	reqNotFound, _ := http.NewRequest(http.MethodGet, "/999", nil)
	rrNotFound := httptest.NewRecorder()

	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Setup: create a product
	product := &domain.Product{ID: "123", Name: "Old Name", Price: 10.0}
	_ = repo.Create(context.Background(), product)

	// Test case: successful update
	reqBody := []byte(`{"name": "New Name", "price": 20.0}`)
	req, _ := http.NewRequest(http.MethodPut, "/123", bytes.NewBuffer(reqBody))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if updatedProduct.Name != "New Name" || updatedProduct.Price != 20.0 {
		t.Errorf("product was not updated correctly: got %v", updatedProduct)
	}

	// Test case: update non-existent product
	reqNotFound, _ := http.NewRequest(http.MethodPut, "/999", bytes.NewBuffer(reqBody))
	rrNotFound := httptest.NewRecorder()

	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Setup: create a product
	product := &domain.Product{ID: "123", Name: "To Be Deleted", Price: 10.0}
	_ = repo.Create(context.Background(), product)

	// Test case: successful delete
	req, _ := http.NewRequest(http.MethodDelete, "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Verify it's actually deleted
	_, err := repo.GetByID(context.Background(), "123")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted, but got error: %v", err)
	}

	// Test case: delete non-existent product
	reqNotFound, _ := http.NewRequest(http.MethodDelete, "/999", nil)
	rrNotFound := httptest.NewRecorder()

	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Setup: create products
	_ = repo.Create(context.Background(), &domain.Product{ID: "1", Name: "Prod 1", Price: 10.0})
	_ = repo.Create(context.Background(), &domain.Product{ID: "2", Name: "Prod 2", Price: 20.0})

	// Test case: list products
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
