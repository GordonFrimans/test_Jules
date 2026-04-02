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

func TestProductCRUD(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	h.RegisterRoutes(r)

	// Create Product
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

	if createdProduct.ID == "" {
		t.Errorf("expected product to have an ID")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, createdProduct.Name)
	}

	// Get Product
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Update Product
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ = json.Marshal(updatedProduct)
	req, _ = http.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Delete Product
	req, _ = http.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Get Deleted Product
	req, _ = http.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
