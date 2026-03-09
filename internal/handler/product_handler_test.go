package handler

import (
	"bytes"
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func setupTestServer() (*chi.Mux, *repository.ProductRepository) {
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r, repo
}

func TestProductHandler_Create(t *testing.T) {
	r, _ := setupTestServer()

	// Valid creation
	payload := `{"name":"Phone", "price":500}`
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d", w.Code)
	}

	var p domain.Product
	err := json.NewDecoder(w.Body).Decode(&p)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if p.ID == "" || p.Name != "Phone" || p.Price != 500 {
		t.Fatalf("unexpected product returned: %+v", p)
	}

	// Invalid creation (missing fields resulting in empty strings/0 values in Go)
	invalidPayload := `{"name":""}`
	req2 := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(invalidPayload))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()

	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 Bad Request, got %d", w2.Code)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	r, repo := setupTestServer()
	repo.Create(domain.Product{Name: "Item 1", Price: 10})
	repo.Create(domain.Product{Name: "Item 2", Price: 20})

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", w.Code)
	}

	var products []domain.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	r, repo := setupTestServer()
	created, _ := repo.Create(domain.Product{Name: "Item 1", Price: 10})

	req := httptest.NewRequest(http.MethodGet, "/products/"+created.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", w.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if p.ID != created.ID {
		t.Fatalf("expected product ID %s, got %s", created.ID, p.ID)
	}

	req404 := httptest.NewRequest(http.MethodGet, "/products/invalid_id", nil)
	w404 := httptest.NewRecorder()

	r.ServeHTTP(w404, req404)

	if w404.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 Not Found, got %d", w404.Code)
	}
}

func TestProductHandler_Update(t *testing.T) {
	r, repo := setupTestServer()
	created, _ := repo.Create(domain.Product{Name: "Item 1", Price: 10})

	updatePayload := `{"name":"Item 1 Updated", "price":15}`
	req := httptest.NewRequest(http.MethodPut, "/products/"+created.ID, bytes.NewBufferString(updatePayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", w.Code)
	}

	var p domain.Product
	if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if p.Name != "Item 1 Updated" || p.Price != 15 {
		t.Fatalf("expected updated product, got %+v", p)
	}

	// Update non-existent
	req404 := httptest.NewRequest(http.MethodPut, "/products/invalid_id", bytes.NewBufferString(updatePayload))
	req404.Header.Set("Content-Type", "application/json")
	w404 := httptest.NewRecorder()
	r.ServeHTTP(w404, req404)

	if w404.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 Not Found, got %d", w404.Code)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	r, repo := setupTestServer()
	created, _ := repo.Create(domain.Product{Name: "Item 1", Price: 10})

	req := httptest.NewRequest(http.MethodDelete, "/products/"+created.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204 No Content, got %d", w.Code)
	}

	// Verify deletion
	_, err := repo.GetByID(created.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected product to be deleted, err: %v", err)
	}

	// Delete non-existent
	req404 := httptest.NewRequest(http.MethodDelete, "/products/invalid_id", nil)
	w404 := httptest.NewRecorder()
	r.ServeHTTP(w404, req404)

	if w404.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 Not Found, got %d", w404.Code)
	}
}
