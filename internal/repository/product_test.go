package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository_CRUD(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	// 1. Create a product
	p := &domain.Product{
		Name:  "Test Product",
		Price: 9.99,
	}

	err := repo.Create(ctx, p)
	if err != nil {
		t.Fatalf("expected no error on Create, got %v", err)
	}
	if p.ID == "" {
		t.Fatalf("expected product ID to be set, got empty")
	}

	// 2. Get the product
	fetched, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("expected no error on GetByID, got %v", err)
	}
	if fetched.Name != p.Name || fetched.Price != p.Price {
		t.Fatalf("fetched product mismatch, expected %v, got %v", p, fetched)
	}

	// 3. Update the product
	p.Name = "Updated Product"
	p.Price = 19.99
	err = repo.Update(ctx, p)
	if err != nil {
		t.Fatalf("expected no error on Update, got %v", err)
	}

	fetched, err = repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("expected no error on GetByID, got %v", err)
	}
	if fetched.Name != "Updated Product" {
		t.Fatalf("expected updated name, got %s", fetched.Name)
	}

	// 4. List products
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("expected no error on List, got %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 product in list, got %d", len(list))
	}

	// 5. Delete the product
	err = repo.Delete(ctx, p.ID)
	if err != nil {
		t.Fatalf("expected no error on Delete, got %v", err)
	}

	// 6. Verify deletion
	_, err = repo.GetByID(ctx, p.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
