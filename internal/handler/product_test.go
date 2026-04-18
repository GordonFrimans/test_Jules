package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/handler"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

func TestProductHandler(t *testing.T) {
	repo := repository.NewProductRepository()
	h := handler.NewProductHandler(repo)

	r := chi.NewRouter()
	h.RegisterRoutes(r)

	// Test Create
	p := domain.Product{Name: "Test", Price: 10.5}
	body, _ := json.Marshal(p)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Error("expected product ID to be generated")
	}

	// Test Get
	req = httptest.NewRequest("GET", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	// Test List
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	// Test Update
	createdProduct.Name = "Updated"
	body, _ = json.Marshal(createdProduct)
	req = httptest.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	// Verify Update
	got, _ := repo.GetByID(context.Background(), createdProduct.ID)
	if got.Name != "Updated" {
		t.Errorf("expected name to be Updated, got %s", got.Name)
	}

	// Test Delete
	req = httptest.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", rr.Code)
	}

	// Verify Delete
	_, err := repo.GetByID(context.Background(), createdProduct.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
