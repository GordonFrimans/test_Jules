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

	"github.com/go-chi/chi/v5"
)

func setupRouter() (*chi.Mux, *repository.InMemoryProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	productHandler := handler.NewProductHandler(repo)
	r := chi.NewRouter()
	productHandler.RegisterRoutes(r)
	return r, repo
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupRouter()

	product := domain.Product{Name: "Test Product", Price: 10.5}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)

	if createdProduct.Name != product.Name {
		t.Errorf("handler returned unexpected body: got %v want %v", createdProduct.Name, product.Name)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
}

func TestGetAllProducts(t *testing.T) {
	r, repo := setupRouter()

	repo.Create(domain.Product{ID: "1", Name: "Product 1", Price: 10.0})
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})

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

func TestGetProductByID(t *testing.T) {
	r, repo := setupRouter()

	product := domain.Product{ID: "123", Name: "Product 123", Price: 15.0}
	repo.Create(product)

	req, _ := http.NewRequest("GET", "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)

	if fetchedProduct.ID != product.ID {
		t.Errorf("expected product ID %v, got %v", product.ID, fetchedProduct.ID)
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupRouter()

	product := domain.Product{ID: "123", Name: "Product 123", Price: 15.0}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "Updated Product", Price: 25.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest("PUT", "/123", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)

	if fetchedProduct.Name != updatedProduct.Name {
		t.Errorf("expected updated product name %v, got %v", updatedProduct.Name, fetchedProduct.Name)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupRouter()

	product := domain.Product{ID: "123", Name: "Product 123", Price: 15.0}
	repo.Create(product)

	req, _ := http.NewRequest("DELETE", "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID("123")
	if err == nil {
		t.Errorf("expected product to be deleted")
	}
}
