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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	body := []byte(`{"name":"Test","price":10.5}`)
	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Product
	err = json.NewDecoder(rr.Body).Decode(&p)
	if err != nil {
		t.Fatal(err)
	}

	if p.ID == "" {
		t.Errorf("expected product to have an ID")
	}
	if p.Name != "Test" || p.Price != 10.5 {
		t.Errorf("expected product to be Test with price 10.5, got %v", p)
	}
}

func TestProductHandler_Get(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "Test", Price: 10.5}
	repo.Create(p)

	req, err := http.NewRequest("GET", "/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetched domain.Product
	err = json.NewDecoder(rr.Body).Decode(&fetched)
	if err != nil {
		t.Fatal(err)
	}

	if fetched != p {
		t.Errorf("expected product %v, got %v", p, fetched)
	}
}

func TestProductHandler_GetNotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	req, err := http.NewRequest("GET", "/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "Test", Price: 10.5}
	repo.Create(p)

	body := []byte(`{"name":"Updated","price":20.5}`)
	req, err := http.NewRequest("PUT", "/1", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetched domain.Product
	err = json.NewDecoder(rr.Body).Decode(&fetched)
	if err != nil {
		t.Fatal(err)
	}

	if fetched.Name != "Updated" || fetched.Price != 20.5 {
		t.Errorf("expected updated product, got %v", fetched)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	p := domain.Product{ID: "1", Name: "Test", Price: 10.5}
	repo.Create(p)

	req, err := http.NewRequest("DELETE", "/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted")
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewMemoryRepository()
	h := handler.NewProductHandler(repo)

	p1 := domain.Product{ID: "1", Name: "P1", Price: 10.5}
	p2 := domain.Product{ID: "2", Name: "P2", Price: 20.5}
	repo.Create(p1)
	repo.Create(p2)

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var list []domain.Product
	err = json.NewDecoder(rr.Body).Decode(&list)
	if err != nil {
		t.Fatal(err)
	}

	if len(list) != 2 {
		t.Errorf("expected 2 items, got %v", len(list))
	}
}
