package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/handler"
	"crud-app/internal/repository"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	payload := []byte(`{"name":"New Product","price":99.99}`)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status Created, got %v", rr.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.ID == "" || p.Name != "New Product" || p.Price != 99.99 {
		t.Errorf("unexpected product data: %v", p)
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	product := &domain.Product{ID: "test-1", Name: "P1", Price: 10}
	_ = repo.Create(product)

	req := httptest.NewRequest("GET", "/test-1", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if p.ID != "test-1" {
		t.Errorf("expected ID test-1, got %v", p.ID)
	}
}

func TestProductHandler_GetProduct_NotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	req := httptest.NewRequest("GET", "/non-existent", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status NotFound, got %v", rr.Code)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	product := &domain.Product{ID: "test-1", Name: "P1", Price: 10}
	_ = repo.Create(product)

	payload := []byte(`{"name":"Updated P1","price":20}`)
	req := httptest.NewRequest("PUT", "/test-1", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	gotProduct, _ := repo.GetByID("test-1")
	if gotProduct.Name != "Updated P1" || gotProduct.Price != 20 {
		t.Errorf("product was not updated correctly: %v", gotProduct)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	product := &domain.Product{ID: "test-1", Name: "P1", Price: 10}
	_ = repo.Create(product)

	req := httptest.NewRequest("DELETE", "/test-1", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status NoContent, got %v", rr.Code)
	}

	_, err := repo.GetByID("test-1")
	if err == nil {
		t.Errorf("expected product to be deleted")
	}
}

func TestProductHandler_ListProducts(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	_ = repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10})
	_ = repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 20})

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %v", rr.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}
