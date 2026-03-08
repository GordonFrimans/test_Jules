package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestProductRepository_Create(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{
		Name:        "Test Product",
		Description: "A test description",
		Price:       99.99,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}
	if product.ID == "" {
		t.Fatal("Expected product ID to be set, got empty string")
	}

	storedProduct, exists := repo.products[product.ID]
	if !exists {
		t.Fatalf("Product not found in repository map")
	}
	if storedProduct.Name != product.Name {
		t.Errorf("Expected name %s, got %s", product.Name, storedProduct.Name)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "GetByID Test"}
	repo.Create(product)

	retrievedProduct, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("Failed to get product by ID: %v", err)
	}
	if retrievedProduct.ID != product.ID {
		t.Errorf("Expected ID %s, got %s", product.ID, retrievedProduct.ID)
	}

	_, err = repo.GetByID("nonexistent-id")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_GetAll(t *testing.T) {
	repo := NewProductRepository()
	repo.Create(&domain.Product{Name: "Product 1"})
	repo.Create(&domain.Product{Name: "Product 2"})

	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "Old Name"}
	repo.Create(product)

	updatedData := domain.Product{Name: "New Name"}
	updatedProduct, err := repo.Update(product.ID, updatedData)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}
	if updatedProduct.Name != "New Name" {
		t.Errorf("Expected name 'New Name', got %s", updatedProduct.Name)
	}
	if updatedProduct.ID != product.ID {
		t.Errorf("Expected ID to remain %s, got %s", product.ID, updatedProduct.ID)
	}

	storedProduct, _ := repo.GetByID(product.ID)
	if storedProduct.Name != "New Name" {
		t.Errorf("Expected stored name 'New Name', got %s", storedProduct.Name)
	}

	_, err = repo.Update("nonexistent-id", updatedData)
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "To Delete"}
	repo.Create(product)

	err := repo.Delete(product.ID)
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	_, exists := repo.products[product.ID]
	if exists {
		t.Errorf("Expected product to be deleted from map")
	}

	err = repo.Delete("nonexistent-id")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
