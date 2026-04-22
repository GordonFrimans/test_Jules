package handler

import (
	"bytes"
	"context"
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

	// Add initial product
	p1 := &domain.Product{ID: "1", Name: "Phone", Price: 499.99}
	repo.Create(context.Background(), p1)

	t.Run("GetAllProducts", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 1 {
			t.Errorf("expected 1 product, got %d", len(products))
		}
	})

	t.Run("GetProduct", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/1", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.Name != "Phone" {
			t.Errorf("expected Phone, got %s", p.Name)
		}
	})

	t.Run("GetProductNotFound", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/999", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	t.Run("CreateProduct", func(t *testing.T) {
		payload := []byte(`{"name":"Tablet","price":299.99}`)
		req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(payload))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.Name != "Tablet" {
			t.Errorf("expected Tablet, got %s", p.Name)
		}
		if p.ID == "" {
			t.Errorf("expected ID to be generated")
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		payload := []byte(`{"name":"Phone Updated","price":449.99}`)
		req, _ := http.NewRequest(http.MethodPut, "/1", bytes.NewBuffer(payload))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.Name != "Phone Updated" {
			t.Errorf("expected Phone Updated, got %s", p.Name)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, "/1", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		req2, _ := http.NewRequest(http.MethodGet, "/1", nil)
		rr2 := httptest.NewRecorder()
		router.ServeHTTP(rr2, req2)
		if status := rr2.Code; status != http.StatusNotFound {
			t.Errorf("expected 404 after deletion, got %v", status)
		}
	})
}
