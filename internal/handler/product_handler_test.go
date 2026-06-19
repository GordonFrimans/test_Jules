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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)

	body := []byte(`{"name":"New Product","price":15.0}`)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var product domain.Product
	json.NewDecoder(rr.Body).Decode(&product)

	if product.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if product.Name != "New Product" {
		t.Errorf("expected name 'New Product', got '%s'", product.Name)
	}
	if product.Price != 15.0 {
		t.Errorf("expected price 15.0, got %f", product.Price)
	}
}

func TestProductHandler_Get(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)

	product := &domain.Product{ID: "123", Name: "Existing", Price: 10.0}
	repo.Create(product)

	req, _ := http.NewRequest("GET", "/123", nil)
	rr := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var p domain.Product
	json.NewDecoder(rr.Body).Decode(&p)

	if p.ID != "123" {
		t.Errorf("expected id '123', got '%s'", p.ID)
	}

	// Test non-existent
	reqNotFound, _ := http.NewRequest("GET", "/456", nil)
	rrNotFound := httptest.NewRecorder()
	handler.Routes().ServeHTTP(rrNotFound, reqNotFound)

	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("expected status %d for not found, got %d", http.StatusNotFound, rrNotFound.Code)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)

	product := &domain.Product{ID: "123", Name: "Existing", Price: 10.0}
	repo.Create(product)

	body := []byte(`{"name":"Updated Product","price":20.0}`)
	req, _ := http.NewRequest("PUT", "/123", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	updated, _ := repo.GetByID("123")
	if updated.Name != "Updated Product" {
		t.Errorf("expected name 'Updated Product', got '%s'", updated.Name)
	}

	// Update non-existent
	reqNotFound, _ := http.NewRequest("PUT", "/456", bytes.NewBuffer(body))
	rrNotFound := httptest.NewRecorder()
	handler.Routes().ServeHTTP(rrNotFound, reqNotFound)

	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("expected status %d for not found, got %d", http.StatusNotFound, rrNotFound.Code)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)

	product := &domain.Product{ID: "123", Name: "Existing", Price: 10.0}
	repo.Create(product)

	req, _ := http.NewRequest("DELETE", "/123", nil)
	rr := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, rr.Code)
	}

	_, err := repo.GetByID("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Delete non-existent
	reqNotFound, _ := http.NewRequest("DELETE", "/456", nil)
	rrNotFound := httptest.NewRecorder()
	handler.Routes().ServeHTTP(rrNotFound, reqNotFound)

	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("expected status %d for not found, got %d", http.StatusNotFound, rrNotFound.Code)
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)

	repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 1.0})
	repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 2.0})

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
