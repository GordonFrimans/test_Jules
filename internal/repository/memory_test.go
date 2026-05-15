package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()

	// Test Create
	p1 := &domain.Product{ID: "1", Name: "Product 1", Price: 10.0}
	err := repo.Create(p1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != "Product 1" {
		t.Errorf("expected Product 1, got %v", p.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	p1.Name = "Updated Product 1"
	err = repo.Update(p1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	p, _ = repo.GetByID("1")
	if p.Name != "Updated Product 1" {
		t.Errorf("expected Updated Product 1, got %v", p.Name)
	}

	// Test Update Not Found
	p2 := &domain.Product{ID: "2", Name: "Product 2", Price: 20.0}
	err = repo.Update(p2)
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test ListAll
	repo.Create(p2)
	list, err := repo.ListAll()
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
	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Delete Not Found
	err = repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
