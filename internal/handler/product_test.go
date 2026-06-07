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

func TestCreateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	product := domain.Product{Name: "Test Product", Price: 10.0}
	body, _ := json.Marshal(product)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err := json.NewDecoder(rr.Body).Decode(&createdProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if createdProduct.Name != "Test Product" {
		t.Errorf("handler returned unexpected body: got %v want %v", createdProduct.Name, "Test Product")
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
}

func TestGetProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Seed data
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(product)

	req := httptest.NewRequest("GET", "/1", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	err := json.NewDecoder(rr.Body).Decode(&returnedProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.ID != "1" {
		t.Errorf("handler returned unexpected body: got %v want %v", returnedProduct.ID, "1")
	}
}

func TestUpdateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Seed data
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req := httptest.NewRequest("PUT", "/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	err := json.NewDecoder(rr.Body).Decode(&returnedProduct)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.Name != "Updated Product" {
		t.Errorf("handler returned unexpected body: got %v want %v", returnedProduct.Name, "Updated Product")
	}
}

func TestDeleteProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Seed data
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(product)

	req := httptest.NewRequest("DELETE", "/1", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted")
	}
}

func TestListProducts(t *testing.T) {
	repo := repository.NewProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// Seed data
	repo.Create(domain.Product{ID: "1", Name: "Test Product 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Test Product 2", Price: 20.0})

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	err := json.NewDecoder(rr.Body).Decode(&products)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("handler returned unexpected number of products: got %v want %v", len(products), 2)
	}
}
