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

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	// Valid product creation
	productJSON := []byte(`{"name":"Test Product","price":99.99}`)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(productJSON))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var p domain.Product
	err := json.NewDecoder(rr.Body).Decode(&p)
	if err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if p.ID == "" || p.Name != "Test Product" || p.Price != 99.99 {
		t.Errorf("handler returned unexpected body: %v", rr.Body.String())
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	// Add product to test getting
	product := &domain.Product{Name: "Existing Product", Price: 50.0}
	repo.Create(product)

	req, _ := http.NewRequest("GET", "/"+product.ID, nil) // relative path to mount point
	rr := httptest.NewRecorder()

	// Need routing to extract path parameter
	router := h.Routes()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)
	if p.ID != product.ID || p.Name != "Existing Product" {
		t.Errorf("retrieved product doesn't match: %+v", p)
	}

	// Test not found
	reqNotFound, _ := http.NewRequest("GET", "/nonexistent", nil)
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("expected 404, got %v", status)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	// Setup initial product
	product := &domain.Product{Name: "Original", Price: 10.0}
	repo.Create(product)

	updatedJSON := []byte(`{"name":"Updated Product","price":20.0}`)
	req, _ := http.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(updatedJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)
	if p.Name != "Updated Product" || p.Price != 20.0 {
		t.Errorf("returned product wasn't updated: %+v", p)
	}

	// Test update not found
	reqNotFound, _ := http.NewRequest("PUT", "/nonexistent", bytes.NewBuffer(updatedJSON))
	rrNotFound := httptest.NewRecorder()
	h.Routes().ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("expected 404, got %v", status)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	product := &domain.Product{Name: "To Delete", Price: 10.0}
	repo.Create(product)

	req, _ := http.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Ensure it's deleted
	_, err := repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test delete not found
	reqNotFound, _ := http.NewRequest("DELETE", "/nonexistent", nil)
	rrNotFound := httptest.NewRecorder()
	h.Routes().ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("expected 404, got %v", status)
	}
}

func TestProductHandler_ListProducts(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	// Add products
	repo.Create(&domain.Product{Name: "Prod1", Price: 10.0})
	repo.Create(&domain.Product{Name: "Prod2", Price: 20.0})

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 2 {
		t.Errorf("expected 2 products in list, got %d", len(products))
	}
}
