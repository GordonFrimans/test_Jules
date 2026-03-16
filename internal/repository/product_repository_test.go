package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.99,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	retrieved, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.Name != "Test Product" {
		t.Errorf("expected name 'Test Product', got %s", retrieved.Name)
	}

	// Test GetByID - Not Found
	_, err = repo.GetByID("999")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.GetByID("1")
	if updated.Name != "Updated Product" {
		t.Errorf("expected updated name, got %s", updated.Name)
	}

	// Test Update - Not Found
	err = repo.Update(domain.Product{ID: "999"})
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after delete, got %v", err)
	}

	// Test Delete - Not Found
	err = repo.Delete("999")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
