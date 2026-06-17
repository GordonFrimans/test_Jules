package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()

	// Test Create
	p := domain.Product{ID: "1", Name: "Laptop", Price: 1000.0}
	err := repo.Create(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	got, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != p {
		t.Errorf("expected %v, got %v", p, got)
	}

	// Test GetByID NotFound
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	p2 := domain.Product{ID: "2", Name: "Mouse", Price: 50.0}
	repo.Create(p2)
	all, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 products, got %d", len(all))
	}

	// Test Update
	p.Name = "Gaming Laptop"
	err = repo.Update(p)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.GetByID("1")
	if updated.Name != "Gaming Laptop" {
		t.Errorf("expected Gaming Laptop, got %s", updated.Name)
	}

	// Test Update NotFound
	err = repo.Update(domain.Product{ID: "3", Name: "Keyboard", Price: 100.0})
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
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

	// Test Delete NotFound
	err = repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
