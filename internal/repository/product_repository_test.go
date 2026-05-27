package repository

import (
	"errors"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	product := &domain.Product{Name: "Test Product", Price: 10.5}
	if err := repo.Create(product); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if product.ID == "" {
		t.Fatal("expected product ID to be set")
	}

	// Test GetByID
	fetchedProduct, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if fetchedProduct.Name != product.Name {
		t.Errorf("expected %s, got %s", product.Name, fetchedProduct.Name)
	}

	// Test GetByID NotFound
	_, err = repo.GetByID("nonexistent")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Update
	product.Name = "Updated Product"
	if err := repo.Update(product); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	updatedProduct, _ := repo.GetByID(product.ID)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("expected Updated Product, got %s", updatedProduct.Name)
	}

	// Test Delete
	if err := repo.Delete(product.ID); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	_, err = repo.GetByID(product.ID)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
