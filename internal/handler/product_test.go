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
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	reqBody := []byte(`{"name":"Test Product","price":10.5}`)
	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var product domain.Product
	err = json.NewDecoder(rr.Body).Decode(&product)
	if err != nil {
		t.Fatal(err)
	}

	if product.Name != "Test Product" {
		t.Errorf("expected product name Test Product, got %v", product.Name)
	}
	if product.ID == "" {
		t.Errorf("expected product ID to be generated")
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	product := domain.Product{ID: "1", Name: "Test", Price: 10.0}
	repo.Create(product)

	handler := NewProductHandler(repo)
	router := handler.Routes()

	req, err := http.NewRequest("GET", "/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)
	if p.ID != "1" {
		t.Errorf("expected product ID 1, got %v", p.ID)
	}
}

func TestProductHandler_GetAllProducts(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Test 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Test 2", Price: 20.0})

	handler := NewProductHandler(repo)
	router := handler.Routes()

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
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Test", Price: 10.0})

	handler := NewProductHandler(repo)
	router := handler.Routes()

	reqBody := []byte(`{"name":"Updated","price":20.0}`)
	req, err := http.NewRequest("PUT", "/1", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)
	if p.Name != "Updated" {
		t.Errorf("expected product name Updated, got %v", p.Name)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Test", Price: 10.0})

	handler := NewProductHandler(repo)
	router := handler.Routes()

	req, err := http.NewRequest("DELETE", "/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
