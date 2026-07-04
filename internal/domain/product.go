package domain

import "errors"

// ErrProductNotFound is returned when a product is not found
var ErrProductNotFound = errors.New("product not found")

// Product represents the product domain model
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
