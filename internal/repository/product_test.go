package repository

import (
	"crud-app/internal/domain"
	"errors"
	"testing"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create and Get
	p := domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	fetched, err := repo.Get("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fetched.Name != p.Name {
		t.Errorf("expected name %s, got %s", p.Name, fetched.Name)
	}

	// Test Update
	p.Name = "Updated Product 1"
	err = repo.Update("1", p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	fetched, _ = repo.Get("1")
	if fetched.Name != "Updated Product 1" {
		t.Errorf("expected name updated, got %s", fetched.Name)
	}

	// Test List
	repo.Create(domain.Product{ID: "2", Name: "Product 2", Price: 20.0})
	list, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 products, got %d", len(list))
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = repo.Get("1")
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
