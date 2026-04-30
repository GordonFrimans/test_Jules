package repository

import (
	"crud-app/internal/domain"
	"sync"
)

type ProductRepository interface {
	GetAll() ([]domain.Product, error)
	GetByID(id string) (domain.Product, error)
	Create(product domain.Product) error
	Update(product domain.Product) error
	Delete(id string) error
}

type productRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewProductRepository() ProductRepository {
	return &productRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *productRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *productRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, ok := r.products[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *productRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

func (r *productRepository) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[product.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

func (r *productRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
