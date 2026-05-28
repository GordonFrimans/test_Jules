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

	body := []byte(`{"name":"Test Product","price":10.5}`)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)
	if p.Name != "Test Product" || p.Price != 10.5 {
		t.Errorf("handler returned unexpected body: got %v", p)
	}
	if p.ID == "" {
		t.Errorf("expected product ID to be set")
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "123", Name: "P1", Price: 10}
	repo.Create(p)

	req, _ := http.NewRequest("GET", "/123", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var retrieved domain.Product
	json.NewDecoder(rr.Body).Decode(&retrieved)
	if retrieved.ID != "123" || retrieved.Name != "P1" {
		t.Errorf("handler returned unexpected body: got %v", retrieved)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "123", Name: "P1", Price: 10}
	repo.Create(p)

	body := []byte(`{"name":"P1 Updated","price":15.0}`)
	req, _ := http.NewRequest("PUT", "/123", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	retrieved, _ := repo.GetByID("123")
	if retrieved.Name != "P1 Updated" || retrieved.Price != 15.0 {
		t.Errorf("expected product to be updated, got %v", retrieved)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "123", Name: "P1", Price: 10}
	repo.Create(p)

	req, _ := http.NewRequest("DELETE", "/123", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}
