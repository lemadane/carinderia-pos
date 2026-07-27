package tenant

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lemadane/carinderia.pos/internal/config"
	"github.com/lemadane/carinderia.pos/internal/idgen"
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/masterkeeper"
)

func TestSlugValidation(t *testing.T) {
	tests := []struct {
		slug  string
		valid bool
	}{
		{"lemuels-carinderia", true},
		{"nanays-kainan-123", true},
		{"short", true},
		{"sh", false}, // too short
		{"very-long-slug-more-than-fifty-characters-not-allowed-here", false},
		{"consecutive--hyphens", false},
		{"-starts-with-hyphen", false},
		{"ends-with-hyphen-", false},
		{"contains.dots", false},
		{"invalid_character!", false},
	}

	for _, tt := range tests {
		normalized := strings.ToLower(strings.TrimSpace(tt.slug))
		valid := len(normalized) >= 3 && len(normalized) <= 50 && slugRegex.MatchString(normalized)
		if valid != tt.valid {
			t.Errorf("Slug %q: expected validity %v, got %v", tt.slug, tt.valid, valid)
		}
	}
}

func TestProvisionAndIsolation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "carinderia-test-*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg := &config.Config{
		Env:      "development",
		Addr:     ":8080",
		DataDir:  tempDir,
		BaseURL:  "http://localhost:8080",
		LogLevel: "debug",
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	mainDBPath := filepath.Join(tempDir, "main")
	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(model.Tenant{})
	mainDB, err := masterkeeper.Open(mainDBPath, opts)
	if err != nil {
		t.Fatalf("open main db: %v", err)
	}
	defer mainDB.Close()

	tenantRepo, err := repository.NewTenantRepository(mainDB)
	if err != nil {
		t.Fatalf("init tenant repo: %v", err)
	}

	dbManager := NewTenantDBManager(cfg, mainDB, tenantRepo)
	defer dbManager.Close()

	service := NewProvisionService(cfg, mainDB, tenantRepo, dbManager, logger)

	// 1. Provision Tenant A
	tenantA, err := service.Provision(context.Background(), "Tenant A Business", "tenant-a", "Address A", "123")
	if err != nil {
		t.Fatalf("provision tenant A: %v", err)
	}

	if tenantA.Status != model.StatusActive {
		t.Errorf("expected tenant A to be active, got %s", tenantA.Status)
	}

	// 2. Reject Duplicate Slug
	_, err = service.Provision(context.Background(), "Tenant A Duplicate", "tenant-a", "Address Dup", "123")
	if err == nil {
		t.Error("expected error provisioning duplicate slug, got nil")
	}

	// 3. Provision Tenant B
	tenantB, err := service.Provision(context.Background(), "Tenant B Business", "tenant-b", "Address B", "456")
	if err != nil {
		t.Fatalf("provision tenant B: %v", err)
	}

	if tenantB.Status != model.StatusActive {
		t.Errorf("expected tenant B to be active, got %s", tenantB.Status)
	}

	// 4. Resolve Databases
	ctxA, err := dbManager.ResolveBySlug(context.Background(), "tenant-a")
	if err != nil {
		t.Fatalf("resolve tenant A: %v", err)
	}

	ctxB, err := dbManager.ResolveBySlug(context.Background(), "tenant-b")
	if err != nil {
		t.Fatalf("resolve tenant B: %v", err)
	}

	// Verify Tenant Context isolation
	if ctxA.DB == ctxB.DB {
		t.Error("Tenant A and Tenant B resolved to the same database handle")
	}

	if ctxA.Tenant.ID == ctxB.Tenant.ID {
		t.Error("Tenant A and Tenant B resolved to the same ID")
	}

	// 5. Test Data Isolation
	prodRepoA, _ := product.NewProductRepository(ctxA.DB)
	prodRepoB, _ := product.NewProductRepository(ctxB.DB)

	err = ctxA.DB.Transaction(func(tx *masterkeeper.Transaction) error {
		p := product.Product{
			ID:            "prod-a-1",
			Code:          "MENU01",
			Name:          "Adobo A",
			Category:      "Ulam",
			PriceCentavos: 10000,
			IsAvailable:   true,
			CreatedAt:     time.Now(),
		}
		return prodRepoA.Insert(tx, p)
	})
	if err != nil {
		t.Fatalf("insert product in A: %v", err)
	}

	err = ctxB.DB.Transaction(func(tx *masterkeeper.Transaction) error {
		p := product.Product{
			ID:            "prod-b-1",
			Code:          "MENU01", // SAME CODE!
			Name:          "Adobo B", // DIFFERENT NAME!
			Category:      "Ulam",
			PriceCentavos: 12000, // DIFFERENT PRICE!
			IsAvailable:   true,
			CreatedAt:     time.Now(),
		}
		return prodRepoB.Insert(tx, p)
	})
	if err != nil {
		t.Fatalf("insert product in B: %v", err)
	}

	prodA, found, err := prodRepoA.FindByID(nil, "prod-a-1")
	if err != nil || !found {
		t.Fatalf("expected product-a-1 to be found in A: %v", err)
	}

	if prodA.Name != "Adobo A" {
		t.Errorf("expected product A name to be 'Adobo A', got %q", prodA.Name)
	}

	_, foundInB, _ := prodRepoB.FindByID(nil, "prod-a-1")
	if foundInB {
		t.Error("leak: Tenant B has visibility into Tenant A's product ID")
	}

	pA, found, _ := prodRepoA.FindByCode(nil, "MENU01")
	if !found || pA.Name != "Adobo A" {
		t.Errorf("Tenant A search failed, got name %q", pA.Name)
	}

	pB, found, _ := prodRepoB.FindByCode(nil, "MENU01")
	if !found || pB.Name != "Adobo B" {
		t.Errorf("Tenant B search failed, got name %q", pB.Name)
	}
}

