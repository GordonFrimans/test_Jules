package domain

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
)

type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
