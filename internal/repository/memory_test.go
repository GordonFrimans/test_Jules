package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()

	p := domain.Product{
		ID:    "test-id",
		Name:  "Test Product",
		Price: 10.0,
	}

	// Test Create
	if err := repo.Create(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// Test GetByID
	retrieved, err := repo.GetByID(p.ID)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if retrieved.Name != p.Name {
		t.Errorf("expected %s, got %s", p.Name, retrieved.Name)
	}

	// Test GetAll
	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Test Update
	p.Name = "Updated Product"
	if err := repo.Update(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	updated, _ := repo.GetByID(p.ID)
	if updated.Name != "Updated Product" {
		t.Errorf("expected Updated Product, got %s", updated.Name)
	}

	// Test Delete
	if err := repo.Delete(p.ID); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// Test GetByID after Delete
	_, err = repo.GetByID(p.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
