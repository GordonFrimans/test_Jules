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

func setupTestEnvironment() (*chi.Mux, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return r, repo
}

func TestProductHandler_CreateProduct(t *testing.T) {
	r, _ := setupTestEnvironment()

	product := domain.Product{Name: "Test Product", Price: 15.5}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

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
		t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetAllProducts(t *testing.T) {
	r, repo := setupTestEnvironment()
	repo.Create(&domain.Product{Name: "Prod1", Price: 10})
	repo.Create(&domain.Product{Name: "Prod2", Price: 20})

	req, _ := http.NewRequest("GET", "/", nil)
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

func TestProductHandler_GetProductByID(t *testing.T) {
	r, repo := setupTestEnvironment()
	product := &domain.Product{Name: "Prod1", Price: 10}
	repo.Create(product)

	req, _ := http.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)
	if fetchedProduct.ID != product.ID {
		t.Errorf("expected ID %s, got %s", product.ID, fetchedProduct.ID)
	}
}

func TestProductHandler_GetProductByID_NotFound(t *testing.T) {
	r, _ := setupTestEnvironment()

	req, _ := http.NewRequest("GET", "/non-existent-id", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	r, repo := setupTestEnvironment()
	product := &domain.Product{Name: "Prod1", Price: 10}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "Updated Prod", Price: 15}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	fetched, _ := repo.GetByID(product.ID)
	if fetched.Name != "Updated Prod" {
		t.Errorf("expected updated name, got %s", fetched.Name)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	r, repo := setupTestEnvironment()
	product := &domain.Product{Name: "Prod1", Price: 10}
	repo.Create(product)

	req, _ := http.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted")
	}
}