func TestProvisioningCleanupOnFailure(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "carinderia-test-*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg := &config.Config{
		Env:      "development",
		Addr:     ":8080",
		DataDir:  tempDir,
		BaseURL:  "http://localhost:8080",
		LogLevel: "debug",
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	mainDBPath := filepath.Join(tempDir, "main")
	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(model.Tenant{})
	mainDB, err := masterkeeper.Open(mainDBPath, opts)
	if err != nil {
		t.Fatalf("open main db: %v", err)
	}
	defer mainDB.Close()

	tenantRepo, err := repository.NewTenantRepository(mainDB)
	dbManager := NewTenantDBManager(cfg, mainDB, tenantRepo)
	defer dbManager.Close()

	service := NewProvisionService(cfg, mainDB, tenantRepo, dbManager, logger)

	uuid, _ := idgen.GenerateUUID()
	finalDir := filepath.Join(tempDir, "tenants", uuid)
	_ = os.MkdirAll(filepath.Dir(finalDir), 0755)
	
	err = os.WriteFile(finalDir, []byte("blocker"), 0644)
	if err != nil {
		t.Fatalf("write blocker: %v", err)
	}

	tmpPath := filepath.Join(tempDir, "tmp")
	_ = os.WriteFile(tmpPath, []byte("blocker"), 0644)

	_, err = service.Provision(context.Background(), "Fail Business", "fail-tenant", "Address", "123")
	if err == nil {
		t.Error("expected provisioning to fail, but it succeeded")
	}

	var list []model.Tenant
	_ = mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		list, _ = tenantRepo.List(tx)
		return nil
	})

	foundFailed := false
	for _, t := range list {
		if t.Slug == "fail-tenant" && t.Status == model.StatusFailed {
			foundFailed = true
		}
	}

	if !foundFailed {
		t.Error("expected to find a registry record for fail-tenant with status 'failed'")
	}
}
