package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository_CreateAndGet(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	product := &domain.Product{ID: "1", Name: "Laptop", Price: 1000.0}

	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, retrieved.Name)
	}
}

func TestInMemoryProductRepository_GetNotFound(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "999")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
