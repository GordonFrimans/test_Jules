package handler_test

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/handler"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func setupRouter() (chi.Router, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	h := handler.NewProductHandler(repo)

	return h.Routes(), repo
}

func TestGetAllProducts(t *testing.T) {
	r, repo := setupRouter()

	repo.Create(domain.Product{Name: "Product 1", Price: 10.5})

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)

	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupRouter()

	product := domain.Product{Name: "New Product", Price: 15.0}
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
		t.Errorf("expected generated ID, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, createdProduct.Name)
	}
}

func TestGetProductByID(t *testing.T) {
	r, repo := setupRouter()

	product, _ := repo.Create(domain.Product{ID: "123", Name: "Test Product", Price: 20.0})

	req, _ := http.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupRouter()

	product, _ := repo.Create(domain.Product{ID: "456", Name: "Old Name", Price: 10.0})

	updatedProduct := domain.Product{Name: "New Name", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&resProduct)

	if resProduct.Name != "New Name" {
		t.Errorf("expected name to be updated, got %v", resProduct.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupRouter()

	product, _ := repo.Create(domain.Product{ID: "789", Name: "To Delete", Price: 10.0})

	req, _ := http.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted, got error %v", err)
	}
}
