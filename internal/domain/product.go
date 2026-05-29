package domain

import "errors"

// Product represents a product in the catalog.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ErrProductNotFound is returned when a requested product is not found.
var ErrProductNotFound = errors.New("product not found")
