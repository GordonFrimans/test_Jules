package repository

import (
	"context"
	"errors"
	"sync"

	"crud-app/internal/domain"
	"github.com/google/uuid"
)

// ErrNotFound is returned when a product is not found
var ErrNotFound = errors.New("product not found")

// MemoryProductRepository is an in-memory implementation of domain.ProductRepository
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryProductRepository creates a new instance of MemoryProductRepository
func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

// Create adds a new product to the repository
func (r *MemoryProductRepository) Create(ctx context.Context, product *domain.Product) error {
	product.ID = uuid.New().String()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

// GetByID retrieves a product by its ID
func (r *MemoryProductRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, ErrNotFound
	}

	return product, nil
}

// GetAll retrieves all products
func (r *MemoryProductRepository) GetAll(ctx context.Context) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var products []*domain.Product
	for _, product := range r.products {
		products = append(products, product)
	}

	return products, nil
}

// Update modifies an existing product
func (r *MemoryProductRepository) Update(ctx context.Context, product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return ErrNotFound
	}

	r.products[product.ID] = product
	return nil
}

// Delete removes a product by its ID
func (r *MemoryProductRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrNotFound
	}

	delete(r.products, id)
	return nil
}
