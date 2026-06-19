package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// ProductRepository defines the interface for product data persistence.
type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id string) (*domain.Product, error)
	Update(product *domain.Product) error
	Delete(id string) error
	GetAll() ([]*domain.Product, error)
}

// MemoryProductRepository implements ProductRepository using an in-memory map.
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryProductRepository creates a new instance of MemoryProductRepository.
func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *MemoryProductRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// In a real app, we might check if ID already exists, but for now we assume UUIDs don't collide.
	r.products[product.ID] = product
	return nil
}

// GetByID retrieves a product by its ID.
func (r *MemoryProductRepository) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}

	return product, nil
}

// Update modifies an existing product in the repository.
func (r *MemoryProductRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.products[product.ID] = product
	return nil
}

// Delete removes a product from the repository by its ID.
func (r *MemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}

// GetAll returns a list of all products in the repository.
func (r *MemoryProductRepository) GetAll() ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allProducts []*domain.Product
	for _, product := range r.products {
		allProducts = append(allProducts, product)
	}

	return allProducts, nil
}
