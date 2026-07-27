package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/lemadane/carinderia.pos/internal/config"
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/sale"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/masterkeeper"
)

type TenantBackupInfo struct {
	ID             string `json:"id"`
	Slug           string `json:"slug"`
	SourcePath     string `json:"source_path"`
	BackupSubdir   string `json:"backup_subdir"`
}

type BackupManifest struct {
	Timestamp time.Time          `json:"timestamp"`
	MainDB     TenantBackupInfo   `json:"main_db"`
	Tenants    []TenantBackupInfo `json:"tenants"`
}

func main() {
	destFlag := flag.String("destination", "./backups", "Destination base directory for backups")
	flag.Parse()

	log.Println("Starting Carinderia POS Hot Backup...")

	// 1. Load application config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Open main database
	mainDBPath := filepath.Join(cfg.DataDir, "main")
	mainOpts := masterkeeper.DefaultOptions()
	mainOpts.RegisterTypes(model.Tenant{})

	mainDB, err := masterkeeper.Open(mainDBPath, mainOpts)
	if err != nil {
		log.Fatalf("Failed to open main database: %v", err)
	}
	defer mainDB.Close()

	tenantRepo, err := repository.NewTenantRepository(mainDB)
	if err != nil {
		log.Fatalf("Failed to get tenant repository: %v", err)
	}

	// 3. Create backup sub-directory
	timestamp := time.Now().Format("20060102T150405")
	backupDir, err := filepath.Abs(filepath.Join(*destFlag, "backup-"+timestamp))
	if err != nil {
		log.Fatalf("Invalid destination path: %v", err)
	}

	if err := os.MkdirAll(backupDir, 0755); err != nil {
		log.Fatalf("Failed to create backup directory: %v", err)
	}

	manifest := BackupManifest{
		Timestamp: time.Now(),
		MainDB: TenantBackupInfo{
			ID:           "main",
			Slug:         "main-registry",
			SourcePath:   mainDBPath,
			BackupSubdir: "main",
		},
		Tenants: []TenantBackupInfo{},
	}

	// 4. Hot backup main database
	log.Printf("Backing up main database to %s...", filepath.Join(backupDir, "main"))
	if err := mainDB.Backup(filepath.Join(backupDir, "main")); err != nil {
		log.Fatalf("Main database backup failed: %v", err)
	}

	// 5. Fetch all active tenants
	var tenants []model.Tenant
	err = mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		var txErr error
		tenants, txErr = tenantRepo.List(tx)
		return txErr
	})
	if err != nil {
		log.Fatalf("Failed to retrieve tenants: %v", err)
	}

	// 6. Iterate and backup each active tenant database
	for _, t := range tenants {
		if t.Status != model.StatusActive {
			log.Printf("Skipping tenant %s (status: %s)", t.Slug, t.Status)
			continue
		}

		tenantDestDir := filepath.Join(backupDir, "tenants", t.ID)
		log.Printf("Backing up tenant database '%s' (%s) to %s...", t.Slug, t.ID, tenantDestDir)

		// Open tenant database programmatically
		tenantOpts := masterkeeper.DefaultOptions()
		tenantOpts.RegisterTypes(
			tenantcontext.TenantProfile{},
			product.Product{},
			sale.Sale{},
			sale.SaleItem{},
			sale.Sequence{},
		)

		tDB, err := masterkeeper.Open(t.DatabasePath, tenantOpts)
		if err != nil {
			log.Printf("ERROR: Failed to open database for tenant %s: %v", t.Slug, err)
			continue
		}

		// Perform hot backup
		if err := tDB.Backup(tenantDestDir); err != nil {
			log.Printf("ERROR: Backup failed for tenant %s: %v", t.Slug, err)
			tDB.Close()
			continue
		}

		tDB.Close()

		manifest.Tenants = append(manifest.Tenants, TenantBackupInfo{
			ID:           t.ID,
			Slug:         t.Slug,
			SourcePath:   t.DatabasePath,
			BackupSubdir: filepath.Join("tenants", t.ID),
		})
	}

	// 7. Save backup manifest JSON
	manifestPath := filepath.Join(backupDir, "manifest.json")
	manifestFile, err := os.Create(manifestPath)
	if err != nil {
		log.Fatalf("Failed to create manifest file: %v", err)
	}
	defer manifestFile.Close()

	encoder := json.NewEncoder(manifestFile)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(manifest); err != nil {
		log.Fatalf("Failed to write manifest file: %v", err)
	}

	log.Printf("Backup completed successfully! Manifest written to %s", manifestPath)
}
