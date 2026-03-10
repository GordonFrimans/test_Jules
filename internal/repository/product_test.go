package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository(t *testing.T) {
	repo := NewProductRepository()

	product := domain.Product{
		ID:    "123",
		Name:  "Test Product",
		Price: 9.99,
	}

	// Test Create
	if err := repo.Create(product); err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID("123")
	if err != nil {
		t.Fatalf("Failed to get product: %v", err)
	}
	if p.Name != "Test Product" {
		t.Errorf("Expected product name 'Test Product', got '%s'", p.Name)
	}

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// Test Update
	product.Name = "Updated Product"
	if err := repo.Update(product); err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}
	p, _ = repo.GetByID("123")
	if p.Name != "Updated Product" {
		t.Errorf("Expected product name 'Updated Product', got '%s'", p.Name)
	}

	// Test Delete
	if err := repo.Delete("123"); err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}
	_, err = repo.GetByID("123")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
