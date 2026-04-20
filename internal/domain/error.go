package domain

import "errors"

// ErrProductNotFound is returned when a product cannot be found in the repository.
var ErrProductNotFound = errors.New("product not found")
