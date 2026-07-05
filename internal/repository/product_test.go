package repository

import (
	"crud-app/internal/domain"
	"errors"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// 1. GetAll initially empty
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("unexpected error getting all: %v", err)
	}
	if len(products) != 0 {
		t.Fatalf("expected 0 products, got %d", len(products))
	}

	// 2. Create
	newProduct := &domain.Product{
		ID:    "p1",
		Name:  "Test Product",
		Price: 99.99,
	}
	err = repo.Create(newProduct)
	if err != nil {
		t.Fatalf("unexpected error creating product: %v", err)
	}

	// 3. GetByID
	product, err := repo.GetByID("p1")
	if err != nil {
		t.Fatalf("unexpected error getting by ID: %v", err)
	}
	if product.ID != "p1" || product.Name != "Test Product" || product.Price != 99.99 {
		t.Fatalf("product data mismatch: %+v", product)
	}

	// 4. Update
	product.Name = "Updated Product"
	product.Price = 149.99
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("unexpected error updating product: %v", err)
	}

	updatedProduct, err := repo.GetByID("p1")
	if err != nil {
		t.Fatalf("unexpected error getting by ID after update: %v", err)
	}
	if updatedProduct.Name != "Updated Product" || updatedProduct.Price != 149.99 {
		t.Fatalf("update failed: %+v", updatedProduct)
	}

	// 5. Delete
	err = repo.Delete("p1")
	if err != nil {
		t.Fatalf("unexpected error deleting product: %v", err)
	}

	// 6. GetByID after Delete
	_, err = repo.GetByID("p1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("expected ErrProductNotFound, got: %v", err)
	}
}
