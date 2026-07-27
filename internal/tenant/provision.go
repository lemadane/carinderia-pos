package tenant

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lemadane/carinderia.pos/internal/config"
	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/idgen"
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/sale"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/masterkeeper"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type ProvisionService interface {
	Provision(ctx context.Context, businessName, slug, address, contact string) (model.Tenant, error)
	ReconcileStale(ctx context.Context) error
}

type provisionService struct {
	cfg        *config.Config
	mainDB     *masterkeeper.Database
	tenantRepo repository.TenantRepository
	dbManager  TenantDBManager
	logger     *slog.Logger
}

func NewProvisionService(
	cfg *config.Config,
	mainDB *masterkeeper.Database,
	tenantRepo repository.TenantRepository,
	dbManager TenantDBManager,
	logger *slog.Logger,
) ProvisionService {
	return &provisionService{
		cfg:        cfg,
		mainDB:     mainDB,
		tenantRepo: tenantRepo,
		dbManager:  dbManager,
		logger:     logger,
	}
}

func (s *provisionService) Provision(ctx context.Context, businessName, slug, address, contact string) (model.Tenant, error) {
	// Normalize slug
	slug = strings.ToLower(strings.TrimSpace(slug))

	// Validation
	if len(slug) < 3 || len(slug) > 50 {
		return model.Tenant{}, fmt.Errorf("%w: slug must be between 3 and 50 characters", httperror.ErrConflict)
	}
	if !slugRegex.MatchString(slug) {
		return model.Tenant{}, fmt.Errorf("%w: slug can only contain lowercase letters, numbers, and single hyphens", httperror.ErrConflict)
	}
	if businessName == "" {
		return model.Tenant{}, fmt.Errorf("%w: business name is required", httperror.ErrConflict)
	}

	// 1. Check duplicate slug in main database
	var duplicate bool
	var err error
	err = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		_, found, txErr := s.tenantRepo.FindBySlug(tx, slug)
		if txErr != nil {
			return txErr
		}
		if found {
			duplicate = true
		}
		return nil
	})
	if err != nil {
		return model.Tenant{}, fmt.Errorf("check duplicate slug: %w", err)
	}
	if duplicate {
		return model.Tenant{}, httperror.ErrDuplicateTenantSlug
	}

	// 2. Generate UUID and paths
	uuid, err := idgen.GenerateUUID()
	if err != nil {
		return model.Tenant{}, fmt.Errorf("generate uuid: %w", err)
	}

	tempDir := filepath.Join(s.cfg.DataDir, "tmp", "provision-"+uuid)
	finalDir := filepath.Join(s.cfg.DataDir, "tenants", uuid)

	// 3. Register registry record as "provisioning"
	tenant := model.Tenant{
		ID:           uuid,
		Slug:         slug,
		BusinessName: businessName,
		DatabasePath: finalDir,
		Status:       model.StatusProvisioning,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		return s.tenantRepo.Insert(tx, tenant)
	})
	if err != nil {
		return model.Tenant{}, fmt.Errorf("insert provisioning record: %w", err)
	}

	// Perform actual file/database provisioning
	provisionErr := func() error {
		// 4. Create temp directory
		if err := os.MkdirAll(tempDir, 0755); err != nil {
			return fmt.Errorf("create temp dir: %w", err)
		}

		// 5. Open new MasterKeeper database in temp directory
		opts := masterkeeper.DefaultOptions()
		opts.RegisterTypes(
			tenantcontext.TenantProfile{},
			product.Product{},
			sale.Sale{},
			sale.SaleItem{},
			sale.Sequence{},
		)

		db, err := masterkeeper.Open(tempDir, opts)
		if err != nil {
			return fmt.Errorf("open temp database: %w", err)
		}

		// 6. Insert initial profile
		profileTable, err := masterkeeper.GetTable[string, tenantcontext.TenantProfile](db, "profiles")
		if err != nil {
			db.Close()
			return fmt.Errorf("get profiles table: %w", err)
		}

		profile := tenantcontext.TenantProfile{
			ID:             tenantcontext.ProfileID,
			BusinessName:   businessName,
			Address:        address,
			ContactNumber:  contact,
			CurrencyCode:   "PHP",
			TimeZone:       "Asia/Manila",
			ReceiptMessage: "Salamat po!",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		err = db.Transaction(func(tx *masterkeeper.Transaction) error {
			return profileTable.Insert(tx, profile)
		})
		if err != nil {
			db.Close()
			return fmt.Errorf("insert profile: %w", err)
		}

		// 7. Seed optional sample products in development
		if s.cfg.Env == "development" {
			productTable, err := masterkeeper.GetTable[string, product.Product](db, "products")
			if err != nil {
				db.Close()
				return fmt.Errorf("get products table: %w", err)
			}

			samples := []product.Product{
				{ID: "p-adobo", Code: "ADB01", Name: "Adobo", Category: "Ulam", Description: "Pork and chicken adobo", PriceCentavos: 12000, IsAvailable: true},
				{ID: "p-sigigang", Code: "SNG01", Name: "Sinigang", Category: "Ulam", Description: "Sour tamarind pork soup", PriceCentavos: 13000, IsAvailable: true},
				{ID: "p-chicken", Code: "FRC01", Name: "Fried Chicken", Category: "Ulam", Description: "Crispy fried chicken piece", PriceCentavos: 9000, IsAvailable: true},
				{ID: "p-pancit", Code: "PCT01", Name: "Pancit", Category: "Noodles", Description: "Stir-fried bihon and canton", PriceCentavos: 8000, IsAvailable: true},
				{ID: "p-rice", Code: "RCE01", Name: "Rice", Category: "Extra", Description: "Steamed white rice", PriceCentavos: 2000, IsAvailable: true},
				{ID: "p-lumpia", Code: "LMP01", Name: "Lumpia", Category: "Snacks", Description: "Fried spring rolls (3 pcs)", PriceCentavos: 1500, IsAvailable: true},
				{ID: "p-soda", Code: "SDA01", Name: "Soft Drinks", Category: "Drinks", Description: "Chilled soda in can", PriceCentavos: 3000, IsAvailable: true},
				{ID: "p-water", Code: "WTR01", Name: "Bottled Water", Category: "Drinks", Description: "500ml mineral water", PriceCentavos: 2000, IsAvailable: true},
			}

			err = db.Transaction(func(tx *masterkeeper.Transaction) error {
				for _, p := range samples {
					p.CreatedAt = time.Now()
					p.UpdatedAt = time.Now()
					if err := productTable.Insert(tx, p); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				db.Close()
				return fmt.Errorf("seed products: %w", err)
			}
		}

		// 8. Close temp DB
		if err := db.Close(); err != nil {
			return fmt.Errorf("close temp database: %w", err)
		}

		// 9. Rename temp directory to final UUID directory
		if err := os.MkdirAll(filepath.Dir(finalDir), 0755); err != nil {
			return fmt.Errorf("create final parent dir: %w", err)
		}
		if err := os.Rename(tempDir, finalDir); err != nil {
			return fmt.Errorf("rename database directory: %w", err)
		}

		return nil
	}()

	if provisionErr != nil {
		s.logger.Error("provisioning failed", "tenant", slug, "error", provisionErr)
		_ = os.RemoveAll(tempDir)

		tenant.Status = model.StatusFailed
		tenant.UpdatedAt = time.Now()
		_ = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
			return s.tenantRepo.Update(tx, tenant)
		})

		return model.Tenant{}, fmt.Errorf("%w: %v", httperror.ErrProvisioningFailure, provisionErr)
	}

	// 10. Set status to active
	tenant.Status = model.StatusActive
	tenant.UpdatedAt = time.Now()
	err = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		return s.tenantRepo.Update(tx, tenant)
	})
	if err != nil {
		return model.Tenant{}, fmt.Errorf("activate tenant record: %w", err)
	}

	s.logger.Info("tenant provisioned successfully", "tenant", slug, "uuid", uuid)
	return tenant, nil
}

func (s *provisionService) ReconcileStale(ctx context.Context) error {
	var list []model.Tenant
	var err error

	err = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		var txErr error
		list, txErr = s.tenantRepo.List(tx)
		return txErr
	})
	if err != nil {
		return fmt.Errorf("list tenants: %w", err)
	}

	for _, t := range list {
		if t.Status == model.StatusProvisioning {
			s.logger.Warn("detected stale provisioning tenant, marking as failed", "slug", t.Slug, "uuid", t.ID)
			t.Status = model.StatusFailed
			t.UpdatedAt = time.Now()

			err = s.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
				return s.tenantRepo.Update(tx, t)
			})
			if err != nil {
				s.logger.Error("failed to reconcile stale tenant", "slug", t.Slug, "error", err)
			}

			tempDir := filepath.Join(s.cfg.DataDir, "tmp", "provision-"+t.ID)
			_ = os.RemoveAll(tempDir)
		}
	}

	return nil
}
