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

func TestProductHandler_CRUD(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := NewProductHandler(repo)
	router := handler.Routes()

	// 1. Create
	createReqBody, _ := json.Marshal(domain.Product{Name: "Test", Price: 10.0})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(createReqBody))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var createdProduct domain.Product
	json.NewDecoder(rr.Body).Decode(&createdProduct)
	if createdProduct.ID == "" {
		t.Fatalf("expected non-empty ID")
	}

	// 2. Get
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// 3. Update
	updateReqBody, _ := json.Marshal(domain.Product{Name: "Updated", Price: 20.0})
	req = httptest.NewRequest(http.MethodPut, "/"+createdProduct.ID, bytes.NewBuffer(updateReqBody))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// 4. List
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// 5. Delete
	req = httptest.NewRequest(http.MethodDelete, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rr.Code)
	}

	// 6. Get deleted
	req = httptest.NewRequest(http.MethodGet, "/"+createdProduct.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}
