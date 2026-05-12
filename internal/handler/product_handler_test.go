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

func setupRouter() http.Handler {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)
	return h.Routes()
}

func TestGetAllProducts_Empty(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := "null\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestCreateProduct(t *testing.T) {
	r := setupRouter()

	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)

	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var createdProduct domain.Product
	err := json.Unmarshal(rr.Body.Bytes(), &createdProduct)
	if err != nil {
		t.Fatalf("could not unmarshal response: %v", err)
	}

	if createdProduct.ID == "" {
		t.Errorf("expected product ID to be set, got empty string")
	}
	if createdProduct.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, createdProduct.Name)
	}
}

func TestGetProduct(t *testing.T) {
	r := setupRouter()

	// Create
	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)
	reqCreate, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rrCreate := httptest.NewRecorder()
	r.ServeHTTP(rrCreate, reqCreate)

	var createdProduct domain.Product
	json.Unmarshal(rrCreate.Body.Bytes(), &createdProduct)

	// Get
	reqGet, _ := http.NewRequest("GET", "/"+createdProduct.ID, nil)
	rrGet := httptest.NewRecorder()
	r.ServeHTTP(rrGet, reqGet)

	if status := rrGet.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedProduct domain.Product
	json.Unmarshal(rrGet.Body.Bytes(), &fetchedProduct)

	if fetchedProduct.ID != createdProduct.ID {
		t.Errorf("expected ID %v, got %v", createdProduct.ID, fetchedProduct.ID)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/non-existent-id", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestUpdateProduct(t *testing.T) {
	r := setupRouter()

	// Create
	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)
	reqCreate, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rrCreate := httptest.NewRecorder()
	r.ServeHTTP(rrCreate, reqCreate)

	var createdProduct domain.Product
	json.Unmarshal(rrCreate.Body.Bytes(), &createdProduct)

	// Update
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.99}
	updateBody, _ := json.Marshal(updatedProduct)
	reqUpdate, _ := http.NewRequest("PUT", "/"+createdProduct.ID, bytes.NewBuffer(updateBody))
	rrUpdate := httptest.NewRecorder()
	r.ServeHTTP(rrUpdate, reqUpdate)

	if status := rrUpdate.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var fetchedUpdatedProduct domain.Product
	json.Unmarshal(rrUpdate.Body.Bytes(), &fetchedUpdatedProduct)

	if fetchedUpdatedProduct.Name != updatedProduct.Name {
		t.Errorf("expected Name %v, got %v", updatedProduct.Name, fetchedUpdatedProduct.Name)
	}
	if fetchedUpdatedProduct.Price != updatedProduct.Price {
		t.Errorf("expected Price %v, got %v", updatedProduct.Price, fetchedUpdatedProduct.Price)
	}
}

func TestDeleteProduct(t *testing.T) {
	r := setupRouter()

	// Create
	product := domain.Product{Name: "Test Product", Price: 10.99}
	body, _ := json.Marshal(product)
	reqCreate, _ := http.NewRequest("POST", "/", bytes.NewBuffer(body))
	rrCreate := httptest.NewRecorder()
	r.ServeHTTP(rrCreate, reqCreate)

	var createdProduct domain.Product
	json.Unmarshal(rrCreate.Body.Bytes(), &createdProduct)

	// Delete
	reqDelete, _ := http.NewRequest("DELETE", "/"+createdProduct.ID, nil)
	rrDelete := httptest.NewRecorder()
	r.ServeHTTP(rrDelete, reqDelete)

	if status := rrDelete.Code; status != http.StatusNoContent {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Verify Deleted
	reqGet, _ := http.NewRequest("GET", "/"+createdProduct.ID, nil)
	rrGet := httptest.NewRecorder()
	r.ServeHTTP(rrGet, reqGet)

	if status := rrGet.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code after delete: got %v want %v", status, http.StatusNotFound)
	}
}
