package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	product := domain.Product{
		Name:        "Test Product",
		Price:       10.5,
		Description: "A test product",
	}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.CreateProduct(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var created domain.Product
	if err := json.NewDecoder(w.Body).Decode(&created); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if created.ID == "" {
		t.Error("expected product ID to be generated")
	}
	if created.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, created.Name)
	}
}

func TestProductHandler_GetAllProducts(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// Pre-populate
	p1 := &domain.Product{ID: "1", Name: "P1", Price: 10}
	p2 := &domain.Product{ID: "2", Name: "P2", Price: 20}
	repo.Create(context.Background(), p1)
	repo.Create(context.Background(), p2)

	req, _ := http.NewRequest("GET", "/products", nil)
	w := httptest.NewRecorder()

	h.GetAllProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
