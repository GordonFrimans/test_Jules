package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// Test Create
	product1 := &domain.Product{ID: "1", Name: "Laptop", Price: 1000.0}
	err := repo.Create(ctx, product1)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	// Test GetByID
	fetchedProduct, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("Failed to get product by ID: %v", err)
	}
	if fetchedProduct.Name != "Laptop" {
		t.Errorf("Expected product name 'Laptop', got '%s'", fetchedProduct.Name)
	}

	// Test GetByID - Not Found
	_, err = repo.GetByID(ctx, "999")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected domain.ErrProductNotFound, got: %v", err)
	}

	// Test GetAll
	product2 := &domain.Product{ID: "2", Name: "Mouse", Price: 50.0}
	repo.Create(ctx, product2)

	allProducts, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}
	if len(allProducts) != 2 {
		t.Errorf("Expected 2 products, got %d", len(allProducts))
	}

	// Test Update
	product1.Price = 900.0
	err = repo.Update(ctx, product1)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}
	updatedProduct, _ := repo.GetByID(ctx, "1")
	if updatedProduct.Price != 900.0 {
		t.Errorf("Expected product price 900.0, got %f", updatedProduct.Price)
	}

	// Test Delete
	err = repo.Delete(ctx, "1")
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	// Verify Delete
	_, err = repo.GetByID(ctx, "1")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected domain.ErrProductNotFound after deletion, got: %v", err)
	}
}
