package repository_test

import (
	"crud-app/internal/domain"
	"crud-app/internal/repository"
	"testing"
)

func TestMemoryRepository_CreateAndGet(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}

	err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetched, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched != p {
		t.Errorf("expected %v, got %v", p, fetched)
	}
}

func TestMemoryRepository_GetNotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()

	_, err := repo.GetByID("nonexistent")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestMemoryRepository_Update(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}
	repo.Create(p)

	p.Name = "Updated Product"
	err := repo.Update(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetched, _ := repo.GetByID("1")
	if fetched.Name != "Updated Product" {
		t.Errorf("expected Updated Product, got %v", fetched.Name)
	}
}

func TestMemoryRepository_Delete(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p := domain.Product{ID: "1", Name: "Test Product", Price: 10.5}
	repo.Create(p)

	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected %v, got %v", domain.ErrProductNotFound, err)
	}
}

func TestMemoryRepository_List(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p1 := domain.Product{ID: "1", Name: "P1", Price: 10}
	p2 := domain.Product{ID: "2", Name: "P2", Price: 20}
	repo.Create(p1)
	repo.Create(p2)

	list, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected 2 items, got %v", len(list))
	}
}
