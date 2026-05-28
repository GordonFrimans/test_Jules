package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository_CreateAndGet(t *testing.T) {
	repo := NewProductRepository()
	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.0,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved != product {
		t.Fatalf("expected %v, got %v", product, retrieved)
	}
}

func TestProductRepository_GetByID_NotFound(t *testing.T) {
	repo := NewProductRepository()

	_, err := repo.GetByID("non-existent")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestProductRepository_GetAll(t *testing.T) {
	repo := NewProductRepository()
	p1 := domain.Product{ID: "1", Name: "P1", Price: 10}
	p2 := domain.Product{ID: "2", Name: "P2", Price: 20}

	repo.Create(p1)
	repo.Create(p2)

	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %v", len(products))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{ID: "1", Name: "P1", Price: 10}
	repo.Create(p)

	pUpdated := domain.Product{ID: "1", Name: "P1 Updated", Price: 15}
	err := repo.Update(pUpdated)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ := repo.GetByID("1")
	if retrieved.Name != "P1 Updated" || retrieved.Price != 15 {
		t.Fatalf("expected updated product, got %v", retrieved)
	}
}

func TestProductRepository_Update_NotFound(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{ID: "1", Name: "P1", Price: 10}

	err := repo.Update(p)
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := NewProductRepository()
	p := domain.Product{ID: "1", Name: "P1", Price: 10}
	repo.Create(p)

	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestProductRepository_Delete_NotFound(t *testing.T) {
	repo := NewProductRepository()

	err := repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}
