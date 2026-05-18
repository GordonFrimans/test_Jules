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

func setupTestApp() (*ProductHandler, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)
	return h, repo
}

func TestProductHandler_CreateProduct(t *testing.T) {
	h, _ := setupTestApp()
	router := h.Routes()

	product := domain.Product{Name: "New Product", Price: 15.5}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.ID == "" {
		t.Errorf("expected product ID to be populated")
	}
	if returnedProduct.Name != product.Name {
		t.Errorf("handler returned unexpected body: got %v want %v", returnedProduct.Name, product.Name)
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	h, repo := setupTestApp()
	router := h.Routes()

	product := &domain.Product{Name: "Existing Product", Price: 20.0}
	repo.Create(product)

	req, _ := http.NewRequest(http.MethodGet, "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.ID != product.ID {
		t.Errorf("handler returned wrong product ID: got %v want %v", returnedProduct.ID, product.ID)
	}
}

func TestProductHandler_GetProductByID_NotFound(t *testing.T) {
	h, _ := setupTestApp()
	router := h.Routes()

	req, _ := http.NewRequest(http.MethodGet, "/nonexistent", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	h, repo := setupTestApp()
	router := h.Routes()

	product := &domain.Product{Name: "Old Product", Price: 10.0}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "Updated Product", Price: 15.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest(http.MethodPut, "/"+product.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.Name != updatedProduct.Name {
		t.Errorf("handler returned unexpected body: got %v want %v", returnedProduct.Name, updatedProduct.Name)
	}
	if returnedProduct.ID != product.ID {
		t.Errorf("expected ID to remain unchanged: got %v want %v", returnedProduct.ID, product.ID)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	h, repo := setupTestApp()
	router := h.Routes()

	product := &domain.Product{Name: "To be deleted", Price: 5.0}
	repo.Create(product)

	req, _ := http.NewRequest(http.MethodDelete, "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Verify deletion
	_, err := repo.GetByID(product.ID)
	if err == nil {
		t.Errorf("expected product to be deleted from repository")
	}
}
