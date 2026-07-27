package sale

import (
	"encoding/json"
	"net/http"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/render"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/master-router/router"
)

type SaleHandler struct {
	service     SaleService
	repo        SaleRepository
	productRepo product.ProductRepository
}

func NewSaleHandler(service SaleService, repo SaleRepository, productRepo product.ProductRepository) *SaleHandler {
	return &SaleHandler{
		service:     service,
		repo:        repo,
		productRepo: productRepo,
	}
}

func (h *SaleHandler) ShowPOS(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	products, err := h.productRepo.Search(nil, product.ProductSearchQuery{})
	if err != nil {
		return httperror.New(err)
	}

	var available []product.Product
	for _, p := range products {
		if p.IsAvailable && !p.IsArchived {
			available = append(available, p)
		}
	}

	productsBytes, err := json.Marshal(available)
	if err != nil {
		return httperror.New(err)
	}

	data := map[string]any{
		"Tenant":       tc.Tenant,
		"Profile":      tc.Profile,
		"ProductsJson": string(productsBytes),
		"activePage":   "pos",
	}

	return ctx.Respond(http.StatusOK, "pages/pos", data)
}

func (h *SaleHandler) Create(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	var req struct {
		CartJSON         string `form:"cart_json"`
		DiscountPeso     string `form:"discount_peso"`
		PaymentMethod    string `form:"payment_method"`
		CashReceivedPeso string `form:"cash_received_peso"`
		Notes            string `form:"notes"`
	}

	if err := ctx.Bind(&req); err != nil {
		return httperror.New(err)
	}

	dto := CreateSaleDTO{
		CartJSON:         req.CartJSON,
		DiscountPeso:     req.DiscountPeso,
		PaymentMethod:    req.PaymentMethod,
		CashReceivedPeso: req.CashReceivedPeso,
		Notes:            req.Notes,
	}

	sale, err := h.service.Create(ctx.Request.Context(), tc.DB, dto)
	if err != nil {
		return httperror.New(err)
	}

	return ctx.Redirect(http.StatusSeeOther, "/app/"+tc.Tenant.Slug+"/sales/"+sale.ID)
}

func (h *SaleHandler) List(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	q := ctx.Query("q")
	pm := ctx.Query("payment_method")
	status := ctx.Query("status")
	date := ctx.Query("date")

	sales, err := h.repo.List(nil, SaleFilter{
		Query:         q,
		PaymentMethod: pm,
		Status:        status,
		Date:          date,
	})
	if err != nil {
		return httperror.New(err)
	}

	data := map[string]any{
		"Tenant":                 tc.Tenant,
		"Profile":                tc.Profile,
		"Sales":                  sales,
		"Query":                  q,
		"SelectedPaymentMethod":  pm,
		"SelectedStatus":         status,
		"SelectedDate":           date,
		"activePage":             "sales",
	}

	if ctx.IsHTMX() {
		adapter, ok := ctx.Renderer.(*render.PTEGoAdapter)
		if ok {
			return adapter.RenderFragment(ctx.Writer, "pages/sales", "sales-rows", data)
		}
	}

	return ctx.Respond(http.StatusOK, "pages/sales", data)
}

func (h *SaleHandler) ViewReceipt(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	saleID := ctx.Param("saleID")
	sale, found, err := h.repo.FindByID(nil, saleID)
	if err != nil {
		return httperror.New(err)
	}
	if !found {
		return httperror.New(httperror.ErrSaleNotFound)
	}

	items, err := h.repo.FindItemsBySaleID(nil, saleID)
	if err != nil {
		return httperror.New(err)
	}

	data := map[string]any{
		"Tenant":     tc.Tenant,
		"Profile":    tc.Profile,
		"Sale":       sale,
		"SaleItems":  items,
		"activePage": "sales",
	}

	return ctx.Respond(http.StatusOK, "pages/receipt", data)
}

func (h *SaleHandler) Void(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	saleID := ctx.Param("saleID")
	err := h.service.Void(ctx.Request.Context(), tc.DB, saleID)
	if err != nil {
		return httperror.New(err)
	}

	ctx.HXLocation("/app/" + tc.Tenant.Slug + "/sales/" + saleID)
	return ctx.NoContent(http.StatusNoContent)
}
