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

func setupTestRouter() (*chi.Mux, *repository.MemoryProductRepository) {
	repo := repository.NewMemoryProductRepository()
	h := handler.NewProductHandler(repo)

	r := chi.NewRouter()
	r.Route("/", h.RegisterRoutes) // Note: mounting at root for tests since we're testing the sub-router

	return r, repo
}

func TestProductHandler_Create(t *testing.T) {
	r, _ := setupTestRouter()

	p := domain.Product{Name: "Test Product", Price: 10.0}
	body, _ := json.Marshal(p)

	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var created domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil {
		t.Fatalf("expected no error decoding response, got %v", err)
	}

	if created.ID == "" {
		t.Fatalf("expected product ID to be set")
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	r, repo := setupTestRouter()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(context.Background(), p)

	req := httptest.NewRequest("GET", "/"+p.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var fetched domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&fetched); err != nil {
		t.Fatalf("expected no error decoding response, got %v", err)
	}

	if fetched.ID != p.ID || fetched.Name != p.Name || fetched.Price != p.Price {
		t.Fatalf("expected fetched product to match created product")
	}
}

func TestProductHandler_GetByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req := httptest.NewRequest("GET", "/non-existent", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	r, repo := setupTestRouter()

	repo.Create(context.Background(), &domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(context.Background(), &domain.Product{Name: "Product 2", Price: 20.0})

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("expected no error decoding response, got %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_Update(t *testing.T) {
	r, repo := setupTestRouter()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(context.Background(), p)

	p.Name = "Updated Product"
	p.Price = 20.0
	body, _ := json.Marshal(p)

	req := httptest.NewRequest("PUT", "/"+p.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	fetched, _ := repo.GetByID(context.Background(), p.ID)
	if fetched.Name != "Updated Product" || fetched.Price != 20.0 {
		t.Fatalf("expected product to be updated")
	}
}

func TestProductHandler_Delete(t *testing.T) {
	r, repo := setupTestRouter()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(context.Background(), p)

	req := httptest.NewRequest("DELETE", "/"+p.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rr.Code)
	}

	_, err := repo.GetByID(context.Background(), p.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
