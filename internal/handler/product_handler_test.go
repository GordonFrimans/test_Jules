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
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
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
		t.Errorf("expected product name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestGetAllProducts(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

	handler := NewProductHandler(repo)
	r := handler.Routes()

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestGetProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Test Product", Price: 10.0})

	handler := NewProductHandler(repo)
	r := handler.Routes()

	req, _ := http.NewRequest("GET", "/1", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != "1" {
		t.Errorf("expected product ID 1, got %s", fetchedProduct.ID)
	}
}

func TestGetProductNotFound(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	req, _ := http.NewRequest("GET", "/999", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestUpdateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Old Product", Price: 10.0})

	handler := NewProductHandler(repo)
	r := handler.Routes()

	updatedProduct := domain.Product{Name: "New Product", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest("PUT", "/1", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	p, _ := repo.GetByID("1")
	if p.Name != "New Product" {
		t.Errorf("expected product name to be updated, got %s", p.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Test Product", Price: 10.0})

	handler := NewProductHandler(repo)
	r := handler.Routes()

	req, _ := http.NewRequest("DELETE", "/1", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNoContent)
	}

	_, err := repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted, got err: %v", err)
	}
}
