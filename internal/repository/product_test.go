package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestCreate(t *testing.T) {
	repo := NewProductRepository()
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(repo.products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(repo.products))
	}
}

func TestGetByID(t *testing.T) {
	repo := NewProductRepository()
	product := domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
	repo.products["1"] = product

	// Test found
	p, err := repo.GetByID("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.ID != "1" {
		t.Fatalf("expected product ID 1, got %s", p.ID)
	}

	// Test not found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo := NewProductRepository()
	repo.products["1"] = domain.Product{ID: "1", Name: "Test Product", Price: 10.0}

	// Test successful update
	updatedProduct := domain.Product{ID: "1", Name: "Updated Product", Price: 20.0}
	err := repo.Update(updatedProduct)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if repo.products["1"].Name != "Updated Product" {
		t.Fatalf("expected 'Updated Product', got '%s'", repo.products["1"].Name)
	}

	// Test update non-existent
	err = repo.Update(domain.Product{ID: "2", Name: "New Product", Price: 30.0})
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo := NewProductRepository()
	repo.products["1"] = domain.Product{ID: "1", Name: "Test Product", Price: 10.0}

	// Test successful delete
	err := repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(repo.products) != 0 {
		t.Fatalf("expected 0 products, got %d", len(repo.products))
	}

	// Test delete non-existent
	err = repo.Delete("2")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestListAll(t *testing.T) {
	repo := NewProductRepository()
	repo.products["1"] = domain.Product{ID: "1", Name: "Test Product 1", Price: 10.0}
	repo.products["2"] = domain.Product{ID: "2", Name: "Test Product 2", Price: 20.0}

	products, err := repo.ListAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}
