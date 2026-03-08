package domain

import "errors"

// Product represents a product in our system.
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

// ErrProductNotFound is returned when a product cannot be found.
var ErrProductNotFound = errors.New("product not found")
