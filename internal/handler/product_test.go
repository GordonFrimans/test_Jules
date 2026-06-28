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

func setupTestRouter() (*repository.MemoryRepository, http.Handler) {
	repo := repository.NewMemoryRepository()
	handler := NewProductHandler(repo)
	return repo, handler.Routes()
}

func TestCreate(t *testing.T) {
	_, r := setupTestRouter()

	product := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)

	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, createdProduct.Name)
	}
}

func TestRead(t *testing.T) {
	repo, r := setupTestRouter()

	product := domain.Product{Name: "Existing Product", Price: 10.0}
	repo.Create(nil, &product)

	req, _ := http.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestUpdate(t *testing.T) {
	repo, r := setupTestRouter()

	product := domain.Product{Name: "Old Name", Price: 10.0}
	repo.Create(nil, &product)

	updatedProduct := domain.Product{Name: "New Name", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	fetchedProduct, _ := repo.GetByID(nil, product.ID)
	if fetchedProduct.Name != "New Name" {
		t.Errorf("expected updated name, got %v", fetchedProduct.Name)
	}
}

func TestDelete(t *testing.T) {
	repo, r := setupTestRouter()

	product := domain.Product{Name: "To Delete", Price: 10.0}
	repo.Create(nil, &product)

	req, _ := http.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID(nil, product.ID)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestList(t *testing.T) {
	repo, r := setupTestRouter()

	repo.Create(nil, &domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(nil, &domain.Product{Name: "Product 2", Price: 20.0})

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}
