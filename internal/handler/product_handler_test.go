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

func TestProductHandler_CreateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Router()

	productPayload := map[string]interface{}{
		"name":  "New Product",
		"price": 15.5,
	}
	body, _ := json.Marshal(productPayload)

	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if createdProduct.Name != productPayload["name"] {
		t.Errorf("expected product name %v, got %v", productPayload["name"], createdProduct.Name)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set")
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	product := domain.Product{ID: "123", Name: "Existing Product", Price: 10.0}
	repo.Create(product)

	handler := NewProductHandler(repo)
	router := handler.Router()

	req := httptest.NewRequest("GET", "/123", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProduct)

	if fetchedProduct.ID != "123" {
		t.Errorf("expected product ID 123, got %v", fetchedProduct.ID)
	}

	reqNotFound := httptest.NewRequest("GET", "/nonexistent", nil)
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	product := domain.Product{ID: "123", Name: "Old Product", Price: 10.0}
	repo.Create(product)

	handler := NewProductHandler(repo)
	router := handler.Router()

	updatePayload := map[string]interface{}{
		"name":  "Updated Product",
		"price": 20.0,
	}
	body, _ := json.Marshal(updatePayload)

	req := httptest.NewRequest("PUT", "/123", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&updatedProduct)

	if updatedProduct.Name != updatePayload["name"] {
		t.Errorf("expected updated name %v, got %v", updatePayload["name"], updatedProduct.Name)
	}

	reqNotFound := httptest.NewRequest("PUT", "/nonexistent", bytes.NewReader(body))
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	product := domain.Product{ID: "123", Name: "Product to Delete", Price: 10.0}
	repo.Create(product)

	handler := NewProductHandler(repo)
	router := handler.Router()

	req := httptest.NewRequest("DELETE", "/123", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	reqNotFound := httptest.NewRequest("DELETE", "/nonexistent", nil)
	rrNotFound := httptest.NewRecorder()
	router.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for missing product: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_ListProducts(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	repo.Create(domain.Product{ID: "1", Name: "Prod 1", Price: 10})
	repo.Create(domain.Product{ID: "2", Name: "Prod 2", Price: 20})

	handler := NewProductHandler(repo)
	router := handler.Router()

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}
