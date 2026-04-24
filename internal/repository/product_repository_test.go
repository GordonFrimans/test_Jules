package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	product := &domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.99,
	}
	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	// Test GetByID
	fetchedProduct, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error on get, got %v", err)
	}
	if fetchedProduct.Name != "Test Product" {
		t.Errorf("expected product name 'Test Product', got '%s'", fetchedProduct.Name)
	}

	// Test GetByID - Not Found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error on update, got %v", err)
	}

	fetchedProduct, _ = repo.GetByID("1")
	if fetchedProduct.Name != "Updated Product" {
		t.Errorf("expected product name 'Updated Product', got '%s'", fetchedProduct.Name)
	}

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error on get all, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error on delete, got %v", err)
	}

	// Test Delete - Not Found
	err = repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
