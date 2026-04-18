package repository_test

import (
	"context"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductRepository(t *testing.T) {
	repo := repository.NewProductRepository()
	ctx := context.Background()

	p := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 100.0,
	}

	// Create
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("failed to create product: %v", err)
	}

	// Read
	got, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("failed to get product: %v", err)
	}
	if got.Name != p.Name || got.Price != p.Price {
		t.Errorf("got %v, want %v", got, p)
	}

	// Update
	p.Name = "Updated Product"
	if err := repo.Update(ctx, p); err != nil {
		t.Fatalf("failed to update product: %v", err)
	}
	got, _ = repo.GetByID(ctx, "1")
	if got.Name != p.Name {
		t.Errorf("got name %s, want %s", got.Name, p.Name)
	}

	// List
	products, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("failed to list products: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("got %d products, want 1", len(products))
	}

	// Delete
	if err := repo.Delete(ctx, "1"); err != nil {
		t.Fatalf("failed to delete product: %v", err)
	}
	_, err = repo.GetByID(ctx, "1")
	if err != domain.ErrProductNotFound {
		t.Errorf("got err %v, want %v", err, domain.ErrProductNotFound)
	}
}
