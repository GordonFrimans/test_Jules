package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	p1 := &domain.Product{Name: "Product 1", Price: 10.0}
	err := repo.Create(p1)
	if err != nil {
		t.Fatalf("expected no error on Create, got: %v", err)
	}
	if p1.ID == "" {
		t.Fatal("expected product to have an ID after Create")
	}

	// Test GetByID
	fetched, err := repo.GetByID(p1.ID)
	if err != nil {
		t.Fatalf("expected no error on GetByID, got: %v", err)
	}
	if fetched.Name != p1.Name || fetched.Price != p1.Price {
		t.Fatalf("expected fetched product to match created product")
	}

	// Test GetAll
	p2 := &domain.Product{Name: "Product 2", Price: 20.0}
	_ = repo.Create(p2)

	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error on GetAll, got: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 products, got: %d", len(all))
	}

	// Test Update
	p1.Name = "Updated Product 1"
	err = repo.Update(p1)
	if err != nil {
		t.Fatalf("expected no error on Update, got: %v", err)
	}
	fetchedUpdated, _ := repo.GetByID(p1.ID)
	if fetchedUpdated.Name != "Updated Product 1" {
		t.Fatalf("expected updated name")
	}

	// Test Delete
	err = repo.Delete(p1.ID)
	if err != nil {
		t.Fatalf("expected no error on Delete, got: %v", err)
	}

	_, err = repo.GetByID(p1.ID)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound after deletion, got: %v", err)
	}
}
