package repository

import (
	"crud-app/internal/domain"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestMemoryProductRepository_Create(t *testing.T) {
	repo := NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}

	err := repo.Create(product)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if product.ID == uuid.Nil {
		t.Errorf("expected UUID to be generated, got nil")
	}
	if product.CreatedAt.IsZero() {
		t.Errorf("expected created_at to be set")
	}
}

func TestMemoryProductRepository_GetByID(t *testing.T) {
	repo := NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	found, err := repo.GetByID(product.ID)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if found.ID != product.ID {
		t.Errorf("expected ID %v, got %v", product.ID, found.ID)
	}

	_, err = repo.GetByID(uuid.New())
	if err != ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_GetAll(t *testing.T) {
	repo := NewMemoryProductRepository()
	product1 := &domain.Product{Name: "Test 1", Price: 10}
	product2 := &domain.Product{Name: "Test 2", Price: 20}
	repo.Create(product1)
	repo.Create(product2)

	products, err := repo.GetAll()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestMemoryProductRepository_Update(t *testing.T) {
	repo := NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	product.Name = "Updated Product"
	err := repo.Update(product)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	updated, _ := repo.GetByID(product.ID)
	if updated.Name != "Updated Product" {
		t.Errorf("expected updated name, got %s", updated.Name)
	}
}

func TestMemoryProductRepository_Delete(t *testing.T) {
	repo := NewMemoryProductRepository()
	product := &domain.Product{Name: "Test Product", Price: 100}
	repo.Create(product)

	err := repo.Delete(product.ID)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(product.ID)
	if err != ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestMemoryProductRepository_ThreadSafety(t *testing.T) {
	repo := NewMemoryProductRepository()
	var wg sync.WaitGroup
	workers := 100

	// Concurrent Create
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			p := &domain.Product{Name: "Concurrent Product", Price: float64(i)}
			repo.Create(p)
		}(i)
	}
	wg.Wait()

	products, _ := repo.GetAll()
	if len(products) != workers {
		t.Errorf("expected %d products, got %d", workers, len(products))
	}

	// Concurrent Read
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(id uuid.UUID) {
			defer wg.Done()
			repo.GetByID(id)
		}(products[i].ID)
	}
	wg.Wait()
}
