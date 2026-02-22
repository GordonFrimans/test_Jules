package repository

import (
	"context"
	"testing"
	"time"

	"crud-app/internal/domain"

	"github.com/google/uuid"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// Test Create
	product := &domain.Product{
		ID:        uuid.New(),
		Name:      "Test Product",
		Price:     100.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Create(ctx, product); err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	// Test GetByID
	fetched, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("Failed to get product: %v", err)
	}
	if fetched.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, fetched.Name)
	}

	// Test GetAll
	products, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// Test Update
	product.Price = 200.0
	if err := repo.Update(ctx, product); err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}
	fetched, _ = repo.GetByID(ctx, product.ID)
	if fetched.Price != 200.0 {
		t.Errorf("Expected price 200.0, got %f", fetched.Price)
	}

	// Test Delete
	if err := repo.Delete(ctx, product.ID); err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}
	_, err = repo.GetByID(ctx, product.ID)
	if err != ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
