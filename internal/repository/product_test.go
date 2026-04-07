package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestProductRepository_Create(t *testing.T) {
	repo := NewProductRepository()
	p := &domain.Product{Name: "Test Product", Price: 10.0}

	err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.ID == "" {
		t.Errorf("expected product ID to be set")
	}

	if len(repo.products) != 1 {
		t.Errorf("expected 1 product in repo, got %d", len(repo.products))
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewProductRepository()
	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	got, err := repo.GetByID(p.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.ID != p.ID {
		t.Errorf("expected ID %s, got %s", p.ID, got.ID)
	}

	_, err = repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository()
	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	updatedProduct := &domain.Product{Name: "Updated Product", Price: 20.0}
	err := repo.Update(p.ID, updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	got, _ := repo.GetByID(p.ID)
	if got.Name != "Updated Product" {
		t.Errorf("expected name to be Updated Product, got %s", got.Name)
	}
	if got.Price != 20.0 {
		t.Errorf("expected price to be 20.0, got %f", got.Price)
	}

	err = repo.Update("nonexistent", updatedProduct)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository()
	p := &domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(p)

	err := repo.Delete(p.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(repo.products) != 0 {
		t.Errorf("expected 0 products in repo, got %d", len(repo.products))
	}

	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_List(t *testing.T) {
	repo := NewProductRepository()
	repo.Create(&domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(&domain.Product{Name: "Product 2", Price: 20.0})

	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
