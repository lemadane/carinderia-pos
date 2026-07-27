package product

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/lemadane/masterkeeper"
	"github.com/lemadane/master-router/router"
)

func TestProductCRUDAndValidation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "carinderia-product-test-*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(Product{})
	db, err := masterkeeper.Open(tempDir, opts)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	repo, err := NewProductRepository(db)
	if err != nil {
		t.Fatalf("init repo: %v", err)
	}

	service := NewProductService(repo)

	// 1. Successful creation
	dto := ProductDTO{
		Code:        "ADB01",
		Name:        "Chicken Adobo",
		Category:    "Ulam",
		Description: "Tender chicken cooked in vinegar and soy sauce",
		PriceRaw:    "125.50",
		IsAvailable: true,
	}

	p, err := service.Create(context.Background(), db, dto)
	if err != nil {
		t.Fatalf("failed to create product: %v", err)
	}

	if p.PriceCentavos != 12550 {
		t.Errorf("expected price centavos to be 12550, got %d", p.PriceCentavos)
	}

	if p.Code != "ADB01" {
		t.Errorf("expected code to be uppercase ADB01, got %q", p.Code)
	}

	// 2. Reject duplicate code
	_, err = service.Create(context.Background(), db, dto)
	if err == nil {
		t.Error("expected duplicate code error, got nil")
	}

	// 3. Validation fields failure
	invalidDTO := ProductDTO{
		Code:     "", // empty
		Name:     "Test",
		Category: "Ulam",
		PriceRaw: "invalid-price",
	}

	_, err = service.Create(context.Background(), db, invalidDTO)
	if err == nil {
		t.Error("expected validation error, got nil")
	}

	var httpErr *router.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != 422 {
		t.Errorf("expected 422 HTTPError, got %v", err)
	}

	if _, ok := httpErr.Fields["code"]; !ok {
		t.Error("expected field validation error on code")
	}
	if _, ok := httpErr.Fields["price"]; !ok {
		t.Error("expected field validation error on price")
	}

	// 4. Update product
	updateDTO := ProductDTO{
		Code:        "ADB01",
		Name:        "Special Chicken Adobo",
		Category:    "Ulam",
		Description: "Tender chicken cooked in vinegar and soy sauce",
		PriceRaw:    "130.00",
		IsAvailable: false,
	}

	updated, err := service.Update(context.Background(), db, p.ID, updateDTO)
	if err != nil {
		t.Fatalf("failed to update product: %v", err)
	}

	if updated.Name != "Special Chicken Adobo" {
		t.Errorf("expected updated name, got %q", updated.Name)
	}

	if updated.PriceCentavos != 13000 {
		t.Errorf("expected updated price, got %d", updated.PriceCentavos)
	}

	if updated.IsAvailable {
		t.Error("expected availability to be false")
	}

	// 5. Toggle availability
	toggled, err := service.ToggleAvailability(context.Background(), db, p.ID)
	if err != nil {
		t.Fatalf("failed to toggle availability: %v", err)
	}

	if !toggled.IsAvailable {
		t.Error("expected toggled availability to be true")
	}

	// 6. Archive product
	err = service.Archive(context.Background(), db, p.ID)
	if err != nil {
		t.Fatalf("failed to archive product: %v", err)
	}

	// Should not find in active search
	active, err := repo.Search(nil, ProductSearchQuery{})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}

	found := false
	for _, item := range active {
		if item.ID == p.ID {
			found = true
		}
	}
	if found {
		t.Error("expected archived product to be filtered out of active list")
	}

	// Verify it still exists in storage but is flagged as archived
	dbProd, dbFound, err := repo.FindByID(nil, p.ID)
	if err != nil || !dbFound {
		t.Fatalf("archived product should remain in database storage: %v", err)
	}
	if !dbProd.IsArchived {
		t.Error("expected IsArchived to be true")
	}
}
