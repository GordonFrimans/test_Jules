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
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Routes()

	// Helper to make requests
	makeRequest := func(method, target string, body []byte) *httptest.ResponseRecorder {
		var req *http.Request
		if body != nil {
			req = httptest.NewRequest(method, target, bytes.NewBuffer(body))
		} else {
			req = httptest.NewRequest(method, target, nil)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// 1. Create a Product
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Laptop", Price: 1500.0}
		body, _ := json.Marshal(product)

		w := makeRequest(http.MethodPost, "/", body)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
		}

		var created domain.Product
		json.Unmarshal(w.Body.Bytes(), &created)

		if created.ID == "" {
			t.Fatalf("expected ID to be set, got empty string")
		}
		if created.Name != "Laptop" {
			t.Fatalf("expected Name to be Laptop, got %s", created.Name)
		}
	})

	// Add an item manually to test Get/Update/Delete
	repo.Create(domain.Product{ID: "test-id", Name: "Mouse", Price: 25.0})

	// 2. Get All Products
	t.Run("Get All Products", func(t *testing.T) {
		w := makeRequest(http.MethodGet, "/", nil)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var products []domain.Product
		json.Unmarshal(w.Body.Bytes(), &products)

		if len(products) < 1 {
			t.Fatalf("expected at least 1 product, got %d", len(products))
		}
	})

	// 3. Get Single Product
	t.Run("Get Product", func(t *testing.T) {
		w := makeRequest(http.MethodGet, "/test-id", nil)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var p domain.Product
		json.Unmarshal(w.Body.Bytes(), &p)

		if p.Name != "Mouse" {
			t.Fatalf("expected Name to be Mouse, got %s", p.Name)
		}
	})

	// 4. Update Product
	t.Run("Update Product", func(t *testing.T) {
		updated := domain.Product{Name: "Gaming Mouse", Price: 50.0}
		body, _ := json.Marshal(updated)

		w := makeRequest(http.MethodPut, "/test-id", body)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var p domain.Product
		json.Unmarshal(w.Body.Bytes(), &p)

		if p.Name != "Gaming Mouse" || p.Price != 50.0 {
			t.Fatalf("expected updated details, got %v", p)
		}
	})

	// 5. Delete Product
	t.Run("Delete Product", func(t *testing.T) {
		w := makeRequest(http.MethodDelete, "/test-id", nil)

		if w.Code != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
		}

		// Verify deletion
		w2 := makeRequest(http.MethodGet, "/test-id", nil)
		if w2.Code != http.StatusNotFound {
			t.Fatalf("expected status %d, got %d", http.StatusNotFound, w2.Code)
		}
	})
}
