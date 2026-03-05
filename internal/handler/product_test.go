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
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)
	r := h.Routes()

	// Helper for executing requests
	executeRequest := func(req *http.Request) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		return rr
	}

	// 1. Create a Product
	t.Run("Create Product", func(t *testing.T) {
		body := []byte(`{"name":"Smartphone","price":599.99}`)
		req, _ := http.NewRequest(http.MethodPost, "/", bytes.NewBuffer(body))
		rr := executeRequest(req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("expected status %v, got %v", http.StatusCreated, status)
		}

		var created domain.Product
		json.NewDecoder(rr.Body).Decode(&created)
		if created.ID == "" {
			t.Error("expected ID to be generated")
		}
	})

	// Add another dummy product to have two
	repo.Create(context.Background(), &domain.Product{Name: "Laptop", Price: 1200})

	// 2. Get All Products
	t.Run("Get All Products", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		rr := executeRequest(req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, status)
		}

		var products []domain.Product
		json.NewDecoder(rr.Body).Decode(&products)
		if len(products) != 2 {
			t.Errorf("expected 2 products, got %d", len(products))
		}
	})

	// 3. Get By ID
	t.Run("Get Product By ID", func(t *testing.T) {
		all, _ := repo.GetAll(context.Background())
		id := all[0].ID

		req, _ := http.NewRequest(http.MethodGet, "/"+id, nil)
		rr := executeRequest(req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, status)
		}

		var product domain.Product
		json.NewDecoder(rr.Body).Decode(&product)
		if product.ID != id {
			t.Errorf("expected id %v, got %v", id, product.ID)
		}
	})

	// 4. Update
	t.Run("Update Product", func(t *testing.T) {
		all, _ := repo.GetAll(context.Background())
		id := all[0].ID

		body := []byte(`{"name":"UpdatedName","price":999.99}`)
		req, _ := http.NewRequest(http.MethodPut, "/"+id, bytes.NewBuffer(body))
		rr := executeRequest(req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("expected status %v, got %v", http.StatusOK, status)
		}

		fetched, _ := repo.GetByID(context.Background(), id)
		if fetched.Name != "UpdatedName" {
			t.Errorf("expected name UpdatedName, got %s", fetched.Name)
		}
	})

	// 5. Delete
	t.Run("Delete Product", func(t *testing.T) {
		all, _ := repo.GetAll(context.Background())
		id := all[0].ID

		req, _ := http.NewRequest(http.MethodDelete, "/"+id, nil)
		rr := executeRequest(req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("expected status %v, got %v", http.StatusNoContent, status)
		}

		_, err := repo.GetByID(context.Background(), id)
		if err != repository.ErrNotFound {
			t.Errorf("expected ErrNotFound, got %v", err)
		}
	})
}
