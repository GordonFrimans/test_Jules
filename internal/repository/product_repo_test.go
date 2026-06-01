package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository_CreateAndGet(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("unexpected error creating product: %v", err)
	}

	fetchedProduct, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("unexpected error getting product: %v", err)
	}

	if fetchedProduct != product {
		t.Errorf("expected product %v, got %v", product, fetchedProduct)
	}

	_, err = repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}

	repo.Create(product)

	updatedProduct := domain.Product{ID: "1", Name: "Updated Product", Price: 20.0}
	err := repo.Update(updatedProduct)
	if err != nil {
		t.Fatalf("unexpected error updating product: %v", err)
	}

	fetchedProduct, _ := repo.GetByID("1")
	if fetchedProduct != updatedProduct {
		t.Errorf("expected product %v, got %v", updatedProduct, fetchedProduct)
	}

	err = repo.Update(domain.Product{ID: "nonexistent", Name: "Fail", Price: 0})
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}

	repo.Create(product)

	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("unexpected error deleting product: %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_ListAll(t *testing.T) {
	repo := NewInMemoryProductRepository()
	products := []domain.Product{
		{ID: "1", Name: "Product 1", Price: 10.0},
		{ID: "2", Name: "Product 2", Price: 20.0},
	}

	for _, p := range products {
		repo.Create(p)
	}

	listedProducts, err := repo.ListAll()
	if err != nil {
		t.Fatalf("unexpected error listing products: %v", err)
	}

	if len(listedProducts) != 2 {
		t.Errorf("expected 2 products, got %d", len(listedProducts))
	}
}
