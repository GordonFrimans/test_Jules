package domain

import "errors"

// Product represents a product in the system
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ErrProductNotFound is returned when a requested product cannot be found.
var ErrProductNotFound = errors.New("product not found")
