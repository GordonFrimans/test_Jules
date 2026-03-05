package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	// Create
	product := &domain.Product{
		Name:  "Test Product",
		Price: 100.0,
	}
	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if product.ID == "" {
		t.Fatalf("expected product ID to be generated")
	}

	// GetByID
	fetched, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched.Name != product.Name {
		t.Fatalf("expected name %s, got %s", product.Name, fetched.Name)
	}

	// GetAll
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 product, got %d", len(all))
	}

	// Update
	product.Name = "Updated Product"
	err = repo.Update(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	fetched, _ = repo.GetByID(ctx, product.ID)
	if fetched.Name != "Updated Product" {
		t.Fatalf("expected updated name, got %s", fetched.Name)
	}

	// Delete
	err = repo.Delete(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = repo.GetByID(ctx, product.ID)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
