package repository_test

import (
	"testing"

	"crud-app/internal/domain"
	"crud-app/internal/repository"
)

func TestProductRepository_Create(t *testing.T) {
	repo := repository.NewProductRepository()
	product := &domain.Product{
		Name:  "Test Product",
		Price: 99.99,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.ID == "" {
		t.Errorf("expected product ID to be generated")
	}

	if product.CreatedAt.IsZero() {
		t.Errorf("expected product CreatedAt to be set")
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo := repository.NewProductRepository()
	product := &domain.Product{Name: "Test", Price: 10}
	repo.Create(product)

	retrieved, err := repo.GetByID(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != product.ID {
		t.Errorf("expected ID %s, got %s", product.ID, retrieved.ID)
	}

	_, err = repo.GetByID("invalid-id")
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestProductRepository_GetAll(t *testing.T) {
	repo := repository.NewProductRepository()
	repo.Create(&domain.Product{Name: "P1", Price: 10})
	repo.Create(&domain.Product{Name: "P2", Price: 20})

	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(all) != 2 {
		t.Errorf("expected 2 products, got %d", len(all))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := repository.NewProductRepository()
	product := &domain.Product{Name: "Old", Price: 10}
	repo.Create(product)

	updatedProduct := &domain.Product{Name: "New", Price: 20}
	err := repo.Update(product.ID, updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ := repo.GetByID(product.ID)
	if retrieved.Name != "New" {
		t.Errorf("expected Name New, got %s", retrieved.Name)
	}

	err = repo.Update("invalid-id", updatedProduct)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := repository.NewProductRepository()
	product := &domain.Product{Name: "DeleteMe", Price: 10}
	repo.Create(product)

	err := repo.Delete(product.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(product.ID)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}

	err = repo.Delete("invalid-id")
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
