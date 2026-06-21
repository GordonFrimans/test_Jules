package repository

import "sync"
import "crud-app/internal/domain"

type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]domain.Product),
	}
}

func (r *ProductRepository) Create(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if product, ok := r.products[id]; ok {
		return product, nil
	}
	return domain.Product{}, domain.ErrProductNotFound
}

func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var allProducts []domain.Product
	for _, product := range r.products {
		allProducts = append(allProducts, product)
	}
	return allProducts, nil
}

func (r *ProductRepository) Update(product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[product.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
