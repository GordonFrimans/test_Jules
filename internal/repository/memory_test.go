package repository_test

import (
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"errors"
	"testing"
)

func TestMemoryRepository_CreateAndGetByID(t *testing.T) {
	repo := repository.NewMemoryRepository()

	product := &domain.Product{
		ID:    "test-1",
		Name:  "Test Product",
		Price: 100.0,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("unexpected error creating product: %v", err)
	}

	gotProduct, err := repo.GetByID("test-1")
	if err != nil {
		t.Fatalf("unexpected error getting product: %v", err)
	}

	if gotProduct.ID != product.ID || gotProduct.Name != product.Name || gotProduct.Price != product.Price {
		t.Errorf("got product %v, want %v", gotProduct, product)
	}
}

func TestMemoryRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()

	_, err := repo.GetByID("non-existent")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got: %v", err)
	}
}

func TestMemoryRepository_Update(t *testing.T) {
	repo := repository.NewMemoryRepository()

	product := &domain.Product{
		ID:    "test-1",
		Name:  "Old Name",
		Price: 50.0,
	}
	_ = repo.Create(product)

	updatedProduct := &domain.Product{
		ID:    "test-1",
		Name:  "New Name",
		Price: 75.0,
	}

	err := repo.Update(updatedProduct)
	if err != nil {
		t.Fatalf("unexpected error updating product: %v", err)
	}

	gotProduct, _ := repo.GetByID("test-1")
	if gotProduct.Name != "New Name" || gotProduct.Price != 75.0 {
		t.Errorf("update failed, got %v", gotProduct)
	}
}

func TestMemoryRepository_Update_NotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()

	product := &domain.Product{ID: "non-existent"}
	err := repo.Update(product)
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got: %v", err)
	}
}

func TestMemoryRepository_Delete(t *testing.T) {
	repo := repository.NewMemoryRepository()

	product := &domain.Product{ID: "test-1"}
	_ = repo.Create(product)

	err := repo.Delete("test-1")
	if err != nil {
		t.Fatalf("unexpected error deleting product: %v", err)
	}

	_, err = repo.GetByID("test-1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound after deletion, got: %v", err)
	}
}

func TestMemoryRepository_Delete_NotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()

	err := repo.Delete("non-existent")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got: %v", err)
	}
}

func TestMemoryRepository_List(t *testing.T) {
	repo := repository.NewMemoryRepository()

	products := []*domain.Product{
		{ID: "1", Name: "P1", Price: 10},
		{ID: "2", Name: "P2", Price: 20},
	}

	for _, p := range products {
		_ = repo.Create(p)
	}

	list, err := repo.List()
	if err != nil {
		t.Fatalf("unexpected error listing products: %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected list length 2, got %d", len(list))
	}
}
