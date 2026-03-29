package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id string) (*domain.Product, error)
	Update(product *domain.Product) error
	Delete(id string) error
	List() ([]domain.Product, error)
}

type inMemoryProductRepository struct {
	items map[string]domain.Product
	mu    sync.RWMutex
}

// NewInMemoryProductRepository creates a new instance of in-memory ProductRepository
func NewInMemoryProductRepository() ProductRepository {
	return &inMemoryProductRepository{
		items: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository
func (r *inMemoryProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[product.ID] = *product
	return nil
}

// GetByID retrieves a product by its ID
func (r *inMemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.items[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}
	return &product, nil
}

// Update modifies an existing product in the repository
func (r *inMemoryProductRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[product.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.items[product.ID] = *product
	return nil
}

// Delete removes a product from the repository by its ID
func (r *inMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.items, id)
	return nil
}

// List returns all products in the repository
func (r *inMemoryProductRepository) List() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.items))
	for _, product := range r.items {
		products = append(products, product)
	}
	return products, nil
}
