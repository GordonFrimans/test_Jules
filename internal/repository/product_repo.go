package repository

import (
	"sync"

	"crud-app/internal/domain"
)

// ProductRepository defines the interface for product persistence.
type ProductRepository interface {
	Create(product domain.Product) error
	GetByID(id string) (domain.Product, error)
	Update(product domain.Product) error
	Delete(id string) error
	ListAll() ([]domain.Product, error)
}

// InMemoryProductRepository is an in-memory implementation of ProductRepository.
type InMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewInMemoryProductRepository creates a new InMemoryProductRepository.
func NewInMemoryProductRepository() *InMemoryProductRepository {
	return &InMemoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *InMemoryProductRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return nil
}

// GetByID retrieves a product by its ID.
func (r *InMemoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

// Update modifies an existing product in the repository.
func (r *InMemoryProductRepository) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

// Delete removes a product from the repository by its ID.
func (r *InMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}

// ListAll returns all products in the repository.
func (r *InMemoryProductRepository) ListAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var products []domain.Product
	for _, product := range r.products {
		products = append(products, product)
	}
	return products, nil
}
