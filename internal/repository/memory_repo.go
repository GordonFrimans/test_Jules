package repository

import (
	"sync"

	"crud-app/internal/domain"
)

// MemoryRepository implements ProductRepository using an in-memory map
type MemoryRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryRepository creates a new instance of MemoryRepository
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		products: make(map[string]*domain.Product),
	}
}

// Create adds a new product
func (r *MemoryRepository) Create(p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[p.ID]; exists {
		return domain.ErrInvalidInput
	}

	r.products[p.ID] = p
	return nil
}

// GetByID retrieves a product by its ID
func (r *MemoryRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

// GetAll returns all products
func (r *MemoryRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]*domain.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

// Update modifies an existing product
func (r *MemoryRepository) Update(p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[p.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.products[p.ID] = p
	return nil
}

// Delete removes a product by ID
func (r *MemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
