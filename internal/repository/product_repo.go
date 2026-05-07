package repository

import (
	"crud-app/internal/domain"
	"sync"
)

type ProductRepository interface {
	Create(product domain.Product) error
	GetByID(id string) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(product domain.Product) error
	Delete(id string) error
}

type memoryProductRepo struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewMemoryProductRepository() ProductRepository {
	return &memoryProductRepo{
		products: make(map[string]domain.Product),
	}
}

func (r *memoryProductRepo) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return nil
}

func (r *memoryProductRepo) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, ok := r.products[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *memoryProductRepo) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	products := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *memoryProductRepo) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[product.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

func (r *memoryProductRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
