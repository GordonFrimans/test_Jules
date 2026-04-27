package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	// Test Create
	p1 := &domain.Product{ID: "1", Name: "Laptop", Price: 1000.0}
	err := repo.Create(ctx, p1)
	if err != nil {
		t.Fatalf("expected no error on Create, got %v", err)
	}

	// Test GetByID
	got, err := repo.GetByID(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error on GetByID, got %v", err)
	}
	if got.Name != p1.Name || got.Price != p1.Price {
		t.Errorf("expected product %v, got %v", p1, got)
	}

	// Test GetByID NotFound
	_, err = repo.GetByID(ctx, "nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	p2 := &domain.Product{ID: "2", Name: "Mouse", Price: 50.0}
	repo.Create(ctx, p2)
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error on GetAll, got %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 products, got %d", len(all))
	}

	// Test Update
	p1.Price = 1200.0
	err = repo.Update(ctx, p1)
	if err != nil {
		t.Fatalf("expected no error on Update, got %v", err)
	}
	got, _ = repo.GetByID(ctx, "1")
	if got.Price != 1200.0 {
		t.Errorf("expected updated price 1200.0, got %f", got.Price)
	}

	// Test Delete
	err = repo.Delete(ctx, "1")
	if err != nil {
		t.Fatalf("expected no error on Delete, got %v", err)
	}
	_, err = repo.GetByID(ctx, "1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after delete, got %v", err)
	}
}
