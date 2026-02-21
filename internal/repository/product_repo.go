package repository

import (
	"errors"
	"sync"
	"time"

	"product-api/internal/domain"

	"github.com/google/uuid"
)

var (
	ErrProductNotFound = errors.New("product not found")
)

type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetByID(id string) (*domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
	Delete(id string) error
}

type InMemoryProductRepo struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewInMemoryProductRepo() *InMemoryProductRepo {
	return &InMemoryProductRepo{
		products: make(map[string]domain.Product),
	}
}

func (r *InMemoryProductRepo) Create(product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.NewString()
	product.CreatedAt = time.Now()

	r.products[product.ID] = product
	return product, nil
}

func (r *InMemoryProductRepo) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, ErrProductNotFound
	}
	return &product, nil
}

func (r *InMemoryProductRepo) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

func (r *InMemoryProductRepo) Update(id string, updatedProduct domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.products[id]
	if !exists {
		return domain.Product{}, ErrProductNotFound
	}

	existing.Name = updatedProduct.Name
	existing.Description = updatedProduct.Description
	existing.Price = updatedProduct.Price

	r.products[id] = existing
	return existing, nil
}

func (r *InMemoryProductRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
