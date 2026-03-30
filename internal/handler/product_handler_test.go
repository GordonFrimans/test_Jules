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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	productData := map[string]interface{}{
		"name":  "New Gadget",
		"price": 49.99,
	}

	body, _ := json.Marshal(productData)

	req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err := json.Unmarshal(rr.Body.Bytes(), &createdProduct)
	if err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	if createdProduct.Name != productData["name"] {
		t.Errorf("Expected product name '%v', got '%v'", productData["name"], createdProduct.Name)
	}
	if createdProduct.ID == "" {
		t.Errorf("Expected non-empty product ID")
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	p := &domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}
	_ = repo.Create(p)

	req, _ := http.NewRequest(http.MethodGet, "/"+p.ID, nil)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var retrievedProduct domain.Product
	err := json.Unmarshal(rr.Body.Bytes(), &retrievedProduct)
	if err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	if retrievedProduct.ID != p.ID {
		t.Errorf("Expected product ID '%v', got '%v'", p.ID, retrievedProduct.ID)
	}
}

func TestProductHandler_GetByID_NotFound(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	req, _ := http.NewRequest(http.MethodGet, "/nonexistent-id", nil)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	p := &domain.Product{
		Name:  "Original Product",
		Price: 10.00,
	}
	_ = repo.Create(p)

	updateData := map[string]interface{}{
		"name":  "Updated Product",
		"price": 20.00,
	}
	body, _ := json.Marshal(updateData)

	req, _ := http.NewRequest(http.MethodPut, "/"+p.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var updatedProduct domain.Product
	err := json.Unmarshal(rr.Body.Bytes(), &updatedProduct)
	if err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	if updatedProduct.Name != updateData["name"] {
		t.Errorf("Expected product name '%v', got '%v'", updateData["name"], updatedProduct.Name)
	}

	// Verify repo is updated
	repoProduct, _ := repo.GetByID(p.ID)
	if repoProduct.Name != updateData["name"] {
		t.Errorf("Expected repo product name '%v', got '%v'", updateData["name"], repoProduct.Name)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	p := &domain.Product{
		Name:  "To be deleted",
		Price: 5.00,
	}
	_ = repo.Create(p)

	req, _ := http.NewRequest(http.MethodDelete, "/"+p.ID, nil)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNoContent)
	}

	// Verify it's actually deleted
	_, err := repo.GetByID(p.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound from repo, got %v", err)
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewInMemoryProductRepo()
	handler := NewProductHandler(repo)
	r := handler.Routes()

	_ = repo.Create(&domain.Product{Name: "Product 1", Price: 10.00})
	_ = repo.Create(&domain.Product{Name: "Product 2", Price: 20.00})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var products []domain.Product
	err := json.Unmarshal(rr.Body.Bytes(), &products)
	if err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}
