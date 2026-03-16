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

	// 1. Create Product
	newProduct := domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}
	body, _ := json.Marshal(newProduct)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201 Created, got %v", rr.Code)
	}

	var createdProduct domain.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &createdProduct); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if createdProduct.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}
	if createdProduct.Name != newProduct.Name {
		t.Errorf("expected name %s, got %s", newProduct.Name, createdProduct.Name)
	}

	// 2. Get Product
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 OK, got %v", rr.Code)
	}

	var fetchedProduct domain.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &fetchedProduct); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %s, got %s", createdProduct.ID, fetchedProduct.ID)
	}

	// 3. Update Product
	fetchedProduct.Name = "Updated Name"
	updateBody, _ := json.Marshal(fetchedProduct)
	req = httptest.NewRequest(http.MethodPut, "/"+fetchedProduct.ID, bytes.NewBuffer(updateBody))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 OK, got %v", rr.Code)
	}

	var updatedProduct domain.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &updatedProduct); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if updatedProduct.Name != "Updated Name" {
		t.Errorf("expected updated name, got %s", updatedProduct.Name)
	}

	// 4. Get All Products
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 OK, got %v", rr.Code)
	}

	var products []domain.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &products); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// 5. Delete Product
	req = httptest.NewRequest(http.MethodDelete, "/"+updatedProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status 204 No Content, got %v", rr.Code)
	}

	// 6. Get Product - Not Found after delete
	req = httptest.NewRequest(http.MethodGet, "/"+updatedProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404 Not Found, got %v", rr.Code)
	}
}
