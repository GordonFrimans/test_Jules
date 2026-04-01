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

func setupTestApp() (*ProductHandler, repository.ProductRepository) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)
	return handler, repo
}

func TestProductHandler_Create(t *testing.T) {
	handler, _ := setupTestApp()
	router := handler.Routes()

	product := domain.Product{Name: "Test Product", Price: 15.50}
	body, _ := json.Marshal(product)
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&createdProduct); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if createdProduct.ID == "" || createdProduct.Name != "Test Product" {
		t.Errorf("created product doesn't match expected data")
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	handler, repo := setupTestApp()
	router := handler.Routes()

	product := &domain.Product{Name: "Existing Product", Price: 10.0}
	_ = repo.Create(product)

	req := httptest.NewRequest("GET", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetched domain.Product
	json.NewDecoder(rr.Body).Decode(&fetched)
	if fetched.ID != product.ID || fetched.Name != product.Name {
		t.Errorf("fetched product doesn't match expected data")
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	handler, repo := setupTestApp()
	router := handler.Routes()

	repo.Create(&domain.Product{Name: "P1", Price: 10.0})
	repo.Create(&domain.Product{Name: "P2", Price: 20.0})

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	json.NewDecoder(rr.Body).Decode(&products)
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_Update(t *testing.T) {
	handler, repo := setupTestApp()
	router := handler.Routes()

	product := &domain.Product{Name: "Old Product", Price: 10.0}
	_ = repo.Create(product)

	updatePayload := domain.Product{Name: "Updated Product", Price: 15.0}
	body, _ := json.Marshal(updatePayload)
	req := httptest.NewRequest("PUT", "/"+product.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	updated, _ := repo.GetByID(product.ID)
	if updated.Name != "Updated Product" || updated.Price != 15.0 {
		t.Errorf("product was not updated in repo")
	}
}

func TestProductHandler_Delete(t *testing.T) {
	handler, repo := setupTestApp()
	router := handler.Routes()

	product := &domain.Product{Name: "To Delete", Price: 10.0}
	_ = repo.Create(product)

	req := httptest.NewRequest("DELETE", "/"+product.ID, nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted from repo")
	}
}
