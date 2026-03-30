package repository

import (
	"sync"

	"crud-app/internal/domain"

	"github.com/google/uuid"
)

// ProductRepository defines the interface for interacting with product storage
type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id string) (*domain.Product, error)
	Update(id string, product *domain.Product) error
	Delete(id string) error
	List() ([]domain.Product, error)
}

// InMemoryProductRepo is an in-memory implementation of ProductRepository
type InMemoryProductRepo struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewInMemoryProductRepo creates a new in-memory product repository
func NewInMemoryProductRepo() *InMemoryProductRepo {
	return &InMemoryProductRepo{
		products: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository
func (r *InMemoryProductRepo) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = uuid.New().String()
	r.products[product.ID] = *product

	return nil
}

// GetByID retrieves a product by its ID
func (r *InMemoryProductRepo) GetByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}

	return &product, nil
}

// Update modifies an existing product
func (r *InMemoryProductRepo) Update(id string, updatedProduct *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	updatedProduct.ID = id
	r.products[id] = *updatedProduct

	return nil
}

// Delete removes a product from the repository
func (r *InMemoryProductRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}

// List returns all products in the repository
func (r *InMemoryProductRepo) List() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	productList := make([]domain.Product, 0, len(r.products))
	for _, product := range r.products {
		productList = append(productList, product)
	}

	return productList, nil
}
