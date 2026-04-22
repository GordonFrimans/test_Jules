package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()
	ctx := context.Background()

	// Test Create
	p1 := &domain.Product{ID: "1", Name: "Laptop", Price: 999.99}
	if err := repo.Create(ctx, p1); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != "Laptop" {
		t.Errorf("expected Laptop, got %s", p.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID(ctx, "999")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	p2 := &domain.Product{ID: "2", Name: "Mouse", Price: 19.99}
	repo.Create(ctx, p2)
	products, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	// Test Update
	p1.Price = 899.99
	if err := repo.Update(ctx, p1); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.GetByID(ctx, "1")
	if updated.Price != 899.99 {
		t.Errorf("expected 899.99, got %f", updated.Price)
	}

	// Test Delete
	if err := repo.Delete(ctx, "1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = repo.GetByID(ctx, "1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after delete, got %v", err)
	}
}
