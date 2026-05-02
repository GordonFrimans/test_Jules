package repository

import (
	"crud-app/internal/domain"
	"errors"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	product1 := &domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	err := repo.Create(product1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	fetchedProduct, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetchedProduct.Name != "Product 1" {
		t.Errorf("expected Product 1, got %s", fetchedProduct.Name)
	}

	// Test GetByID - Not Found
	_, err = repo.GetByID("2")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	product1.Name = "Product 1 Updated"
	err = repo.Update(product1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetchedProduct, _ = repo.GetByID("1")
	if fetchedProduct.Name != "Product 1 Updated" {
		t.Errorf("expected Product 1 Updated, got %s", fetchedProduct.Name)
	}

	// Test Update - Not Found
	product2 := &domain.Product{ID: "2", Name: "Product 2", Price: 20.0}
	err = repo.Update(product2)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test List
	repo.Create(product2)
	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test Delete - Not Found
	err = repo.Delete("1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	products, _ = repo.List()
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}
}
