package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	p := &domain.Product{ID: "1", Name: "Test Product", Price: 10.5}
	if err := repo.Create(p); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	got, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Name != p.Name || got.Price != p.Price {
		t.Errorf("expected product %v, got %v", p, got)
	}

	// Test Update
	p.Name = "Updated Product"
	p.Price = 15.0
	if err := repo.Update(p); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	got, _ = repo.GetByID("1")
	if got.Name != "Updated Product" {
		t.Errorf("expected updated name, got %s", got.Name)
	}

	// Test List
	list, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 product in list, got %d", len(list))
	}

	// Test Delete
	if err := repo.Delete("1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
