package repository

import (
	"context"
	"sync"

	"crud-app/internal/domain"

	"github.com/google/uuid"
)

// ProductRepository handles the persistence of products.
type ProductRepository interface {
	Create(ctx context.Context, p *domain.Product) error
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*domain.Product, error)
}

type memoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

// NewMemoryProductRepository creates a new in-memory product repository.
func NewMemoryProductRepository() ProductRepository {
	return &memoryProductRepository{
		products: make(map[string]*domain.Product),
	}
}

func (r *memoryProductRepository) Create(ctx context.Context, p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p.ID = uuid.NewString()
	r.products[p.ID] = p

	return nil
}

func (r *memoryProductRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}

	return p, nil
}

func (r *memoryProductRepository) Update(ctx context.Context, p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[p.ID]; !exists {
		return domain.ErrProductNotFound
	}

	r.products[p.ID] = p
	return nil
}

func (r *memoryProductRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}

func (r *memoryProductRepository) List(ctx context.Context) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*domain.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}

	return list, nil
}
