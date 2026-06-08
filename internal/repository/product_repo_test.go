package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestMemoryProductRepository(t *testing.T) {
	repo := NewMemoryProductRepository()

	// Test Create
	product := &domain.Product{
		ID:    "1",
		Name:  "Test Product",
		Price: 100.0,
	}

	err := repo.Create(product)
	if err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	// Test Get
	gotProduct, err := repo.Get("1")
	if err != nil {
		t.Fatalf("expected no error on get, got %v", err)
	}
	if gotProduct.Name != product.Name {
		t.Errorf("expected product name %s, got %s", product.Name, gotProduct.Name)
	}

	// Test Get Not Found
	_, err = repo.Get("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	// Test Update
	product.Name = "Updated Product"
	err = repo.Update(product)
	if err != nil {
		t.Fatalf("expected no error on update, got %v", err)
	}

	gotProduct, _ = repo.Get("1")
	if gotProduct.Name != "Updated Product" {
		t.Errorf("expected updated product name 'Updated Product', got %s", gotProduct.Name)
	}

	// Test Update Not Found
	err = repo.Update(&domain.Product{ID: "2", Name: "Not Found", Price: 10})
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound on update, got %v", err)
	}

	// Test List
	products, err := repo.List()
	if err != nil {
		t.Fatalf("expected no error on list, got %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Test Delete
	err = repo.Delete("1")
	if err != nil {
		t.Fatalf("expected no error on delete, got %v", err)
	}

	// Test Get after Delete
	_, err = repo.Get("1")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound after delete, got %v", err)
	}

	// Test Delete Not Found
	err = repo.Delete("2")
	if err != domain.ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound on delete, got %v", err)
	}
}
