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

func setupTestHandler() (*ProductHandler, *chi.Mux) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return h, r
}

func TestCreateProduct(t *testing.T) {
	_, r := setupTestHandler()

	product := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.ID == "" {
		t.Error("expected product ID to be generated")
	}
	if p.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, p.Name)
	}
	if p.Price != product.Price {
		t.Errorf("expected price %v, got %v", product.Price, p.Price)
	}
}

func TestGetProduct(t *testing.T) {
	h, r := setupTestHandler()

	// Add a product directly to the repository
	p := domain.Product{ID: "123", Name: "Existing Product", Price: 50.0}
	h.repo.Create(p)

	req, _ := http.NewRequest(http.MethodGet, "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.ID != p.ID || returnedProduct.Name != p.Name || returnedProduct.Price != p.Price {
		t.Errorf("returned product does not match expected product")
	}
}

func TestGetProductNotFound(t *testing.T) {
	_, r := setupTestHandler()

	req, _ := http.NewRequest(http.MethodGet, "/999", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestUpdateProduct(t *testing.T) {
	h, r := setupTestHandler()

	p := domain.Product{ID: "123", Name: "Old Name", Price: 10.0}
	h.repo.Create(p)

	updatedProduct := domain.Product{Name: "New Name", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest(http.MethodPut, "/123", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var returnedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if returnedProduct.Name != updatedProduct.Name || returnedProduct.Price != updatedProduct.Price {
		t.Errorf("returned product was not updated correctly")
	}

	// Verify in repo
	inRepo, _ := h.repo.Get("123")
	if inRepo.Name != updatedProduct.Name {
		t.Errorf("product in repo was not updated")
	}
}

func TestDeleteProduct(t *testing.T) {
	h, r := setupTestHandler()

	p := domain.Product{ID: "123", Name: "To Be Deleted", Price: 10.0}
	h.repo.Create(p)

	req, _ := http.NewRequest(http.MethodDelete, "/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := h.repo.Get("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted from repo")
	}
}

func TestListProducts(t *testing.T) {
	h, r := setupTestHandler()

	h.repo.Create(domain.Product{ID: "1", Name: "P1", Price: 10.0})
	h.repo.Create(domain.Product{ID: "2", Name: "P2", Price: 20.0})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
