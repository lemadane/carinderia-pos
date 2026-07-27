package dashboard

import (
	"net/http"
	"time"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/money"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/carinderia.pos/internal/sale"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/master-router/router"
)

type DashboardHandler struct {
	productRepo product.ProductRepository
	saleRepo    sale.SaleRepository
}

func NewDashboardHandler(productRepo product.ProductRepository, saleRepo sale.SaleRepository) *DashboardHandler {
	return &DashboardHandler{
		productRepo: productRepo,
		saleRepo:    saleRepo,
	}
}

type RecentSaleViewModel struct {
	ID             string
	ReceiptNumber  string
	ItemCount      int
	PaymentMethod  string
	TimeFormatted  string
	TotalFormatted string
}

func (h *DashboardHandler) ShowDashboard(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	loc, err := time.LoadLocation(tc.Profile.TimeZone)
	if err != nil {
		loc = time.FixedZone("PST", 8*3600)
	}

	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	allSales, err := h.saleRepo.List(nil, sale.SaleFilter{})
	if err != nil {
		return httperror.New(err)
	}

	var todaySalesCentavos int64
	var todayCount int
	var recentViewModels []RecentSaleViewModel

	for _, s := range allSales {
		sLocal := s.CreatedAt.In(loc)

		if sLocal.After(todayStart) || sLocal.Equal(todayStart) {
			if s.Status == sale.StatusCompleted {
				todaySalesCentavos += s.TotalCentavos
				todayCount++
			}
		}

		if len(recentViewModels) < 5 && s.Status == sale.StatusCompleted {
			recentViewModels = append(recentViewModels, RecentSaleViewModel{
				ID:             s.ID,
				ReceiptNumber:  s.ReceiptNumber,
				ItemCount:      s.ItemCount,
				PaymentMethod:  s.PaymentMethod,
				TimeFormatted:  s.CreatedAt.In(loc).Format("Jan 02, 03:04 PM"),
				TotalFormatted: money.CentavosToPesoString(s.TotalCentavos),
			})
		}
	}

	allProducts, err := h.productRepo.Search(nil, product.ProductSearchQuery{})
	if err != nil {
		return httperror.New(err)
	}

	var availableProductCount int
	for _, p := range allProducts {
		if p.IsAvailable && !p.IsArchived {
			availableProductCount++
		}
	}

	data := map[string]any{
		"Tenant":                tc.Tenant,
		"Profile":               tc.Profile,
		"TodaySalesFormatted":   money.CentavosToPesoString(todaySalesCentavos),
		"TodayCount":            todayCount,
		"AvailableProductCount": availableProductCount,
		"RecentSales":           recentViewModels,
		"activePage":            "dashboard",
	}

	return ctx.Respond(http.StatusOK, "pages/dashboard", data)
}
