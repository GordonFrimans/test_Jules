package repository

import (
	"errors"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	product := &domain.Product{Name: "Test Product", Price: 10.99}
	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if product.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}

	// Test GetByID
	retrieved, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.Name != product.Name {
		t.Errorf("expected %s, got %s", product.Name, retrieved.Name)
	}

	// Test GetAll
	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 product, got %d", len(all))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	updated, _ := repo.GetByID(product.ID)
	if updated.Name != "Updated Product" {
		t.Errorf("expected 'Updated Product', got %s", updated.Name)
	}

	// Test Delete
	err = repo.Delete(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID after Delete
	_, err = repo.GetByID(product.ID)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
