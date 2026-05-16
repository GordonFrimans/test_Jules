package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestProductRepository(t *testing.T) {
	repo := NewProductRepository()

	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 9.99,
	}

	// Test Create
	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != product.Name {
		t.Errorf("expected %s, got %s", product.Name, p.Name)
	}

	// Test GetByID not found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	p, _ = repo.GetByID("1")
	if p.Name != "Updated Product" {
		t.Errorf("expected Updated Product, got %s", p.Name)
	}

	// Test Update not found
	err = repo.Update(domain.Product{ID: "2"})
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

	// Test Delete not found
	err = repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}
