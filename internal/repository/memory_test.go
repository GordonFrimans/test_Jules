package repository

import (
	"errors"
	"testing"

	"crud-app/internal/domain"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID Success
	retrievedProduct, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrievedProduct.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got '%v'", retrievedProduct.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID("2")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update Success
	updatedProduct := domain.Product{Name: "Updated Product", Price: 20.0}
	err = repo.Update("1", updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrievedProduct, _ = repo.GetByID("1")
	if retrievedProduct.Name != "Updated Product" {
		t.Errorf("expected updated name, got %v", retrievedProduct.Name)
	}

	// Test Update Not Found
	err = repo.Update("2", updatedProduct)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test List
	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %v", len(products))
	}

	// Test Delete Success
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test Delete Not Found
	err = repo.Delete("1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
