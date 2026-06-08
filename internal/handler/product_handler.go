package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ProductHandler struct {
	repo repository.ProductRepository
}

func NewProductHandler(repo repository.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.Get)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)

	return r
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if req.Name == "" || req.Price <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "invalid product data")
		return
	}

	product := &domain.Product{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Price: req.Price,
	}

	if err := h.repo.Create(product); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	h.respondWithJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	product, err := h.repo.Get(id)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "failed to get product")
		return
	}

	h.respondWithJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if req.Name == "" || req.Price <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "invalid product data")
		return
	}

	product := &domain.Product{
		ID:    id,
		Name:  req.Name,
		Price: req.Price,
	}

	err := h.repo.Update(product)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "failed to update product")
		return
	}

	h.respondWithJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.repo.Delete(id)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.List()
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	h.respondWithJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *ProductHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
