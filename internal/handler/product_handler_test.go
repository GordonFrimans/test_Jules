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

func TestCreateProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	productHandler := handler.NewProductHandler(repo)

	// Since we are testing on the sub-router returned by Routes()
	router := productHandler.Routes()

	// Test request path is relative to the sub-router ("/")
	reqBody := `{"name": "Test Product", "price": 99.99}`
	req, err := http.NewRequest("POST", "/", bytes.NewBufferString(reqBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if p.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got %v", p.Name)
	}

	if p.Price != 99.99 {
		t.Errorf("expected product price 99.99, got %v", p.Price)
	}

	if p.ID == "" {
		t.Error("expected product ID to be generated, got empty string")
	}
}
