package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryProductRepository_CreateAndGet(t *testing.T) {
	repo := NewMemoryProductRepository()

	product := &domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.5,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != product.ID || retrieved.Name != product.Name || retrieved.Price != product.Price {
		t.Errorf("expected %v, got %v", product, retrieved)
	}

	// Test non-existent
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_Update(t *testing.T) {
	repo := NewMemoryProductRepository()

	product := &domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.5,
	}

	repo.Create(product)

	updatedProduct := &domain.Product{
		ID:    "1",
		Name:  "Updated Product",
		Price: 20.0,
	}

	err := repo.Update(updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ := repo.GetByID("1")
	if retrieved.Name != "Updated Product" || retrieved.Price != 20.0 {
		t.Errorf("expected updated values, got %v", retrieved)
	}

	// Update non-existent
	nonExistent := &domain.Product{
		ID:    "2",
		Name:  "Non-existent",
		Price: 0,
	}
	err = repo.Update(nonExistent)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_Delete(t *testing.T) {
	repo := NewMemoryProductRepository()

	product := &domain.Product{ID: "1", Name: "Test"}
	repo.Create(product)

	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after delete, got %v", err)
	}

	// Delete non-existent
	err = repo.Delete("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_GetAll(t *testing.T) {
	repo := NewMemoryProductRepository()

	repo.Create(&domain.Product{ID: "1", Name: "Product 1"})
	repo.Create(&domain.Product{ID: "2", Name: "Product 2"})

	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(all) != 2 {
		t.Errorf("expected 2 products, got %d", len(all))
	}
}
