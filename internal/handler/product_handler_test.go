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

func setupRouter(repo repository.ProductRepository) chi.Router {
	r := chi.NewRouter()
	handler := NewProductHandler(repo)
	handler.RegisterRoutes(r)
	return r
}

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	r := setupRouter(repo)

	productJSON := `{"name":"Test Product", "price":99.99}`
	req, _ := http.NewRequest("POST", "/", bytes.NewBufferString(productJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Product
	err := json.NewDecoder(rr.Body).Decode(&p)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if p.ID == "" || p.Name != "Test Product" || p.Price != 99.99 {
		t.Errorf("Returned product is incorrect: got %v", p)
	}
}

func TestProductHandler_GetAll(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	repo.Create(&domain.Product{Name: "Product 1", Price: 10.0})
	r := setupRouter(repo)

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var products []domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&products); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(products) != 1 || products[0].Name != "Product 1" {
		t.Errorf("Returned products list is incorrect: got %v", products)
	}
}

func TestProductHandler_GetByID(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	p := &domain.Product{Name: "Product 1", Price: 10.0}
	repo.Create(p)
	r := setupRouter(repo)

	req, _ := http.NewRequest("GET", "/"+p.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	reqNotFound, _ := http.NewRequest("GET", "/notfound", nil)
	rrNotFound := httptest.NewRecorder()
	r.ServeHTTP(rrNotFound, reqNotFound)

	if status := rrNotFound.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	p := &domain.Product{Name: "Product 1", Price: 10.0}
	repo.Create(p)
	r := setupRouter(repo)

	updateJSON := `{"name":"Updated Product", "price":20.0}`
	req, _ := http.NewRequest("PUT", "/"+p.ID, bytes.NewBufferString(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	fetched, _ := repo.GetByID(p.ID)
	if fetched.Name != "Updated Product" || fetched.Price != 20.0 {
		t.Errorf("Product was not updated in repository: got %v", fetched)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	p := &domain.Product{Name: "Product 1", Price: 10.0}
	repo.Create(p)
	r := setupRouter(repo)

	req, _ := http.NewRequest("DELETE", "/"+p.ID, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := repo.GetByID(p.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("Product was not deleted from repository, error: %v", err)
	}
}
