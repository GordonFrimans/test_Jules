package repository

import (
	"crud-app/internal/domain"
	"testing"
)

func TestInMemoryProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Test Create
	t.Run("Create Product", func(t *testing.T) {
		product := &domain.Product{Name: "Test Product", Price: 10.5}
		err := repo.Create(product)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if product.ID == "" {
			t.Fatalf("expected product ID to be set, got empty string")
		}
	})

	// Setup initial data for subsequent tests
	product := &domain.Product{Name: "Another Product", Price: 20.0}
	repo.Create(product)
	id := product.ID

	// Test GetByID
	t.Run("GetByID Existing", func(t *testing.T) {
		p, err := repo.GetByID(id)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if p.ID != id {
			t.Fatalf("expected ID %s, got %s", id, p.ID)
		}
	})

	t.Run("GetByID Non-Existing", func(t *testing.T) {
		_, err := repo.GetByID("invalid-id")
		if err != domain.ErrProductNotFound {
			t.Fatalf("expected ErrProductNotFound, got %v", err)
		}
	})

	// Test GetAll
	t.Run("GetAll", func(t *testing.T) {
		products, err := repo.GetAll()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(products) != 2 {
			t.Fatalf("expected 2 products, got %d", len(products))
		}
	})

	// Test Update
	t.Run("Update Existing", func(t *testing.T) {
		updated := &domain.Product{Name: "Updated Name", Price: 30.0}
		err := repo.Update(id, updated)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		p, _ := repo.GetByID(id)
		if p.Name != "Updated Name" {
			t.Fatalf("expected name 'Updated Name', got '%s'", p.Name)
		}
	})

	t.Run("Update Non-Existing", func(t *testing.T) {
		updated := &domain.Product{Name: "Updated Name", Price: 30.0}
		err := repo.Update("invalid-id", updated)
		if err != domain.ErrProductNotFound {
			t.Fatalf("expected ErrProductNotFound, got %v", err)
		}
	})

	// Test Delete
	t.Run("Delete Existing", func(t *testing.T) {
		err := repo.Delete(id)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		_, err = repo.GetByID(id)
		if err != domain.ErrProductNotFound {
			t.Fatalf("expected ErrProductNotFound after delete, got %v", err)
		}
	})

	t.Run("Delete Non-Existing", func(t *testing.T) {
		err := repo.Delete("invalid-id")
		if err != domain.ErrProductNotFound {
			t.Fatalf("expected ErrProductNotFound, got %v", err)
		}
	})
}
