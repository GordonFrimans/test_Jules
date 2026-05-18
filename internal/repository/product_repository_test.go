package repository

import (
	"crud-app/internal/domain"
	"errors"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	product1 := &domain.Product{Name: "Test Product 1", Price: 10.0}
	err := repo.Create(product1)
	if err != nil {
		t.Fatalf("Expected no error on create, got %v", err)
	}
	if product1.ID == "" {
		t.Fatal("Expected product ID to be generated")
	}

	product2 := &domain.Product{Name: "Test Product 2", Price: 20.0}
	repo.Create(product2)

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Expected no error on get all, got %v", err)
	}
	if len(products) != 2 {
		t.Fatalf("Expected 2 products, got %d", len(products))
	}

	// Test GetByID
	fetchedProduct, err := repo.GetByID(product1.ID)
	if err != nil {
		t.Fatalf("Expected no error on get by id, got %v", err)
	}
	if fetchedProduct.Name != "Test Product 1" {
		t.Fatalf("Expected name 'Test Product 1', got '%s'", fetchedProduct.Name)
	}

	// Test GetByID - Not Found
	_, err = repo.GetByID("non-existent-id")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("Expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	product1.Name = "Updated Product 1"
	err = repo.Update(product1)
	if err != nil {
		t.Fatalf("Expected no error on update, got %v", err)
	}

	fetchedProduct, _ = repo.GetByID(product1.ID)
	if fetchedProduct.Name != "Updated Product 1" {
		t.Fatalf("Expected name 'Updated Product 1', got '%s'", fetchedProduct.Name)
	}

	// Test Update - Not Found
	err = repo.Update(&domain.Product{ID: "non-existent-id", Name: "Ghost", Price: 0})
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("Expected ErrProductNotFound, got %v", err)
	}

	// Test Delete
	err = repo.Delete(product1.ID)
	if err != nil {
		t.Fatalf("Expected no error on delete, got %v", err)
	}

	_, err = repo.GetByID(product1.ID)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("Expected ErrProductNotFound, got %v", err)
	}

	// Test Delete - Not Found
	err = repo.Delete("non-existent-id")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Fatalf("Expected ErrProductNotFound, got %v", err)
	}
}
