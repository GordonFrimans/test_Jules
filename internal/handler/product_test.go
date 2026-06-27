package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func setupTestRouter() (*chi.Mux, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)

	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	return r, repo
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupTestRouter()

	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var responseProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&responseProduct); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if responseProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
	if responseProduct.Name != product.Name {
		t.Errorf("expected product Name %v, got %v", product.Name, responseProduct.Name)
	}
}

func TestGetProduct(t *testing.T) {
	r, repo := setupTestRouter()

	product := &domain.Product{ID: "test-id", Name: "Test Product", Price: 10.99}
	repo.Create(product)

	req, _ := http.NewRequest(http.MethodGet, "/test-id", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var responseProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&responseProduct)

	if responseProduct.ID != product.ID {
		t.Errorf("expected product ID %v, got %v", product.ID, responseProduct.ID)
	}
}

func TestGetAllProducts(t *testing.T) {
	r, repo := setupTestRouter()

	repo.Create(&domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(&domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupTestRouter()

	product := &domain.Product{ID: "test-id", Name: "Old Name", Price: 10.0}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "New Name", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest(http.MethodPut, "/test-id", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	fetchedProduct, _ := repo.GetByID("test-id")
	if fetchedProduct.Name != "New Name" {
		t.Errorf("expected product Name to be updated, got %v", fetchedProduct.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupTestRouter()

	product := &domain.Product{ID: "test-id", Name: "Product to Delete", Price: 10.0}
	repo.Create(product)

	req, _ := http.NewRequest(http.MethodDelete, "/test-id", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID("test-id")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
