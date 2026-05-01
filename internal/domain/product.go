package domain

import "errors"

// Product represents a product in our system.
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// Domain errors
var (
	ErrProductNotFound = errors.New("product not found")
)
