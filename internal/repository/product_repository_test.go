package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryProductRepository_CreateAndGet(t *testing.T) {
	repo := NewMemoryProductRepository()

	p := &domain.Product{
		Name:  "Test Product",
		Price: 100.0,
	}

	err := repo.Create(p)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	if p.ID == "" {
		t.Fatal("Product ID was not generated")
	}

	fetched, err := repo.GetByID(p.ID)
	if err != nil {
		t.Fatalf("Failed to get product: %v", err)
	}

	if fetched.Name != p.Name || fetched.Price != p.Price {
		t.Errorf("Fetched product does not match created product. Expected %v, got %v", p, fetched)
	}

	_, err = repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_GetAll(t *testing.T) {
	repo := NewMemoryProductRepository()

	repo.Create(&domain.Product{Name: "Product 1", Price: 10.0})
	repo.Create(&domain.Product{Name: "Product 2", Price: 20.0})

	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all products: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}
}

func TestMemoryProductRepository_Update(t *testing.T) {
	repo := NewMemoryProductRepository()

	p := &domain.Product{Name: "Old Product", Price: 50.0}
	repo.Create(p)

	p.Name = "Updated Product"
	p.Price = 60.0

	err := repo.Update(p)
	if err != nil {
		t.Fatalf("Failed to update product: %v", err)
	}

	fetched, _ := repo.GetByID(p.ID)
	if fetched.Name != "Updated Product" || fetched.Price != 60.0 {
		t.Errorf("Product was not updated properly. Got %v", fetched)
	}

	err = repo.Update(&domain.Product{ID: "nonexistent", Name: "Not Found"})
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound when updating non-existent product, got %v", err)
	}
}

func TestMemoryProductRepository_Delete(t *testing.T) {
	repo := NewMemoryProductRepository()

	p := &domain.Product{Name: "To Delete", Price: 10.0}
	repo.Create(p)

	err := repo.Delete(p.ID)
	if err != nil {
		t.Fatalf("Failed to delete product: %v", err)
	}

	_, err = repo.GetByID(p.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound after deletion, got %v", err)
	}

	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound when deleting non-existent product, got %v", err)
	}
}
