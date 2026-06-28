package repository

import (
	"context"
	"testing"

	"crud-app/internal/domain"
)

func TestCreate(t *testing.T) {
	repo := NewMemoryRepository()
	product := domain.Product{Name: "Test Product", Price: 10.0}

	err := repo.Create(context.Background(), &product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.ID == "" {
		t.Errorf("expected product ID to be set")
	}
}

func TestRead(t *testing.T) {
	repo := NewMemoryRepository()
	product := domain.Product{Name: "Test Product", Price: 10.0}
	repo.Create(context.Background(), &product)

	fetchedProduct, err := repo.GetByID(context.Background(), product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if fetchedProduct.Name != product.Name {
		t.Errorf("expected name %v, got %v", product.Name, fetchedProduct.Name)
	}

	_, err = repo.GetByID(context.Background(), "non-existent-id")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo := NewMemoryRepository()
	product := domain.Product{Name: "Old Name", Price: 10.0}
	repo.Create(context.Background(), &product)

	product.Name = "New Name"
	err := repo.Update(context.Background(), &product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetchedProduct, _ := repo.GetByID(context.Background(), product.ID)
	if fetchedProduct.Name != "New Name" {
		t.Errorf("expected updated name, got %v", fetchedProduct.Name)
	}
}

func TestDelete(t *testing.T) {
	repo := NewMemoryRepository()
	product := domain.Product{Name: "To Delete", Price: 10.0}
	repo.Create(context.Background(), &product)

	err := repo.Delete(context.Background(), product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(context.Background(), product.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestList(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Create(context.Background(), &domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(context.Background(), &domain.Product{Name: "Product 2", Price: 20.0})

	products, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %v", len(products))
	}
}
