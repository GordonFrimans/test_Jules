package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository_Create(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100.0}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.ID == "" {
		t.Error("expected product ID to be generated")
	}

	// Verify it was actually stored
	stored, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("expected no error getting stored product, got %v", err)
	}
	if stored.Name != "Test Product" {
		t.Errorf("expected product name to be 'Test Product', got %s", stored.Name)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewProductRepository()

	// Test not found
	_, err := repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Add product and test retrieval
	product := &domain.Product{Name: "Existing Product", Price: 50.0}
	repo.Create(product)

	retrieved, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.ID != product.ID || retrieved.Name != "Existing Product" {
		t.Errorf("retrieved product doesn't match created product")
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "Original", Price: 10.0}
	repo.Create(product)

	updatedProduct := domain.Product{Name: "Updated", Price: 20.0}
	err := repo.Update(product.ID, updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ := repo.GetByID(product.ID)
	if retrieved.Name != "Updated" || retrieved.Price != 20.0 {
		t.Errorf("product was not updated correctly: %+v", retrieved)
	}

	// Test updating nonexistent product
	err = repo.Update("nonexistent", updatedProduct)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository()
	product := &domain.Product{Name: "To Be Deleted", Price: 10.0}
	repo.Create(product)

	err := repo.Delete(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected product to be deleted, but still found or got wrong error: %v", err)
	}

	// Test deleting nonexistent product
	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_List(t *testing.T) {
	repo := NewProductRepository()

	// Initial state empty
	list, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list) != 0 {
		t.Errorf("expected empty list, got %d items", len(list))
	}

	// Add a few products
	repo.Create(&domain.Product{Name: "Prod1", Price: 10.0})
	repo.Create(&domain.Product{Name: "Prod2", Price: 20.0})

	list, err = repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 items, got %d", len(list))
	}
}
