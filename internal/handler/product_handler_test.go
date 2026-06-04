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

func setupTest() (*ProductHandler, repository.ProductRepository) {
	repo := repository.NewInMemoryProductRepository()
	handler := NewProductHandler(repo)
	return handler, repo
}

func TestProductHandler_CreateProduct(t *testing.T) {
	handler, _ := setupTest()
	router := handler.Routes()

	product := domain.Product{Name: "Test Product", Price: 10.0}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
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

	if createdProduct.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected Name %s, got %s", product.Name, createdProduct.Name)
	}
}

func TestProductHandler_GetProduct(t *testing.T) {
	handler, repo := setupTest()
	router := handler.Routes()

	product := &domain.Product{ID: "123", Name: "Test Product", Price: 10.0}
	repo.Create(product)

	t.Run("Existing", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/123", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("NonExisting", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/999", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	handler, repo := setupTest()
	router := handler.Routes()

	repo.Create(&domain.Product{ID: "123", Name: "Old Name", Price: 10.0})

	updateData := domain.Product{Name: "New Name", Price: 20.0}
	body, _ := json.Marshal(updateData)

	req, _ := http.NewRequest("PUT", "/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	updated, _ := repo.Get("123")
	if updated.Name != "New Name" {
		t.Errorf("expected Name 'New Name', got %s", updated.Name)
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	handler, repo := setupTest()
	router := handler.Routes()

	repo.Create(&domain.Product{ID: "123", Name: "Test", Price: 10.0})

	req, _ := http.NewRequest("DELETE", "/123", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	if _, err := repo.Get("123"); err == nil {
		t.Errorf("expected product to be deleted")
	}
}

func TestProductHandler_ListProducts(t *testing.T) {
	handler, repo := setupTest()
	router := handler.Routes()

	repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})
	repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 20.0})

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
