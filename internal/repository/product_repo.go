package repository

import (
	"crud-app/internal/domain"
	"sync"

	"github.com/google/uuid"
)

// ProductRepository handles the persistence of products
type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewProductRepository creates a new in-memory product repository
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]domain.Product),
	}
}

// GetAll returns all products
func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []domain.Product
	for _, p := range r.products {
		list = append(list, p)
	}
	return list, nil
}

// GetByID returns a product by ID
func (r *ProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

// Create adds a new product and assigns it a unique ID
func (r *ProductRepository) Create(p domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if p.Name == "" || p.Price <= 0 {
		return domain.Product{}, domain.ErrInvalidProduct
	}

	p.ID = uuid.New().String()
	r.products[p.ID] = p
	return p, nil
}

// Update modifies an existing product
func (r *ProductRepository) Update(id string, p domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	if p.Name == "" || p.Price <= 0 {
		return domain.Product{}, domain.ErrInvalidProduct
	}

	p.ID = id // Ensure ID remains the same
	r.products[id] = p
	return p, nil
}

// Delete removes a product by ID
func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.products[id]
	if !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
