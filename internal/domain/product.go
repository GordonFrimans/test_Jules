package domain

import "errors"

// Product represents a product domain model.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ErrProductNotFound is returned when a product cannot be found.
var ErrProductNotFound = errors.New("product not found")
