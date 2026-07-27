package tenant

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/platform/repository"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/master-router/router"
	"github.com/lemadane/masterkeeper"
)

type TenantHandler struct {
	manager          TenantDBManager
	mainDB           *masterkeeper.Database
	tenantRepo       repository.TenantRepository
	provisionService ProvisionService
}

func NewTenantHandler(
	manager TenantDBManager,
	mainDB *masterkeeper.Database,
	tenantRepo repository.TenantRepository,
	provisionService ProvisionService,
) *TenantHandler {
	return &TenantHandler{
		manager:          manager,
		mainDB:           mainDB,
		tenantRepo:       tenantRepo,
		provisionService: provisionService,
	}
}

func (h *TenantHandler) ShowLanding(ctx *router.Context) error {
	return ctx.Respond(http.StatusOK, "pages/landing", nil)
}

func (h *TenantHandler) ShowRegister(ctx *router.Context) error {
	data := map[string]any{
		"Form":   map[string]string{},
		"Fields": map[string]string{},
	}
	return ctx.Respond(http.StatusOK, "pages/register", data)
}

func (h *TenantHandler) Register(ctx *router.Context) error {
	var req struct {
		BusinessName  string `form:"business_name"`
		Slug          string `form:"slug"`
		Address       string `form:"address"`
		ContactNumber string `form:"contact_number"`
	}

	if err := ctx.Bind(&req); err != nil {
		return httperror.New(err)
	}

	req.BusinessName = strings.TrimSpace(req.BusinessName)
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))

	// Pre-validation mapping to match registration form fields
	fields := make(map[string]string)
	if req.BusinessName == "" {
		fields["business_name"] = "Business name is required."
	}
	if len(req.Slug) < 3 || len(req.Slug) > 50 {
		fields["slug"] = "Slug must be between 3 and 50 characters."
	} else if !slugRegex.MatchString(req.Slug) {
		fields["slug"] = "Slug can only contain lowercase letters, numbers, and single hyphens."
	}

	if len(fields) > 0 {
		data := map[string]any{
			"Form": map[string]string{
				"business_name":  req.BusinessName,
				"slug":           req.Slug,
				"address":        req.Address,
				"contact_number": req.ContactNumber,
			},
			"Fields": fields,
		}
		return ctx.Respond(http.StatusUnprocessableEntity, "pages/register", data)
	}

	// Call provisioning service
	tenantRec, err := h.provisionService.Provision(ctx.Request.Context(), req.BusinessName, req.Slug, req.Address, req.ContactNumber)
	if err != nil {
		var httpErr *router.HTTPError
		if errors.As(err, &httpErr) {
			if httpErr.Status == http.StatusConflict || httpErr.Status == http.StatusUnprocessableEntity {
				data := map[string]any{
					"Form": map[string]string{
						"business_name":  req.BusinessName,
						"slug":           req.Slug,
						"address":        req.Address,
						"contact_number": req.ContactNumber,
					},
					"Fields":  map[string]string{"slug": "This business address slug is already taken."},
					"Message": httpErr.Message,
				}
				return ctx.Respond(httpErr.Status, "pages/register", data)
			}
		}

		data := map[string]any{
			"Message": err.Error(),
		}
		return ctx.Respond(http.StatusInternalServerError, "pages/provision_error", data)
	}

	// Redirect to dashboard
	return ctx.Redirect(http.StatusSeeOther, "/app/"+tenantRec.Slug+"/dashboard")
}

func (h *TenantHandler) ShowSettings(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	data := map[string]any{
		"Tenant":     tc.Tenant,
		"Profile":    tc.Profile,
		"activePage": "settings",
	}

	return ctx.Respond(http.StatusOK, "pages/settings", data)
}

func (h *TenantHandler) UpdateSettings(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	var req struct {
		BusinessName   string `form:"business_name"`
		ContactNumber  string `form:"contact_number"`
		Address        string `form:"address"`
		ReceiptMessage string `form:"receipt_message"`
	}

	if err := ctx.Bind(&req); err != nil {
		return httperror.New(err)
	}

	req.BusinessName = strings.TrimSpace(req.BusinessName)
	if req.BusinessName == "" {
		data := map[string]any{
			"Tenant":       tc.Tenant,
			"Profile":      tc.Profile,
			"ErrorMessage": "Business Name is required.",
			"activePage":   "settings",
		}
		return ctx.Respond(http.StatusUnprocessableEntity, "pages/settings", data)
	}

	// 1. Update main database Tenant.BusinessName
	err := h.mainDB.Transaction(func(tx *masterkeeper.Transaction) error {
		curr, found, txErr := h.tenantRepo.FindByID(tx, tc.Tenant.ID)
		if txErr != nil {
			return txErr
		}
		if !found {
			return httperror.ErrTenantNotFound
		}
		curr.BusinessName = req.BusinessName
		curr.UpdatedAt = time.Now()
		return h.tenantRepo.Update(tx, curr)
	})
	if err != nil {
		return httperror.New(err)
	}

	// 2. Update tenant database TenantProfile
	profileTable, err := masterkeeper.GetTable[string, tenantcontext.TenantProfile](tc.DB, "profiles")
	if err != nil {
		return httperror.New(err)
	}

	err = tc.DB.Transaction(func(tx *masterkeeper.Transaction) error {
		profile, found, txErr := profileTable.FindByID(tx, tenantcontext.ProfileID)
		if txErr != nil {
			return txErr
		}

		if !found {
			profile = tenantcontext.TenantProfile{
				ID:             tenantcontext.ProfileID,
				BusinessName:   req.BusinessName,
				ContactNumber:  req.ContactNumber,
				Address:        req.Address,
				ReceiptMessage: req.ReceiptMessage,
				CurrencyCode:   "PHP",
				TimeZone:       "Asia/Manila",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}
			return profileTable.Insert(tx, profile)
		}

		profile.BusinessName = req.BusinessName
		profile.ContactNumber = req.ContactNumber
		profile.Address = req.Address
		profile.ReceiptMessage = req.ReceiptMessage
		profile.UpdatedAt = time.Now()
		return profileTable.Update(tx, profile)
	})
	if err != nil {
		return httperror.New(err)
	}

	// Reload settings and show success
	tc.Profile.BusinessName = req.BusinessName
	tc.Profile.ContactNumber = req.ContactNumber
	tc.Profile.Address = req.Address
	tc.Profile.ReceiptMessage = req.ReceiptMessage

	data := map[string]any{
		"Tenant":         tc.Tenant,
		"Profile":        tc.Profile,
		"SuccessMessage": "Configuration updated successfully!",
		"activePage":     "settings",
	}

	return ctx.Respond(http.StatusOK, "pages/settings", data)
}
