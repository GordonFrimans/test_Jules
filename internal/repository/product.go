package repository

import (
	"errors"
	"sync"
	"time"

	"crud-app/internal/domain"
	"github.com/google/uuid"
)

// ErrProductNotFound is returned when a product is not found in the repository
var ErrProductNotFound = errors.New("product not found")

// ProductRepository represents the interface for product data access
type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id string) (*domain.Product, error)
	GetAll() ([]*domain.Product, error)
	Update(id string, product *domain.Product) error
	Delete(id string) error
}

// MemoryProductRepository implements ProductRepository using an in-memory map
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryProductRepository creates a new instance of MemoryProductRepository
func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

func (r *MemoryProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.New().String()
	now := time.Now()
	product.CreatedAt = now
	product.UpdatedAt = now

	r.products[product.ID] = product
	return nil
}

func (r *MemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, ErrProductNotFound
	}
	return product, nil
}

func (r *MemoryProductRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allProducts []*domain.Product
	for _, p := range r.products {
		allProducts = append(allProducts, p)
	}
	return allProducts, nil
}

func (r *MemoryProductRepository) Update(id string, product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existingProduct, exists := r.products[id]
	if !exists {
		return ErrProductNotFound
	}

	existingProduct.Name = product.Name
	existingProduct.Price = product.Price
	existingProduct.UpdatedAt = time.Now()

	return nil
}

func (r *MemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
