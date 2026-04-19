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

func TestProductHandler(t *testing.T) {
	repo := repository.NewInMemoryProductRepository()
	h := handler.NewProductHandler(repo)
	router := h.Router()

	// Helper to make requests to the sub-router
	makeRequest := func(method, path string, body interface{}) *httptest.ResponseRecorder {
		var reqBody []byte
		if body != nil {
			reqBody, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	t.Run("List empty", func(t *testing.T) {
		rr := makeRequest("GET", "/", nil)
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
		}
		if rr.Body.String() != "[]\n" {
			t.Errorf("Expected empty list '[]\\n', got %v", rr.Body.String())
		}
	})

	t.Run("Create", func(t *testing.T) {
		p := domain.Product{Name: "Test Product", Price: 10.5}
		rr := makeRequest("POST", "/", p)
		if rr.Code != http.StatusCreated {
			t.Errorf("Expected status %v, got %v", http.StatusCreated, rr.Code)
		}

		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)
		if created.ID == "" {
			t.Errorf("Expected non-empty ID")
		}
		if created.Name != p.Name {
			t.Errorf("Expected name %v, got %v", p.Name, created.Name)
		}
	})

	t.Run("Get and List with items", func(t *testing.T) {
		// First create
		p := domain.Product{Name: "Item 1", Price: 100}
		rr := makeRequest("POST", "/", p)
		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)

		// Get it
		rrGet := makeRequest("GET", "/"+created.ID, nil)
		if rrGet.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rrGet.Code)
		}

		var got domain.Product
		json.Unmarshal(rrGet.Body.Bytes(), &got)
		if got.ID != created.ID {
			t.Errorf("Expected ID %v, got %v", created.ID, got.ID)
		}

		// List items
		rrList := makeRequest("GET", "/", nil)
		var list []domain.Product
		json.Unmarshal(rrList.Body.Bytes(), &list)
		if len(list) != 2 { // We created one in previous test, one here
			t.Errorf("Expected 2 items, got %v", len(list))
		}
	})

	t.Run("Update", func(t *testing.T) {
		// First create
		p := domain.Product{Name: "To Update", Price: 50}
		rr := makeRequest("POST", "/", p)
		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)

		// Update it
		updateData := domain.Product{Name: "Updated Name", Price: 75}
		rrUpdate := makeRequest("PUT", "/"+created.ID, updateData)
		if rrUpdate.Code != http.StatusOK {
			t.Errorf("Expected status %v, got %v", http.StatusOK, rrUpdate.Code)
		}

		var updated domain.Product
		json.Unmarshal(rrUpdate.Body.Bytes(), &updated)
		if updated.Name != "Updated Name" {
			t.Errorf("Expected name 'Updated Name', got %v", updated.Name)
		}

		// Get it back to ensure persistence
		rrGet := makeRequest("GET", "/"+created.ID, nil)
		var got domain.Product
		json.Unmarshal(rrGet.Body.Bytes(), &got)
		if got.Name != "Updated Name" {
			t.Errorf("Expected persisted name 'Updated Name', got %v", got.Name)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		// First create
		p := domain.Product{Name: "To Delete", Price: 10}
		rr := makeRequest("POST", "/", p)
		var created domain.Product
		json.Unmarshal(rr.Body.Bytes(), &created)

		// Delete it
		rrDelete := makeRequest("DELETE", "/"+created.ID, nil)
		if rrDelete.Code != http.StatusNoContent {
			t.Errorf("Expected status %v, got %v", http.StatusNoContent, rrDelete.Code)
		}

		// Try to get it
		rrGet := makeRequest("GET", "/"+created.ID, nil)
		if rrGet.Code != http.StatusNotFound {
			t.Errorf("Expected status %v, got %v", http.StatusNotFound, rrGet.Code)
		}
	})
}
