package repository

import (
	"crud-app/internal/domain"
	"sync"
)

// ProductRepository defines the interface for product storage operations.
type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetByID(id string) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
	Delete(id string) error
}

// productRepo implements ProductRepository using an in-memory map.
type productRepo struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewProductRepository creates a new instance of an in-memory ProductRepository.
func NewProductRepository() ProductRepository {
	return &productRepo{
		products: make(map[string]domain.Product),
	}
}

// Create adds a new product to the repository.
func (r *productRepo) Create(product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return product, nil
}

// GetByID retrieves a product by its ID.
func (r *productRepo) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return product, nil
}

// GetAll retrieves all products from the repository.
func (r *productRepo) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allProducts []domain.Product
	for _, p := range r.products {
		allProducts = append(allProducts, p)
	}
	return allProducts, nil
}

// Update modifies an existing product in the repository.
func (r *productRepo) Update(id string, product domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.Product{}, domain.ErrProductNotFound
	}

	product.ID = id // Ensure ID is not changed
	r.products[id] = product
	return product, nil
}

// Delete removes a product from the repository.
func (r *productRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
