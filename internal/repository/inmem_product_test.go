package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	p := &domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.0,
	}

	// Test Create
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Test GetByID
	got, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.Name != p.Name {
		t.Errorf("Expected name %s, got %s", p.Name, got.Name)
	}

	// Test GetAll
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if len(all) != 1 {
		t.Errorf("Expected 1 product, got %d", len(all))
	}

	// Test Update
	p.Price = 20.0
	if err := repo.Update(ctx, p); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	got, _ = repo.GetByID(ctx, "1")
	if got.Price != 20.0 {
		t.Errorf("Expected price 20.0, got %f", got.Price)
	}

	// Test Delete
	if err := repo.Delete(ctx, "1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err = repo.GetByID(ctx, "1")
	if err != ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
