package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestInMemoryProductRepo(t *testing.T) {
	repo := NewInMemoryProductRepo()

	// Test Create
	newProduct := &domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}

	err := repo.Create(newProduct)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	if newProduct.ID == "" {
		t.Errorf("Expected product ID to be set, got empty string")
	}

	// Test GetByID
	retrievedProduct, err := repo.GetByID(newProduct.ID)
	if err != nil {
		t.Fatalf("Failed to get product by ID: %v", err)
	}

	if retrievedProduct.Name != "Test Product" {
		t.Errorf("Expected name 'Test Product', got '%s'", retrievedProduct.Name)
	}

	// Test Update
	retrievedProduct.Name = "Updated Product"
	retrievedProduct.Price = 149.99
	err = repo.Update(newProduct.ID, retrievedProduct)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}

	updatedProduct, _ := repo.GetByID(newProduct.ID)
	if updatedProduct.Name != "Updated Product" {
		t.Errorf("Expected name 'Updated Product', got '%s'", updatedProduct.Name)
	}

	// Test List
	products, err := repo.List()
	if err != nil {
		t.Fatalf("Failed to list products: %v", err)
	}

	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// Test Delete
	err = repo.Delete(newProduct.ID)
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	// Test GetByID after Delete
	_, err = repo.GetByID(newProduct.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got: %v", err)
	}

	// Test List after delete
	products, _ = repo.List()
	if len(products) != 0 {
		t.Errorf("Expected 0 products, got %d", len(products))
	}
}
