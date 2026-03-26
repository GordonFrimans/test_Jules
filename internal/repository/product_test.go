package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestProductRepository_Create(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{Name: "Test Product", Price: 100.0}

	created, err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.ID == "" {
		t.Errorf("expected product ID to be generated")
	}

	if created.Name != product.Name {
		t.Errorf("expected name %s, got %s", product.Name, created.Name)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{Name: "Test Product", Price: 100.0}

	created, _ := repo.Create(product)

	retrieved, err := repo.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected id %s, got %s", created.ID, retrieved.ID)
	}

	_, err = repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{Name: "Old Name", Price: 50.0}

	created, _ := repo.Create(product)

	updatedProduct := domain.Product{Name: "New Name", Price: 100.0}
	updated, err := repo.Update(created.ID, updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if updated.Name != "New Name" {
		t.Errorf("expected updated name New Name, got %s", updated.Name)
	}

	_, err = repo.Update("nonexistent", updatedProduct)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product := domain.Product{Name: "Test Product", Price: 100.0}

	created, _ := repo.Create(product)

	err := repo.Delete(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(created.ID)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	err = repo.Delete("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_List(t *testing.T) {
	repo := NewInMemoryProductRepository()
	product1 := domain.Product{Name: "Product 1", Price: 10.0}
	product2 := domain.Product{Name: "Product 2", Price: 20.0}

	repo.Create(product1)
	repo.Create(product2)

	list, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected list length 2, got %d", len(list))
	}
}
