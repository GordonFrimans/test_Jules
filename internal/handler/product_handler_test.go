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

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// 1. List empty
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// 2. Create product
	payload := []byte(`{"name":"test product","price":10.5}`)
	req = httptest.NewRequest("POST", "/", bytes.NewBuffer(payload))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if createdProduct.Name != "test product" || createdProduct.Price != 10.5 {
		t.Errorf("created product does not match payload")
	}
	if createdProduct.ID == "" {
		t.Errorf("created product ID is empty")
	}

	// 3. Get product by ID
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&fetchedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("fetched product ID does not match")
	}

	// 4. Update product
	updatePayload := []byte(`{"name":"updated product","price":20.0}`)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(updatePayload))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var updatedProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&updatedProduct); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if updatedProduct.Name != "updated product" || updatedProduct.Price != 20.0 {
		t.Errorf("updated product does not match payload")
	}

	// 5. Delete product
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// 6. Get deleted product
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
