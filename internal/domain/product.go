package domain

import (
	"context"
	"errors"
)

var (
	// ErrProductNotFound is returned when a product cannot be found.
	ErrProductNotFound = errors.New("product not found")
)

// Product represents a simple product entity.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ProductRepository defines the interface for product storage operations.
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetAll(ctx context.Context) ([]*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
}
