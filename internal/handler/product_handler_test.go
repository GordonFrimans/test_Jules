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

	// Helper to send requests
	request := func(method, path string, body interface{}) *httptest.ResponseRecorder {
		var reqBody *bytes.Buffer
		if body != nil {
			b, _ := json.Marshal(body)
			reqBody = bytes.NewBuffer(b)
		} else {
			reqBody = bytes.NewBuffer(nil)
		}

		req := httptest.NewRequest(method, path, reqBody)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// 1. List empty
	t.Run("ListEmpty", func(t *testing.T) {
		w := request(http.MethodGet, "/", nil)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 OK, got %d", w.Code)
		}
	})

	// 2. Create
	var createdProduct domain.Product
	t.Run("Create", func(t *testing.T) {
		p := domain.Product{Name: "Test", Price: 10.0}
		w := request(http.MethodPost, "/", p)
		if w.Code != http.StatusCreated {
			t.Errorf("expected 201 Created, got %d", w.Code)
		}
		json.Unmarshal(w.Body.Bytes(), &createdProduct)
		if createdProduct.ID == "" {
			t.Error("expected ID to be set")
		}
	})

	// 3. Get
	t.Run("Get", func(t *testing.T) {
		w := request(http.MethodGet, "/"+createdProduct.ID, nil)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 OK, got %d", w.Code)
		}
	})

	// 4. Update
	t.Run("Update", func(t *testing.T) {
		createdProduct.Name = "Updated"
		w := request(http.MethodPut, "/"+createdProduct.ID, createdProduct)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 OK, got %d", w.Code)
		}
	})

	// 5. Delete
	t.Run("Delete", func(t *testing.T) {
		w := request(http.MethodDelete, "/"+createdProduct.ID, nil)
		if w.Code != http.StatusNoContent {
			t.Errorf("expected 204 No Content, got %d", w.Code)
		}

		// Verify deletion
		w2 := request(http.MethodGet, "/"+createdProduct.ID, nil)
		if w2.Code != http.StatusNotFound {
			t.Errorf("expected 404 Not Found after deletion, got %d", w2.Code)
		}
	})
}
