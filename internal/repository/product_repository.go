package repository

import (
	"crud-app/internal/domain"
	"sync"
)

type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetByID(id string) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
	Delete(id string) error
}

type inMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewInMemoryProductRepository() ProductRepository {
	return &inMemoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *inMemoryProductRepository) Create(product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return product, nil
}

func (r *inMemoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if p, ok := r.products[id]; ok {
		return p, nil
	}
	return domain.Product{}, domain.ErrProductNotFound
}

func (r *inMemoryProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var products []domain.Product
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *inMemoryProductRepository) Update(id string, product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[id]; !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	product.ID = id
	r.products[id] = product
	return product, nil
}

func (r *inMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
