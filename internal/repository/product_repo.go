package repository

import (
	"crud-app/internal/domain"
	"sync"

	"github.com/google/uuid"
)

// ProductRepository defines the interface for product persistence.
type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetByID(id string) (domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
	Delete(id string) error
	List() ([]domain.Product, error)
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
func (r *InMemoryProductRepository) Create(product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.New().String()
	r.products[product.ID] = product
	return product, nil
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

// Update modifies an existing product.
func (r *InMemoryProductRepository) Update(id string, product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	product.ID = id // Ensure ID isn't overwritten
	r.products[id] = product
	return product, nil
}

// Delete removes a product from the repository.
func (r *InMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}

// List returns all products in the repository.
func (r *InMemoryProductRepository) List() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []domain.Product
	for _, product := range r.products {
		list = append(list, product)
	}
	return list, nil
}
