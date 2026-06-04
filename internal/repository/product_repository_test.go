package repository

import (
	"crud-app/internal/domain"
	"sync"
	"testing"
)

func TestProductRepository(t *testing.T) {
	repo := NewInMemoryProductRepository()

	// Helper to reset repository
	resetRepo := func() {
		repo = NewInMemoryProductRepository()
	}

	t.Run("Create", func(t *testing.T) {
		resetRepo()
		product := &domain.Product{ID: "1", Name: "Test Product", Price: 10.0}
		err := repo.Create(product)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		retrieved, err := repo.Get("1")
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if retrieved.Name != "Test Product" {
			t.Errorf("expected product name 'Test Product', got %s", retrieved.Name)
		}
	})

	t.Run("Get", func(t *testing.T) {
		resetRepo()
		repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})

		tests := []struct {
			name      string
			id        string
			expectErr bool
		}{
			{"Existing", "1", false},
			{"NonExisting", "2", true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := repo.Get(tt.id)
				if (err != nil) != tt.expectErr {
					t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		resetRepo()
		repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})

		tests := []struct {
			name      string
			product   *domain.Product
			expectErr bool
		}{
			{"Existing", &domain.Product{ID: "1", Name: "P1 Updated", Price: 15.0}, false},
			{"NonExisting", &domain.Product{ID: "2", Name: "P2", Price: 20.0}, true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := repo.Update(tt.product)
				if (err != nil) != tt.expectErr {
					t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				}
			})
		}
	})

	t.Run("Delete", func(t *testing.T) {
		resetRepo()
		repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})

		tests := []struct {
			name      string
			id        string
			expectErr bool
		}{
			{"Existing", "1", false},
			{"NonExisting", "2", true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := repo.Delete(tt.id)
				if (err != nil) != tt.expectErr {
					t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		resetRepo()
		repo.Create(&domain.Product{ID: "1", Name: "P1", Price: 10.0})
		repo.Create(&domain.Product{ID: "2", Name: "P2", Price: 20.0})

		products, err := repo.List()
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if len(products) != 2 {
			t.Errorf("expected 2 products, got %d", len(products))
		}
	})

	t.Run("ConcurrentAccess", func(t *testing.T) {
		resetRepo()
		var wg sync.WaitGroup

		// Create concurrently
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				repo.Create(&domain.Product{ID: "1", Name: "P1", Price: float64(i)})
			}(i)
		}

		// Read concurrently
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				repo.Get("1")
			}()
		}

		wg.Wait()
	})
}
