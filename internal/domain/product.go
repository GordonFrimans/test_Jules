package domain

import "errors"

// Product represents the domain model for a product.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ErrProductNotFound is returned when a product cannot be found in the repository.
var ErrProductNotFound = errors.New("product not found")
