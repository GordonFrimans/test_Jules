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

func setupTestRouter() (chi.Router, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	return handler.Routes(), repo
}

func TestCreateProduct(t *testing.T) {
	r, _ := setupTestRouter()

	product := domain.Product{Name: "New Product", Price: 15.5}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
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
		t.Error("expected product ID to be set")
	}
	if p.Name != "New Product" {
		t.Errorf("expected Name New Product, got %s", p.Name)
	}
}

func TestGetProduct(t *testing.T) {
	r, repo := setupTestRouter()
	repo.Create(&domain.Product{ID: "1", Name: "Existing Product", Price: 10.0})

	req, _ := http.NewRequest(http.MethodGet, "/1", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.ID != "1" || p.Name != "Existing Product" {
		t.Errorf("got unexpected product: %+v", p)
	}

	// Test Not Found
	reqNotFound, _ := http.NewRequest(http.MethodGet, "/2", nil)
	rrNotFound := httptest.NewRecorder()
	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestUpdateProduct(t *testing.T) {
	r, repo := setupTestRouter()
	repo.Create(&domain.Product{ID: "1", Name: "Old Product", Price: 10.0})

	updatedProduct := domain.Product{Name: "Updated Product", Price: 25.0}
	body, _ := json.Marshal(updatedProduct)

	req, _ := http.NewRequest(http.MethodPut, "/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.ID != "1" || p.Name != "Updated Product" || p.Price != 25.0 {
		t.Errorf("got unexpected updated product: %+v", p)
	}

	// Test Not Found
	reqNotFound, _ := http.NewRequest(http.MethodPut, "/2", bytes.NewBuffer(body))
	rrNotFound := httptest.NewRecorder()
	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestDeleteProduct(t *testing.T) {
	r, repo := setupTestRouter()
	repo.Create(&domain.Product{ID: "1", Name: "To Be Deleted", Price: 10.0})

	req, _ := http.NewRequest(http.MethodDelete, "/1", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted from repo")
	}

	// Test Not Found
	reqNotFound, _ := http.NewRequest(http.MethodDelete, "/2", nil)
	rrNotFound := httptest.NewRecorder()
	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestListProducts(t *testing.T) {
	r, repo := setupTestRouter()
	repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})
	repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 20.0})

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
