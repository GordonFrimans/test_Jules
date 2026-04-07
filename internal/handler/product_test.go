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

func TestProductHandler_Create(t *testing.T) {
	repo := repository.NewProductRepository()
	r := NewProductHandler(repo)

	product := domain.Product{Name: "Test Product", Price: 10.0}
	body, _ := json.Marshal(product)

	req, err := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}
}

func TestProductHandler_List(t *testing.T) {
	repo := repository.NewProductRepository()
	r := NewProductHandler(repo)

	repo.Create(&domain.Product{Name: "P1", Price: 1.0})
	repo.Create(&domain.Product{Name: "P2", Price: 2.0})

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestProductHandler_Get(t *testing.T) {
	repo := repository.NewProductRepository()
	r := NewProductHandler(repo)

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	req, err := http.NewRequest("GET", "/"+p.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestProductHandler_Update(t *testing.T) {
	repo := repository.NewProductRepository()
	r := NewProductHandler(repo)

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	body, _ := json.Marshal(updatedProduct)

	req, err := http.NewRequest("PUT", "/"+p.ID, bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestProductHandler_Delete(t *testing.T) {
	repo := repository.NewProductRepository()
	r := NewProductHandler(repo)

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	req, err := http.NewRequest("DELETE", "/"+p.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusNoContent)
	}
}
