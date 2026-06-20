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
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{
		Name:  "Test Product",
		Price: 9.99,
	}

	body, _ := json.Marshal(product)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.ID == "" {
		t.Errorf("expected product to have an ID")
	}
	if p.Name != product.Name {
		t.Errorf("expected name %q, got %q", product.Name, p.Name)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(p)

	req := httptest.NewRequest(http.MethodGet, "/1", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var responseProduct domain.Product
	if err := json.NewDecoder(w.Body).Decode(&responseProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if responseProduct.ID != p.ID {
		t.Errorf("expected ID %q, got %q", p.ID, responseProduct.ID)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "Original", Price: 10.0}
	repo.Create(p)

	update := domain.Product{Name: "Updated", Price: 15.0}
	body, _ := json.Marshal(update)
	req := httptest.NewRequest(http.MethodPut, "/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	updatedProduct, _ := repo.GetByID("1")
	if updatedProduct.Name != update.Name {
		t.Errorf("expected name %q, got %q", update.Name, updatedProduct.Name)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "To Delete", Price: 10.0}
	repo.Create(p)

	req := httptest.NewRequest(http.MethodDelete, "/1", nil)
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	_, err := repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected error %v, got %v", domain.ErrProductNotFound, err)
	}
}
