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
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	// Helper to send request and return response
	executeRequest := func(req *http.Request) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	var createdProductID string

	t.Run("Create", func(t *testing.T) {
		product := domain.Product{Name: "Test Product", Price: 99.99}
		body, _ := json.Marshal(product)
		req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))

		rr := executeRequest(req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		var responseProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &responseProduct)
		if responseProduct.ID == "" {
			t.Errorf("expected generated ID, got empty")
		}
		if responseProduct.Name != product.Name {
			t.Errorf("expected name %v, got %v", product.Name, responseProduct.Name)
		}

		createdProductID = responseProduct.ID
	})

	t.Run("Get", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rr := executeRequest(req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var responseProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &responseProduct)
		if responseProduct.ID != createdProductID {
			t.Errorf("expected ID %v, got %v", createdProductID, responseProduct.ID)
		}
	})

	t.Run("GetAll", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := executeRequest(req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var responseProducts []domain.Product
		json.Unmarshal(rr.Body.Bytes(), &responseProducts)
		if len(responseProducts) != 1 {
			t.Errorf("expected 1 product, got %v", len(responseProducts))
		}
	})

	t.Run("Update", func(t *testing.T) {
		updatedProduct := domain.Product{Name: "Updated Product", Price: 199.99}
		body, _ := json.Marshal(updatedProduct)
		req, _ := http.NewRequest("PUT", "/"+createdProductID, bytes.NewBuffer(body))
		rr := executeRequest(req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, rr.Code)
		}

		var responseProduct domain.Product
		json.Unmarshal(rr.Body.Bytes(), &responseProduct)
		if responseProduct.Name != updatedProduct.Name {
			t.Errorf("expected updated name %v, got %v", updatedProduct.Name, responseProduct.Name)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/"+createdProductID, nil)
		rr := executeRequest(req)

		if rr.Code != http.StatusNoContent {
			t.Errorf("expected status %v, got %v", http.StatusNoContent, rr.Code)
		}

		// Verify deletion
		reqVerify, _ := http.NewRequest("GET", "/"+createdProductID, nil)
		rrVerify := executeRequest(reqVerify)
		if rrVerify.Code != http.StatusNotFound {
			t.Errorf("expected status %v for deleted product, got %v", http.StatusNotFound, rrVerify.Code)
		}
	})
}
