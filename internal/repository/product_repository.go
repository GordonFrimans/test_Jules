package repository

import (
	"sync"

	"crud-app/internal/domain"
)

type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetByID(id string) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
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

func (r *productRepository) Create(product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return product, nil
}

func (r *productRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	return product, nil
}

func (r *productRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, product)
	}

	return products, nil
}

func (r *productRepository) Update(id string, product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	product.ID = id
	r.products[id] = product
	return product, nil
}

func (r *productRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
