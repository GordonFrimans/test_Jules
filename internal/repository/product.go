package repository

import (
	"crud-app/internal/domain"
	"sync"

	"github.com/google/uuid"
)

// ProductRepository handles the persistence of products.
type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewProductRepository creates a new ProductRepository.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *ProductRepository) Create(p domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p.ID = uuid.New().String()
	r.products[p.ID] = p
	return p, nil
}

// GetByID retrieves a product by its ID.
func (r *ProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

// GetAll retrieves all products.
func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []domain.Product
	for _, p := range r.products {
		all = append(all, p)
	}
	return all, nil
}

// Update modifies an existing product.
func (r *ProductRepository) Update(id string, p domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	p.ID = id
	r.products[id] = p
	return p, nil
}

// Delete removes a product from the repository.
func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
