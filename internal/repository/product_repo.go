package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// ProductRepository defines the interface for interacting with product data
type ProductRepository interface {
	Create(product domain.Product) error
	GetByID(id string) (domain.Product, error)
	Update(product domain.Product) error
	Delete(id string) error
	List() ([]domain.Product, error)
}

// inMemoryProductRepository is an in-memory implementation of ProductRepository
type inMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewInMemoryProductRepository creates a new in-memory product repository
func NewInMemoryProductRepository() ProductRepository {
	return &inMemoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *inMemoryProductRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return nil
}

func (r *inMemoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *inMemoryProductRepository) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

func (r *inMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}

func (r *inMemoryProductRepository) List() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}
	return list, nil
}
