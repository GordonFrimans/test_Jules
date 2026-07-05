package repository

import (
	"crud-app/internal/domain"
	"sync"
)

type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id string) (*domain.Product, error)
	GetAll() ([]*domain.Product, error)
	Update(product *domain.Product) error
	Delete(id string) error
}

type inMemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

func NewInMemoryProductRepository() ProductRepository {
	return &inMemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

func (r *inMemoryProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Store a copy to avoid external modifications
	copyProduct := *product
	r.products[product.ID] = &copyProduct

	return nil
}

func (r *inMemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}

	copyProduct := *product
	return &copyProduct, nil
}

func (r *inMemoryProductRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allProducts []*domain.Product
	for _, p := range r.products {
		copyProduct := *p
		allProducts = append(allProducts, &copyProduct)
	}

	return allProducts, nil
}

func (r *inMemoryProductRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}

	copyProduct := *product
	r.products[product.ID] = &copyProduct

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
