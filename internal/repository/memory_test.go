package repository_test

import (
	"context"
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestMemoryProductRepository_Create(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	err := repo.Create(ctx, p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.ID == "" {
		t.Fatalf("expected product ID to be set")
	}

	fetched, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if fetched.Name != p.Name || fetched.Price != p.Price {
		t.Fatalf("expected fetched product to match created product")
	}
}

func TestMemoryProductRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "non-existent")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_GetAll(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	p1 := &domain.Product{Name: "Product 1", Price: 10.0}
	repo.Create(ctx, p1)
	p2 := &domain.Product{Name: "Product 2", Price: 20.0}
	repo.Create(ctx, p2)

	products, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}

func TestMemoryProductRepository_Update(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(ctx, p)

	p.Name = "Updated Product"
	p.Price = 20.0
	err := repo.Update(ctx, p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetched, _ := repo.GetByID(ctx, p.ID)
	if fetched.Name != "Updated Product" || fetched.Price != 20.0 {
		t.Fatalf("expected product to be updated")
	}
}

func TestMemoryProductRepository_Update_NotFound(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	p := &domain.Product{ID: "non-existent", Name: "Test", Price: 10.0}
	err := repo.Update(ctx, p)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_Delete(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(ctx, p)

	err := repo.Delete(ctx, p.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(ctx, p.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_Delete_NotFound(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	ctx := context.Background()

	err := repo.Delete(ctx, "non-existent")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
