package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository(t *testing.T) {
	repo := NewProductRepository()

	// Test Create
	p := &domain.Product{ID: "1", Name: "Laptop", Price: 1200.50}
	if err := repo.Create(p); err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	// Test GetByID
	fetched, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error on get, got %v", err)
	}
	if fetched.Name != "Laptop" {
		t.Errorf("expected Laptop, got %s", fetched.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	p.Name = "Gaming Laptop"
	if err := repo.Update("1", p); err != nil {
		t.Fatalf("expected no error on update, got %v", err)
	}

	fetched, _ = repo.GetByID("1")
	if fetched.Name != "Gaming Laptop" {
		t.Errorf("expected Gaming Laptop, got %s", fetched.Name)
	}

	// Test List
	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error on list, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Delete
	if err := repo.Delete("1"); err != nil {
		t.Fatalf("expected no error on delete, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after deletion, got %v", err)
	}
}
