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
	repo := repository.NewProductRepository()
	h := NewProductHandler(repo)
	router := h.Routes()

	// Test Create
	reqBody := []byte(`{"name":"Test","price":10.5}`)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Product
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if p.ID == "" {
		t.Error("Expected ID to be set")
	}

	// Test Get
	reqGet := httptest.NewRequest("GET", "/"+p.ID, nil)
	rrGet := httptest.NewRecorder()
	router.ServeHTTP(rrGet, reqGet)

	if status := rrGet.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Test Update
	updateBody := []byte(`{"name":"Updated Test","price":20.5}`)
	reqUpdate := httptest.NewRequest("PUT", "/"+p.ID, bytes.NewBuffer(updateBody))
	reqUpdate.Header.Set("Content-Type", "application/json")
	rrUpdate := httptest.NewRecorder()
	router.ServeHTTP(rrUpdate, reqUpdate)

	if status := rrUpdate.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Test Delete
	reqDelete := httptest.NewRequest("DELETE", "/"+p.ID, nil)
	rrDelete := httptest.NewRecorder()
	router.ServeHTTP(rrDelete, reqDelete)

	if status := rrDelete.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Test Get after Delete
	reqGetAfterDelete := httptest.NewRequest("GET", "/"+p.ID, nil)
	rrGetAfterDelete := httptest.NewRecorder()
	router.ServeHTTP(rrGetAfterDelete, reqGetAfterDelete)

	if status := rrGetAfterDelete.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}
