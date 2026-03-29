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
	repo := repository.NewInMemoryProductRepository()
	h := NewProductHandler(repo)

	// We are testing h.Routes(), so we use it directly as the http.Handler
	router := h.Routes()

	// Helper function for making requests to the subrouter
	makeRequest := func(method, path string, body []byte) *httptest.ResponseRecorder {
		req, _ := http.NewRequest(method, path, bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	// 1. Create Product
	newProd := domain.Product{Name: "Mouse", Price: 25.5}
	body, _ := json.Marshal(newProd)
	rr := makeRequest("POST", "/", body)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProd domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProd)

	if createdProd.ID == "" {
		t.Errorf("expected generated ID")
	}
	if createdProd.Name != "Mouse" {
		t.Errorf("expected Mouse, got %s", createdProd.Name)
	}

	// 2. Get Product
	rr = makeRequest("GET", "/"+createdProd.ID, nil)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProd domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedProd)

	if fetchedProd.ID != createdProd.ID {
		t.Errorf("expected %s, got %s", createdProd.ID, fetchedProd.ID)
	}

	// 3. Update Product
	updatedProd := domain.Product{Name: "Gaming Mouse", Price: 50.0}
	body, _ = json.Marshal(updatedProd)
	rr = makeRequest("PUT", "/"+createdProd.ID, body)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedUpdatedProd domain.Product
	json.NewDecoder(rr.Body).Decode(&fetchedUpdatedProd)

	if fetchedUpdatedProd.Name != "Gaming Mouse" {
		t.Errorf("expected Gaming Mouse, got %s", fetchedUpdatedProd.Name)
	}
	if fetchedUpdatedProd.Price != 50.0 {
		t.Errorf("expected 50.0, got %f", fetchedUpdatedProd.Price)
	}

	// 4. List Products
	rr = makeRequest("GET", "/", nil)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var list []domain.Product
	json.NewDecoder(rr.Body).Decode(&list)

	if len(list) != 1 {
		t.Errorf("expected 1 product in list, got %d", len(list))
	}

	// 5. Delete Product
	rr = makeRequest("DELETE", "/"+createdProd.ID, nil)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Verify Deletion
	rr = makeRequest("GET", "/"+createdProd.ID, nil)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
