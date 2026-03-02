package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository_CRUD(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// 1. Test Create
	product := &domain.Product{
		ID:          "123",
		Name:        "Test Product",
		Description: "A test description",
		Price:       99.99,
	}

	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	// 2. Test GetByID
	retrievedProduct, err := repo.GetByID(ctx, "123")
	if err != nil {
		t.Fatalf("Failed to get product by ID: %v", err)
	}
	if retrievedProduct.Name != product.Name {
		t.Errorf("Expected product name %s, got %s", product.Name, retrievedProduct.Name)
	}

	// 3. Test GetAll
	allProducts, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}
	if len(allProducts) != 1 {
		t.Errorf("Expected 1 product, got %d", len(allProducts))
	}

	// 4. Test Update
	product.Name = "Updated Product"
	err = repo.Update(ctx, product)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}

	updatedProduct, _ := repo.GetByID(ctx, "123")
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("Expected updated product name 'Updated Product', got %s", updatedProduct.Name)
	}

	// 5. Test Delete
	err = repo.Delete(ctx, "123")
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	_, err = repo.GetByID(ctx, "123")
	if err != ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
