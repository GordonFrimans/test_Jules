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
	router := h.Routes()

	// Helper for executing requests against the subrouter
	executeRequest := func(req *http.Request) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	// 1. Create a Product
	payload := []byte(`{"name":"Laptop","price":1200.50}`)
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	rr := executeRequest(req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("expected status 201, got %v", status)
	}

	var created domain.Product
	json.NewDecoder(rr.Body).Decode(&created)
	if created.ID == "" || created.Name != "Laptop" || created.Price != 1200.50 {
		t.Errorf("created product mismatch: %+v", created)
	}

	productID := created.ID

	// 2. Get the Product
	req, _ = http.NewRequest("GET", "/"+productID, nil)
	rr = executeRequest(req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("expected status 200, got %v", status)
	}

	// 3. GetAll
	req, _ = http.NewRequest("GET", "/", nil)
	rr = executeRequest(req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("expected status 200, got %v", status)
	}
	var all []domain.Product
	json.NewDecoder(rr.Body).Decode(&all)
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %v", len(all))
	}

	// 4. Update the Product
	updatePayload := []byte(`{"name":"Gaming Laptop","price":1500.00}`)
	req, _ = http.NewRequest("PUT", "/"+productID, bytes.NewBuffer(updatePayload))
	req.Header.Set("Content-Type", "application/json")
	rr = executeRequest(req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("expected status 200, got %v", status)
	}

	var updated domain.Product
	json.NewDecoder(rr.Body).Decode(&updated)
	if updated.Name != "Gaming Laptop" || updated.Price != 1500.00 {
		t.Errorf("updated product mismatch: %+v", updated)
	}

	// 5. Delete the Product
	req, _ = http.NewRequest("DELETE", "/"+productID, nil)
	rr = executeRequest(req)
	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("expected status 204, got %v", status)
	}

	// 6. Get deleted Product
	req, _ = http.NewRequest("GET", "/"+productID, nil)
	rr = executeRequest(req)
	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("expected status 404, got %v", status)
	}
}
