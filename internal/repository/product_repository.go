package repository

import (
	"crud-app/internal/domain"
	"sync"
)

type ProductRepository interface {
	GetAll() ([]domain.Product, error)
	GetByID(id string) (domain.Product, error)
	Create(product domain.Product) error
	Update(id string, product domain.Product) error
	Delete(id string) error
}

type memoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewMemoryProductRepository() ProductRepository {
	return &memoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *memoryProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var products []domain.Product
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *memoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

func (r *memoryProductRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

func (r *memoryProductRepository) Update(id string, product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	product.ID = id
	r.products[id] = product
	return nil
}

func (r *memoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
