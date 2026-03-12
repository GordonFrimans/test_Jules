package repository

import (
	"testing"

	"crud-app/internal/domain"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	product := domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 10.0,
	}
	err := repo.Create(product)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test GetByID
	p, err := repo.GetByID("1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if p.Name != "Test Product" {
		t.Errorf("Expected Test Product, got %v", p.Name)
	}

	// Test GetByID Not Found
	_, err = repo.GetByID("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// Test GetAll
	products, err := repo.GetAll()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("Expected 1 product, got %v", len(products))
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	p, _ = repo.GetByID("1")
	if p.Name != "Updated Product" {
		t.Errorf("Expected Updated Product, got %v", p.Name)
	}

	// Test Update Not Found
	notFoundProduct := domain.Product{ID: "2", Name: "Not Found", Price: 20.0}
	err = repo.Update(notFoundProduct)
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	_, err = repo.GetByID("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}

	// Test Delete Not Found
	err = repo.Delete("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("Expected ErrProductNotFound, got %v", err)
	}
}
