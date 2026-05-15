package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// MemoryRepository is an in-memory implementation of the product repository.
type MemoryRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryRepository creates a new MemoryRepository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		products: make(map[string]*domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *MemoryRepository) Create(p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[p.ID] = p
	return nil
}

// GetByID retrieves a product by its ID.
func (r *MemoryRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

// Update modifies an existing product.
func (r *MemoryRepository) Update(p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[p.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.products[p.ID] = p
	return nil
}

// Delete removes a product by its ID.
func (r *MemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}

// ListAll returns all products in the repository.
func (r *MemoryRepository) ListAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*domain.Product
	for _, p := range r.products {
		list = append(list, p)
	}
	return list, nil
}
