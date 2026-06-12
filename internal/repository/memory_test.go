package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryRepository(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()

	// 1. Create
	product := &domain.Product{Name: "Mouse", Price: 25.0}
	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if product.ID == "" {
		t.Fatalf("expected product ID to be set")
	}

	// 2. GetByID
	fetchedProduct, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetchedProduct.Name != "Mouse" {
		t.Fatalf("expected product name to be 'Mouse', got %v", fetchedProduct.Name)
	}

	// 3. GetAll
	allProducts, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(allProducts) != 1 {
		t.Fatalf("expected 1 product, got %d", len(allProducts))
	}

	// 4. Update
	updatedProduct := &domain.Product{Name: "Keyboard", Price: 45.0}
	err = repo.Update(ctx, product.ID, updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetchedProduct, _ = repo.GetByID(ctx, product.ID)
	if fetchedProduct.Name != "Keyboard" {
		t.Fatalf("expected product name to be 'Keyboard', got %v", fetchedProduct.Name)
	}

	// 5. Delete
	err = repo.Delete(ctx, product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(ctx, product.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
