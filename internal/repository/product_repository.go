package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// ProductRepository defines the interface for product data access.
type ProductRepository interface {
	Create(product domain.Product) error
	GetByID(id string) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(product domain.Product) error
	Delete(id string) error
}

type memoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewMemoryProductRepository creates a new in-memory product repository.
func NewMemoryProductRepository() ProductRepository {
	return &memoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *memoryProductRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

func (r *memoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *memoryProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, product)
	}
	return products, nil
}

func (r *memoryProductRepository) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.products[product.ID] = product
	return nil
}

func (r *memoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
