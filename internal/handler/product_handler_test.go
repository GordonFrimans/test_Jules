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

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Routes()

	// Helper to send requests to the router
	sendRequest := func(method, path string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	t.Run("CreateProduct", func(t *testing.T) {
		p := domain.Product{Name: "Test Product", Price: 99.99}
		body, _ := json.Marshal(p)

		rr := sendRequest("POST", "/", body)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)

		if created.ID == "" {
			t.Error("expected an ID, got empty string")
		}
		if created.Name != "Test Product" {
			t.Errorf("expected name %q, got %q", "Test Product", created.Name)
		}
	})

	t.Run("ListProducts", func(t *testing.T) {
		rr := sendRequest("GET", "/", nil)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var products []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &products)

		if len(products) == 0 {
			t.Error("expected at least one product")
		}
	})

	t.Run("GetProduct", func(t *testing.T) {
		// First get the list to find an ID
		rrList := sendRequest("GET", "/", nil)
		var products []domain.Product
		json.Unmarshal(rrList.Body.Bytes(), &products)

		id := products[0].ID

		rr := sendRequest("GET", "/"+id, nil)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var p domain.Product
		json.Unmarshal(rr.Body.Bytes(), &p)

		if p.ID != id {
			t.Errorf("expected ID %q, got %q", id, p.ID)
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		// First get the list to find an ID
		rrList := sendRequest("GET", "/", nil)
		var products []domain.Product
		json.Unmarshal(rrList.Body.Bytes(), &products)

		id := products[0].ID

		update := domain.Product{Name: "Updated Product", Price: 100.0}
		body, _ := json.Marshal(update)

		rr := sendRequest("PUT", "/"+id, body)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var p domain.Product
		json.Unmarshal(rr.Body.Bytes(), &p)

		if p.Name != "Updated Product" {
			t.Errorf("expected name %q, got %q", "Updated Product", p.Name)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		// First get the list to find an ID
		rrList := sendRequest("GET", "/", nil)
		var products []domain.Product
		json.Unmarshal(rrList.Body.Bytes(), &products)

		id := products[0].ID

		rr := sendRequest("DELETE", "/"+id, nil)

		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %v, got %v", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		rrGet := sendRequest("GET", "/"+id, nil)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("expected status %v after deletion, got %v", http.StatusNotFound, rrGet.Code)
		}
	})
}
