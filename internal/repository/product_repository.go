package repository

import (
	"crud-app/internal/domain"
	"sync"

	"github.com/google/uuid"
)

type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]*domain.Product),
	}
}

func (r *ProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.New().String()
	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}

	return product, nil
}

func (r *ProductRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	allProducts := make([]*domain.Product, 0, len(r.products))
	for _, p := range r.products {
		allProducts = append(allProducts, p)
	}

	return allProducts, nil
}

func (r *ProductRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
