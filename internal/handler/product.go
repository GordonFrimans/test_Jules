package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"crud-app/internal/domain"
	"crud-app/internal/repository"

	"github.com/go-chi/chi/v5"
)

// ProductHandler handles HTTP requests for products.
type ProductHandler struct {
	repo repository.ProductRepository
}

// NewProductHandler creates a new ProductHandler.
func NewProductHandler(repo repository.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

// Routes creates a chi.Router and sets up the product routes.
func (h *ProductHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.GetAllProducts)
	r.Post("/", h.CreateProduct)
	r.Get("/{id}", h.GetProduct)
	r.Put("/{id}", h.UpdateProduct)
	r.Delete("/{id}", h.DeleteProduct)

	return r
}

// GetAllProducts handles GET requests to retrieve all products.
func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.GetAll()
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Error retrieving products")
		return
	}

	h.respondWithJSON(w, http.StatusOK, products)
}

// CreateProduct handles POST requests to create a new product.
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product domain.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.repo.Create(&product); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Error creating product")
		return
	}

	h.respondWithJSON(w, http.StatusCreated, product)
}

// GetProduct handles GET requests to retrieve a single product by ID.
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	product, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Error retrieving product")
		return
	}

	h.respondWithJSON(w, http.StatusOK, product)
}

// UpdateProduct handles PUT requests to update an existing product.
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var product domain.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	product.ID = id
	if err := h.repo.Update(&product); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Error updating product")
		return
	}

	h.respondWithJSON(w, http.StatusOK, product)
}

// DeleteProduct handles DELETE requests to remove a product.
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Delete(id); err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Product not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Error deleting product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// respondWithError helper function to return JSON errors.
func (h *ProductHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON helper function to return JSON responses.
func (h *ProductHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error generating JSON response"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
