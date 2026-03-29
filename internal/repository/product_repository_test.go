package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test List empty
	products, err := repo.List()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(products) != 0 {
		t.Errorf("expected 0 products, got %d", len(products))
	}

	// Test Create
	p1 := &domain.Product{ID: "1", Name: "Laptop", Price: 1500.0}
	if err := repo.Create(p1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name != "Laptop" {
		t.Errorf("expected Laptop, got %s", p.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID("999")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	p1.Price = 1400.0
	if err := repo.Update(p1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	p, err = repo.GetByID("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Price != 1400.0 {
		t.Errorf("expected 1400.0, got %f", p.Price)
	}

	// Test Delete
	if err := repo.Delete("1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Delete Not Found
	if err := repo.Delete("999"); err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
