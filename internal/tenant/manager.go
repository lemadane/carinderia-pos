package tenant

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lemadane/carinderia.pos/internal/config"
	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/sale"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/masterkeeper"
)

type TenantDBManager interface {
	ResolveBySlug(ctx context.Context, slug string) (*tenantcontext.TenantContext, error)
	OpenDBForUUID(uuid string) (*masterkeeper.Database, error)
	Close() error
}

type tenantDBManager struct {
	cfg        *config.Config
	tenantRepo repository.TenantRepository
	mainDB     *masterkeeper.Database

	mu        sync.RWMutex
	tenantDBs map[string]*masterkeeper.Database // tenantUUID -> db handle
}

func NewTenantDBManager(cfg *config.Config, mainDB *masterkeeper.Database, tenantRepo repository.TenantRepository) TenantDBManager {
	return &tenantDBManager{
		cfg:        cfg,
		tenantRepo: tenantRepo,
		mainDB:     mainDB,
		tenantDBs:  make(map[string]*masterkeeper.Database),
	}
}

func (m *tenantDBManager) ResolveBySlug(ctx context.Context, slug string) (*tenantcontext.TenantContext, error) {
	// 1. Find tenant in the main database
	var tenant model.Tenant
	var found bool
	var err error

	err = m.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		var txErr error
		tenant, found, txErr = m.tenantRepo.FindBySlug(tx, slug)
		return txErr
	})

	if err != nil {
		return nil, fmt.Errorf("query tenant by slug: %w", err)
	}

	if !found {
		return nil, httperror.ErrTenantNotFound
	}

	if tenant.Status != model.StatusActive {
		return nil, fmt.Errorf("%w: status is %s", httperror.ErrTenantUnavailable, tenant.Status)
	}

	// 2. Open or get cached database
	db, err := m.OpenDBForUUID(tenant.ID)
	if err != nil {
		return nil, fmt.Errorf("open tenant database: %w", err)
	}

	// 3. Fetch Tenant Profile
	profileTable, err := masterkeeper.GetTable[string, tenantcontext.TenantProfile](db, "profiles")
	if err != nil {
		return nil, fmt.Errorf("get profiles table: %w", err)
	}

	profile, profileFound, err := profileTable.FindByID(nil, tenantcontext.ProfileID)
	if err != nil {
		return nil, fmt.Errorf("find profile by ID: %w", err)
	}

	if !profileFound {
		// Fallback default profile if not found
		profile = tenantcontext.TenantProfile{
			ID:             tenantcontext.ProfileID,
			BusinessName:   tenant.BusinessName,
			CurrencyCode:   "PHP",
			TimeZone:       "Asia/Manila",
			ReceiptMessage: "Salamat po!",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
	}

	return &tenantcontext.TenantContext{
		Tenant:  tenant,
		DB:      db,
		Profile: profile,
	}, nil
}

func (m *tenantDBManager) OpenDBForUUID(uuid string) (*masterkeeper.Database, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check cache
	if db, exists := m.tenantDBs[uuid]; exists {
		return db, nil
	}

	// Construct DB path safely based on the uuid, not the user slug
	dbPath := filepath.Join(m.cfg.DataDir, "tenants", uuid)
	if err := os.MkdirAll(dbPath, 0755); err != nil {
		return nil, fmt.Errorf("create tenant db directory: %w", err)
	}

	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(
		tenantcontext.TenantProfile{},
		product.Product{},
		sale.Sale{},
		sale.SaleItem{},
		sale.Sequence{},
	)

	db, err := masterkeeper.Open(dbPath, opts)
	if err != nil {
		return nil, err
	}

	m.tenantDBs[uuid] = db
	return db, nil
}

func (m *tenantDBManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var firstErr error
	for uuid, db := range m.tenantDBs {
		if err := db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(m.tenantDBs, uuid)
	}

	return firstErr
}
