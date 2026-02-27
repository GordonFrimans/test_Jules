package domain

import "errors"

// Product represents a product in the system
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

// Common errors
var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidID       = errors.New("invalid product ID")
)
