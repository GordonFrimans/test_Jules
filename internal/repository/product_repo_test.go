package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestProductRepository_Create(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{Name: "Test Product", Price: 100}

	created, err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected product to have an ID")
	}
	if created.Name != p.Name || created.Price != p.Price {
		t.Fatal("expected product fields to match input")
	}

	// Invalid creation
	_, err = repo.Create(domain.Product{})
	if err != domain.ErrInvalidProduct {
		t.Fatalf("expected ErrInvalidProduct, got %v", err)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{Name: "Test Product", Price: 100}
	created, _ := repo.Create(p)

	found, err := repo.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if found.ID != created.ID {
		t.Fatal("expected found product to match created product ID")
	}

	_, err = repo.GetByID("invalid_id")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_GetAll(t *testing.T) {
	repo := NewProductRepository()
	p1 := domain.Product{Name: "Product 1", Price: 10}
	p2 := domain.Product{Name: "Product 2", Price: 20}

	repo.Create(p1)
	repo.Create(p2)

	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{Name: "Product", Price: 10}
	created, _ := repo.Create(p)

	updateP := domain.Product{Name: "Updated Product", Price: 15}
	updated, err := repo.Update(created.ID, updateP)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Name != "Updated Product" || updated.Price != 15 {
		t.Fatal("expected product to be updated")
	}

	_, err = repo.Update("invalid_id", updateP)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{Name: "Product", Price: 10}
	created, _ := repo.Create(p)

	err := repo.Delete(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(created.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}

	err = repo.Delete("invalid_id")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
