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
	r := h.Routes()

	// 1. Get empty list
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	err := json.NewDecoder(rr.Body).Decode(&products)
	if err != nil {
		t.Errorf("could not decode response: %v", err)
	}
	if len(products) != 0 {
		t.Errorf("expected empty list, got %v", len(products))
	}

	// 2. Create product
	newProduct := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(newProduct)
	req = httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&createdProduct)
	if err != nil {
		t.Errorf("could not decode response: %v", err)
	}
	if createdProduct.ID == "" {
		t.Error("expected non-empty ID")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("expected name %v, got %v", newProduct.Name, createdProduct.Name)
	}

	// 3. Get product by ID
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if err != nil {
		t.Errorf("could not decode response: %v", err)
	}
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %v, got %v", createdProduct.ID, fetchedProduct.ID)
	}

	// 4. Update product
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ = json.Marshal(updatedProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var putProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&putProduct)
	if err != nil {
		t.Errorf("could not decode response: %v", err)
	}
	if putProduct.Name != updatedProduct.Name {
		t.Errorf("expected name %v, got %v", updatedProduct.Name, putProduct.Name)
	}
	if putProduct.Price != updatedProduct.Price {
		t.Errorf("expected price %v, got %v", updatedProduct.Price, putProduct.Price)
	}

	// 5. Delete product
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// 6. Get deleted product (should fail)
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
