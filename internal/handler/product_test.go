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
)

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	body := []byte(`{"name":"Test Product","price":10.5}`)
	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}

	if p.ID == "" {
		t.Error("expected product ID to be generated")
	}
	if p.Name != "Test Product" {
		t.Errorf("expected name to be 'Test Product', got %v", p.Name)
	}
	if p.Price != 10.5 {
		t.Errorf("expected price to be 10.5, got %v", p.Price)
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	// Create a product first
	product := &domain.Product{Name: "Test Product", Price: 10.5}
	repo.Create(product)

	req, err := http.NewRequest("GET", "/"+product.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}

	if p.ID != product.ID {
		t.Errorf("expected ID %v, got %v", product.ID, p.ID)
	}
}

func TestProductHandler_GetByID_NotFound(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	req, err := http.NewRequest("GET", "/non-existent-id", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	// Create a product first
	product := &domain.Product{Name: "Old Product", Price: 10.0}
	repo.Create(product)

	body := []byte(`{"name":"New Product","price":20.0}`)
	req, err := http.NewRequest("PUT", "/"+product.ID, bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}

	if p.Name != "New Product" {
		t.Errorf("expected name to be 'New Product', got %v", p.Name)
	}
	if p.Price != 20.0 {
		t.Errorf("expected price to be 20.0, got %v", p.Price)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	// Create a product first
	product := &domain.Product{Name: "To Delete", Price: 10.0}
	repo.Create(product)

	req, err := http.NewRequest("DELETE", "/"+product.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNoContent)
	}

	// Verify it's deleted
	_, err = repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected error %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	// Create a few products
	repo.Create(&domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(&domain.Product{Name: "Product 2", Price: 20.0})

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()

	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatal(err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}
