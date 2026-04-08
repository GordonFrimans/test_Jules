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

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)

	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err = json.NewDecoder(rr.Body).Decode(&createdProduct)
	if err != nil {
		t.Fatal(err)
	}

	if createdProduct.Name != product.Name {
		t.Errorf("handler returned unexpected body: got name %v want %v", createdProduct.Name, product.Name)
	}
	if createdProduct.ID == "" {
		t.Errorf("handler returned empty ID")
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	product := domain.Product{ID: "123", Name: "Test Product", Price: 10.5}
	repo.Create(product)

	handler := NewProductHandler(repo)
	router := handler.Routes()

	req, err := http.NewRequest("GET", "/123", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
