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

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	r.Route("/", func(r chi.Router) {
		h.RegisterRoutes(r)
	})

	// 1. Create a product
	productReq := domain.Product{Name: "Test Product", Price: 99.99}
	body, _ := json.Marshal(productReq)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if createdProduct.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got '%v'", createdProduct.Name)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}

	productID := createdProduct.ID

	// 2. Get the product
	req, _ = http.NewRequest("GET", "/"+productID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if fetchedProduct.ID != productID {
		t.Errorf("expected fetched product ID %v, got %v", productID, fetchedProduct.ID)
	}

	// 3. Update the product
	updateReq := domain.Product{Name: "Updated Product", Price: 149.99}
	updateBody, _ := json.Marshal(updateReq)
	req, _ = http.NewRequest("PUT", "/"+productID, bytes.NewBuffer(updateBody))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// 4. Get all products
	req, _ = http.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}

	// 5. Delete the product
	req, _ = http.NewRequest("DELETE", "/"+productID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// 6. Get the deleted product
	req, _ = http.NewRequest("GET", "/"+productID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
