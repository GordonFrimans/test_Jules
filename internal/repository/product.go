package repository

import (
	"errors"
	"sync"
	"time"

	"crud-app/internal/domain"
	"github.com/google/uuid"
)

// ErrNotFound is returned when a product is not found.
var ErrNotFound = errors.New("product not found")

// ProductRepository handles data persistence for products.
type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewProductRepository creates a new in-memory product repository.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *ProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.New().String()
	now := time.Now()
	product.CreatedAt = now
	product.UpdatedAt = now

	r.products[product.ID] = *product
	return nil
}

// GetByID retrieves a product by its ID.
func (r *ProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, ErrNotFound
	}
	return product, nil
}

// GetAll retrieves all products.
func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	allProducts := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		allProducts = append(allProducts, p)
	}
	return allProducts, nil
}

// Update modifies an existing product.
func (r *ProductRepository) Update(id string, updatedProduct *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.products[id]
	if !exists {
		return ErrNotFound
	}

	updatedProduct.ID = existing.ID
	updatedProduct.CreatedAt = existing.CreatedAt
	updatedProduct.UpdatedAt = time.Now()

	r.products[id] = *updatedProduct
	return nil
}

// Delete removes a product from the repository.
func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrNotFound
	}

	delete(r.products, id)
	return nil
}
