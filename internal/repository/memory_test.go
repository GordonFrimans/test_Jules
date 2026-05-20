package repository

import (
	"context"
	"errors"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	// Test Create and GetByID
	product1 := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	if err := repo.Create(ctx, product1); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved != product1 {
		t.Errorf("expected %v, got %v", product1, retrieved)
	}

	// Test GetByID NotFound
	_, err = repo.GetByID(ctx, "nonexistent")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test List
	product2 := domain.Product{ID: "2", Name: "Product 2", Price: 20.0}
	repo.Create(ctx, product2)

	products, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	// Test Update
	product1Updated := domain.Product{ID: "1", Name: "Product 1 Updated", Price: 15.0}
	if err := repo.Update(ctx, product1Updated); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, "1")
	if retrieved != product1Updated {
		t.Errorf("expected %v, got %v", product1Updated, retrieved)
	}

	// Test Update NotFound
	if err := repo.Update(ctx, domain.Product{ID: "nonexistent"}); !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Delete
	if err := repo.Delete(ctx, "1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(ctx, "1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Delete NotFound
	if err := repo.Delete(ctx, "nonexistent"); !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
