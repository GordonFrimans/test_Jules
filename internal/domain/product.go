package domain

import "errors"

// ErrProductNotFound is returned when a requested product cannot be found.
var ErrProductNotFound = errors.New("product not found")

// Product represents a product in the catalog.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
