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
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	// 1. Create a Product
	t.Run("Create Product", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 10.5}
		body, _ := json.Marshal(product)

		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusCreated)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.ID == "" {
			t.Error("expected product ID to be set")
		}
		if p.Name != product.Name || p.Price != product.Price {
			t.Errorf("expected %v, got %v", product, p)
		}
	})

	// Add product directly to test GET/PUT/DELETE
	testProduct := domain.Product{ID: "test-id", Name: "Existing", Price: 20.0}
	repo.Create(testProduct)

	// 2. Get Product
	t.Run("Get Product", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/test-id", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.ID != testProduct.ID {
			t.Errorf("expected ID %v, got %v", testProduct.ID, p.ID)
		}
	})

	// 3. Update Product
	t.Run("Update Product", func(t *testing.T) {
		updated := domain.Product{Name: "Updated", Price: 25.0}
		body, _ := json.Marshal(updated)

		req, _ := http.NewRequest("PUT", "/test-id", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusOK)
		}

		var p domain.Product
		json.NewDecoder(rr.Body).Decode(&p)
		if p.Name != "Updated" || p.Price != 25.0 {
			t.Errorf("expected updated product, got %v", p)
		}
	})

	// 4. Delete Product
	t.Run("Delete Product", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/test-id", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v",
				status, http.StatusNoContent)
		}

		// Verify deletion
		reqVerify, _ := http.NewRequest("GET", "/test-id", nil)
		rrVerify := httptest.NewRecorder()
		router.ServeHTTP(rrVerify, reqVerify)
		if status := rrVerify.Code; status != http.StatusNotFound {
			t.Errorf("expected 404 after deletion, got %v", status)
		}
	})
}
