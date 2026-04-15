package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// Create
	product := &domain.Product{Name: "Test Product", Price: 10.5}
	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("expected no error on Create, got %v", err)
	}
	if product.ID == "" {
		t.Fatal("expected product ID to be generated")
	}

	// GetByID
	fetched, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error on GetByID, got %v", err)
	}
	if fetched.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, fetched.Name)
	}

	// GetAll
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error on GetAll, got %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Update
	product.Name = "Updated Product"
	err = repo.Update(ctx, product)
	if err != nil {
		t.Fatalf("expected no error on Update, got %v", err)
	}

	fetched, _ = repo.GetByID(ctx, product.ID)
	if fetched.Name != "Updated Product" {
		t.Errorf("expected name Updated Product, got %s", fetched.Name)
	}

	// Delete
	err = repo.Delete(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error on Delete, got %v", err)
	}

	_, err = repo.GetByID(ctx, product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
