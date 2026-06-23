package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// Test Create and GetByID
	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 9.99,
	}

	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	got, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != product {
		t.Errorf("expected %v, got %v", product, got)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID(ctx, "nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	got, err = repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Name != "Updated Product" {
		t.Errorf("expected 'Updated Product', got %s", got.Name)
	}

	// Test Delete
	err = repo.Delete(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(ctx, "1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
