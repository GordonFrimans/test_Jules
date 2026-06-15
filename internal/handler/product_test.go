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
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	r := chi.NewRouter()
	h.RegisterRoutes(r)

	var createdProductID string

	t.Run("Create Product", func(t *testing.T) {
		reqBody := CreateProductRequest{
			Name:  "Test Product",
			Price: 10.5,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var resp domain.Product
		json.Unmarshal(rr.Body.Bytes(), &resp)

		if resp.Name != "Test Product" || resp.Price != 10.5 || resp.ID == "" {
			t.Errorf("handler returned unexpected body: %v", resp)
		}
		createdProductID = resp.ID
	})

	t.Run("Get All Products", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var resp []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &resp)

		if len(resp) != 1 || resp[0].ID != createdProductID {
			t.Errorf("handler returned unexpected body: %v", resp)
		}
	})

	t.Run("Get Product by ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var resp domain.Product
		json.Unmarshal(rr.Body.Bytes(), &resp)

		if resp.ID != createdProductID || resp.Name != "Test Product" {
			t.Errorf("handler returned unexpected body: %v", resp)
		}
	})

	t.Run("Update Product", func(t *testing.T) {
		reqBody := UpdateProductRequest{
			Name:  "Updated Product",
			Price: 20.0,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var resp domain.Product
		json.Unmarshal(rr.Body.Bytes(), &resp)

		if resp.Name != "Updated Product" || resp.Price != 20.0 {
			t.Errorf("handler returned unexpected body: %v", resp)
		}
	})

	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}
	})

	t.Run("Get Deleted Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := httptest.NewRecorder()

		r.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}
