package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/lemadane/carinderia.pos/internal/config"
	"github.com/lemadane/carinderia.pos/internal/dashboard"
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/render"
	"github.com/lemadane/carinderia.pos/internal/sale"
	"github.com/lemadane/carinderia.pos/internal/tenant"
	"github.com/lemadane/carinderia.pos/web"
	"github.com/lemadane/master-router/router"
	"github.com/lemadane/masterkeeper"
	"github.com/lemadane/piped-template-engine-in-go"
)

type App struct {
	Cfg              *config.Config
	Logger           *slog.Logger
	MainDB           *masterkeeper.Database
	TenantManager    tenant.TenantDBManager
	ProvisionService tenant.ProvisionService
	Router           *router.Router
}

func Initialize(cfg *config.Config, logger *slog.Logger) (*App, error) {
	// 1. Create data directories
	mainDBPath := filepath.Join(cfg.DataDir, "main")
	if err := os.MkdirAll(mainDBPath, 0755); err != nil {
		return nil, fmt.Errorf("create main db path: %w", err)
	}

	// 2. Open main database
	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(model.Tenant{})

	mainDB, err := masterkeeper.Open(mainDBPath, opts)
	if err != nil {
		return nil, fmt.Errorf("open main database: %w", err)
	}

	// 3. Initialize platform repositories and services
	tenantRepo, err := repository.NewTenantRepository(mainDB)
	if err != nil {
		mainDB.Close()
		return nil, fmt.Errorf("init tenant repo: %w", err)
	}

	dbManager := tenant.NewTenantDBManager(cfg, mainDB, tenantRepo)
	provisionSvc := tenant.NewProvisionService(cfg, mainDB, tenantRepo, dbManager, logger)

	// Reconcile stale provisioning records at startup
	if err := provisionSvc.ReconcileStale(context.Background()); err != nil {
		logger.Error("failed to reconcile stale tenants at startup", "error", err)
	}

	// 4. Seed demo tenant in development mode if configured
	if cfg.Env == "development" && cfg.SeedDemo {
		demoSlug := "lemuels-carinderia"
		var exists bool
		err = mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
			_, found, txErr := tenantRepo.FindBySlug(tx, demoSlug)
			if txErr != nil {
				return txErr
			}
			exists = found
			return nil
		})
		if err != nil {
			mainDB.Close()
			return nil, fmt.Errorf("check demo tenant: %w", err)
		}

		if !exists {
			logger.Info("seeding development demo tenant", "slug", demoSlug)
			_, err = provisionSvc.Provision(context.Background(), "Lemuel's Carinderia", demoSlug, "123 Taft Ave, Manila", "09170000000")
			if err != nil {
				logger.Error("failed to seed demo tenant", "error", err)
			}
		}
	}

	// 5. Initialize template engine
	subTemplates, err := fs.Sub(web.TemplatesFS, "templates")
	if err != nil {
		mainDB.Close()
		return nil, fmt.Errorf("sub templates fs: %w", err)
	}
	pteEngine := pte.NewEngine("", pte.WithFS(subTemplates))
	renderer := render.NewPTEGoAdapter(pteEngine)

	// 6. Setup MasterRouter
	routerConfig := router.DefaultConfig()
	routerConfig.Renderer = renderer
	routerConfig.Logger = logger
	routerConfig.ErrorView = "errors/http"

	// Define custom 404 & 405 handlers
	routerConfig.NotFound = func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_ = renderer.Render(w, "errors/404", nil)
	}
	routerConfig.MethodNotAllowed = func(w http.ResponseWriter, req *http.Request, methods []string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = renderer.Render(w, "errors/405", nil)
	}

	appRouter := router.New(routerConfig)

	// Global Middleware
	appRouter.Use(
		router.RequestID("X-Request-ID"),
		router.AccessLog(logger),
		router.SecurityHeaders(router.DefaultSecurityHeaders()),
	)

	// Sub FS for static files
	subStatic, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		mainDB.Close()
		return nil, fmt.Errorf("sub static fs: %w", err)
	}
	appRouter.Static("/static", subStatic, router.StaticOptions{
		CacheControl: "public, max-age=3600",
	})

	// 7. Initialize business handlers (tenant-specific db wrappers are resolved inside context)
	prodRepo, err := product.NewProductRepository(mainDB) // dummy repo to satisfy compiler typings, actual used is scoped
	if err != nil {
		mainDB.Close()
		return nil, err
	}
	prodSvc := product.NewProductService(prodRepo)
	prodHandler := product.NewProductHandler(prodSvc, prodRepo)

	saleRepo, err := sale.NewSaleRepository(mainDB)
	if err != nil {
		mainDB.Close()
		return nil, err
	}
	saleSvc := sale.NewSaleService(saleRepo, prodRepo)
	saleHandler := sale.NewSaleHandler(saleSvc, saleRepo, prodRepo)

	dashHandler := dashboard.NewDashboardHandler(prodRepo, saleRepo)
	tenantHandler := tenant.NewTenantHandler(dbManager, mainDB, tenantRepo, provisionSvc)

	// 8. Register public routes
	appRouter.MVC("GET", "/", tenantHandler.ShowLanding)
	appRouter.MVC("GET", "/tenants/register", tenantHandler.ShowRegister)
	appRouter.MVC("POST", "/tenants/register", tenantHandler.Register)
	appRouter.MVC("GET", "/offline", func(ctx *router.Context) error {
		return ctx.Respond(http.StatusOK, "pages/offline", nil)
	})

	// PWA manifest & service worker
	appRouter.HandleHTTP("GET", "/manifest.webmanifest", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		data, readErr := fs.ReadFile(subStatic, "manifest.webmanifest")
		if readErr != nil {
			http.Error(w, "Not found", 404)
			return
		}
		_, _ = w.Write(data)
	}))

	appRouter.HandleHTTP("GET", "/sw.js", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		data, readErr := fs.ReadFile(subStatic, "sw.js")
		if readErr != nil {
			http.Error(w, "Not found", 404)
			return
		}
		_, _ = w.Write(data)
	}))

	// 9. Register Tenant App Route Group
	appGroup := appRouter.Group("/app/{tenantSlug}", tenant.ResolverMiddleware(dbManager))

	appGroup.MVC("GET", "/dashboard", dashHandler.ShowDashboard)
	
	appGroup.MVC("GET", "/products", prodHandler.List)
	appGroup.MVC("GET", "/products/new", prodHandler.New)
	appGroup.MVC("POST", "/products", prodHandler.Create)
	appGroup.MVC("GET", "/products/{productID}/edit", prodHandler.Edit)
	appGroup.MVC("PATCH", "/products/{productID}", prodHandler.Update)
	appGroup.MVC("DELETE", "/products/{productID}", prodHandler.Archive)
	appGroup.MVC("PATCH", "/products/{productID}/availability", prodHandler.ToggleAvailability)

	appGroup.MVC("GET", "/pos", saleHandler.ShowPOS)
	appGroup.MVC("POST", "/sales", saleHandler.Create)
	appGroup.MVC("GET", "/sales", saleHandler.List)
	appGroup.MVC("GET", "/sales/{saleID}", saleHandler.ViewReceipt)
	appGroup.MVC("PATCH", "/sales/{saleID}/void", saleHandler.Void)

	appGroup.MVC("GET", "/settings", tenantHandler.ShowSettings)
	appGroup.MVC("POST", "/settings", tenantHandler.UpdateSettings)

	return &App{
		Cfg:              cfg,
		Logger:           logger,
		MainDB:           mainDB,
		TenantManager:    dbManager,
		ProvisionService: provisionSvc,
		Router:           appRouter,
	}, nil
}

func (a *App) Close() error {
	var errs []error
	if err := a.TenantManager.Close(); err != nil {
		errs = append(errs, err)
	}
	if err := a.MainDB.Close(); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.New("errors closing application resources")
	}
	return nil
}
