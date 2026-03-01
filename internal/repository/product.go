package repository

import (
	"errors"
	"sync"
	"time"

	"crud-app/internal/domain"
	"github.com/google/uuid"
)

// ErrNotFound is returned when a product cannot be found.
var ErrNotFound = errors.New("product not found")

// ProductRepository handles data access for products.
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
func (r *ProductRepository) Create(p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p.ID = uuid.New().String()
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	r.products[p.ID] = *p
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

// Update modifies an existing product.
func (r *ProductRepository) Update(id string, updated domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, ErrNotFound
	}

	product.Name = updated.Name
	product.Description = updated.Description
	product.Price = updated.Price
	product.UpdatedAt = time.Now()

	r.products[id] = product
	return product, nil
}

// Delete removes a product by its ID.
func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrNotFound
	}

	delete(r.products, id)
	return nil
}

// List returns all products.
func (r *ProductRepository) List() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}

	return list, nil
}
