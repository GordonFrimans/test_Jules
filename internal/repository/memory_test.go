package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 9.99,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	// Test GetByID
	fetched, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error on get, got %v", err)
	}
	if fetched.Name != "Test Product" {
		t.Errorf("expected name 'Test Product', got %s", fetched.Name)
	}

	// Test GetAll
	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error on get all, got %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error on update, got %v", err)
	}
	fetched, _ = repo.GetByID("1")
	if fetched.Name != "Updated Product" {
		t.Errorf("expected name 'Updated Product', got %s", fetched.Name)
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error on delete, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
