package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestCreate(t *testing.T) {
	repo := NewInMemoryProductRepository()
	p := &domain.Product{ID: "1", Name: "Test Product", Price: 10.0}

	err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	saved, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if saved.Name != "Test Product" {
		t.Errorf("expected Test Product, got %s", saved.Name)
	}
}

func TestGetByID(t *testing.T) {
	repo := NewInMemoryProductRepository()
	p := &domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(p)

	// Test existing product
	saved, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if saved.ID != "1" {
		t.Errorf("expected ID 1, got %s", saved.ID)
	}

	// Test non-existing product
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo := NewInMemoryProductRepository()
	p := &domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(p)

	// Update existing product
	updatedProduct := &domain.Product{ID: "1", Name: "Updated Product", Price: 20.0}
	err := repo.Update(updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	saved, _ := repo.GetByID("1")
	if saved.Name != "Updated Product" || saved.Price != 20.0 {
		t.Errorf("expected Updated Product and 20.0, got %s and %f", saved.Name, saved.Price)
	}

	// Update non-existing product
	nonExistentProduct := &domain.Product{ID: "2", Name: "Non-existent", Price: 30.0}
	err = repo.Update(nonExistentProduct)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo := NewInMemoryProductRepository()
	p := &domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.Create(p)

	// Delete existing product
	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after deletion, got %v", err)
	}

	// Delete non-existing product
	err = repo.Delete("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestList(t *testing.T) {
	repo := NewInMemoryProductRepository()
	repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})
	repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 20.0})

	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}
