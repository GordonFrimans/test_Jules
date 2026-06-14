package repository

import (
	"crud-app/internal/domain"
	"errors"
	"testing"
)

func TestProductRepository(t *testing.T) {
	repo := NewProductRepository()

	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.0,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	p, err := repo.Get("1")
	if err != nil {
		t.Fatalf("Failed to get product: %v", err)
	}
	if p.Name != "Test Product" {
		t.Errorf("Expected Test Product, got %s", p.Name)
	}

	p.Name = "Updated Product"
	err = repo.Update(p)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}

	updatedP, _ := repo.Get("1")
	if updatedP.Name != "Updated Product" {
		t.Errorf("Expected Updated Product, got %s", updatedP.Name)
	}

	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	_, err = repo.Get("1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
