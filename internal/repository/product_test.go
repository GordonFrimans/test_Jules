package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestProductRepository(t *testing.T) {
	repo := NewProductRepository()

	// 1. Test Create and GetByID
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}
	err := repo.Create(product)
	if err != nil {
		t.Fatalf("Expected no error on Create, got %v", err)
	}

	fetched, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("Expected no error on GetByID, got %v", err)
	}
	if fetched.Name != "Test Product" {
		t.Errorf("Expected name 'Test Product', got %s", fetched.Name)
	}

	// 2. Test GetByID not found
	_, err = repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// 3. Test GetAll
	products := repo.GetAll()
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %d", len(products))
	}

	// 4. Test Update
	product.Name = "Updated Product"
	product.Price = 15.0
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("Expected no error on Update, got %v", err)
	}

	fetched, _ = repo.GetByID("1")
	if fetched.Name != "Updated Product" || fetched.Price != 15.0 {
		t.Errorf("Expected updated fields, got Name=%s, Price=%f", fetched.Name, fetched.Price)
	}

	// 5. Test Update not found
	err = repo.Update(domain.Product{ID: "nonexistent"})
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// 6. Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("Expected no error on Delete, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound after delete, got %v", err)
	}

	// 7. Test Delete not found
	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
