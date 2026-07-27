package product

import (
	"errors"
	"net/http"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/render"
	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/master-router/router"
)

type ProductHandler struct {
	service ProductService
	repo    ProductRepository
}

func NewProductHandler(service ProductService, repo ProductRepository) *ProductHandler {
	return &ProductHandler{
		service: service,
		repo:    repo,
	}
}

func (h *ProductHandler) List(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	q := ctx.Query("q")
	category := ctx.Query("category")

	products, err := h.repo.Search(nil, ProductSearchQuery{Query: q, Category: category})
	if err != nil {
		return httperror.New(err)
	}

	// Fetch categories
	allProducts, err := h.repo.Search(nil, ProductSearchQuery{})
	if err != nil {
		return httperror.New(err)
	}

	categoriesSet := make(map[string]struct{})
	for _, p := range allProducts {
		if p.Category != "" {
			categoriesSet[p.Category] = struct{}{}
		}
	}
	var categories []string
	for cat := range categoriesSet {
		categories = append(categories, cat)
	}

	data := map[string]any{
		"Tenant":           tc.Tenant,
		"Profile":          tc.Profile,
		"Products":         products,
		"Categories":       categories,
		"SelectedCategory": category,
		"Query":            q,
		"activePage":       "products",
	}

	if ctx.IsHTMX() {
		adapter, ok := ctx.Renderer.(*render.PTEGoAdapter)
		if ok {
			return adapter.RenderFragment(ctx.Writer, "pages/products", "product-rows", data)
		}
	}

	return ctx.Respond(http.StatusOK, "pages/products", data)
}

func (h *ProductHandler) New(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	data := map[string]any{
		"Tenant":     tc.Tenant,
		"Profile":    tc.Profile,
		"Form":       map[string]string{},
		"Fields":     map[string]string{},
		"activePage": "products",
	}
	return ctx.Respond(http.StatusOK, "pages/product_new", data)
}

func (h *ProductHandler) Create(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	var req struct {
		Code        string `form:"code"`
		Name        string `form:"name"`
		Category    string `form:"category"`
		Description string `form:"description"`
		Price       string `form:"price"`
		IsAvailable string `form:"is_available"`
	}

	if err := ctx.Bind(&req); err != nil {
		return httperror.New(err)
	}

	dto := ProductDTO{
		Code:        req.Code,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		PriceRaw:    req.Price,
		IsAvailable: req.IsAvailable == "true",
	}

	_, err := h.service.Create(ctx.Request.Context(), tc.DB, dto)
	if err != nil {
		var httpErr *router.HTTPError
		if errors.As(err, &httpErr) && httpErr.Status == http.StatusUnprocessableEntity {
			data := map[string]any{
				"Tenant":     tc.Tenant,
				"Profile":    tc.Profile,
				"Form":       dtoToMap(dto),
				"Fields":     httpErr.Fields,
				"Message":    httpErr.Message,
				"activePage": "products",
			}
			return ctx.Respond(http.StatusUnprocessableEntity, "pages/product_new", data)
		}
		data := map[string]any{
			"Tenant":     tc.Tenant,
			"Profile":    tc.Profile,
			"Form":       dtoToMap(dto),
			"Fields":     map[string]string{},
			"Message":    err.Error(),
			"activePage": "products",
		}
		return ctx.Respond(http.StatusConflict, "pages/product_new", data)
	}

	return ctx.Redirect(http.StatusSeeOther, "/app/"+tc.Tenant.Slug+"/products")
}

func (h *ProductHandler) Edit(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	productID := ctx.Param("productID")
	p, found, err := h.repo.FindByID(nil, productID)
	if err != nil {
		return httperror.New(err)
	}
	if !found || p.IsArchived {
		return httperror.New(httperror.ErrProductNotFound)
	}

	data := map[string]any{
		"Tenant":     tc.Tenant,
		"Profile":    tc.Profile,
		"Product":    p,
		"Form":       productToMap(p),
		"Fields":     map[string]string{},
		"activePage": "products",
	}
	return ctx.Respond(http.StatusOK, "pages/product_edit", data)
}

func (h *ProductHandler) Update(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	productID := ctx.Param("productID")

	var req struct {
		Code        string `form:"code"`
		Name        string `form:"name"`
		Category    string `form:"category"`
		Description string `form:"description"`
		Price       string `form:"price"`
		IsAvailable string `form:"is_available"`
	}

	if err := ctx.Bind(&req); err != nil {
		return httperror.New(err)
	}

	dto := ProductDTO{
		Code:        req.Code,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		PriceRaw:    req.Price,
		IsAvailable: req.IsAvailable == "true",
	}

	_, err := h.service.Update(ctx.Request.Context(), tc.DB, productID, dto)
	if err != nil {
		var httpErr *router.HTTPError
		if errors.As(err, &httpErr) && httpErr.Status == http.StatusUnprocessableEntity {
			data := map[string]any{
				"Tenant":     tc.Tenant,
				"Profile":    tc.Profile,
				"Product":    Product{ID: productID},
				"Form":       dtoToMap(dto),
				"Fields":     httpErr.Fields,
				"Message":    httpErr.Message,
				"activePage": "products",
			}
			ctx.Writer.WriteHeader(http.StatusUnprocessableEntity)
			adapter, ok := ctx.Renderer.(*render.PTEGoAdapter)
			if ok {
				return adapter.RenderFragment(ctx.Writer, "pages/product_edit", "edit-form-box", data)
			}
			return ctx.Respond(http.StatusUnprocessableEntity, "pages/product_edit", data)
		}

		data := map[string]any{
			"Tenant":     tc.Tenant,
			"Profile":    tc.Profile,
			"Product":    Product{ID: productID},
			"Form":       dtoToMap(dto),
			"Fields":     map[string]string{},
			"Message":    err.Error(),
			"activePage": "products",
		}
		ctx.Writer.WriteHeader(http.StatusConflict)
		adapter, ok := ctx.Renderer.(*render.PTEGoAdapter)
		if ok {
			return adapter.RenderFragment(ctx.Writer, "pages/product_edit", "edit-form-box", data)
		}
		return ctx.Respond(http.StatusConflict, "pages/product_edit", data)
	}

	ctx.HXLocation("/app/" + tc.Tenant.Slug + "/products")
	return ctx.NoContent(http.StatusNoContent)
}

func (h *ProductHandler) ToggleAvailability(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	productID := ctx.Param("productID")
	p, err := h.service.ToggleAvailability(ctx.Request.Context(), tc.DB, productID)
	if err != nil {
		return httperror.New(err)
	}

	data := map[string]any{
		"Tenant":  tc.Tenant,
		"Profile": tc.Profile,
		"p":       p,
	}

	data["Products"] = []Product{p}
	adapter, ok := ctx.Renderer.(*render.PTEGoAdapter)
	if ok {
		return adapter.RenderFragment(ctx.Writer, "pages/products", "product-rows", data)
	}

	return ctx.Respond(http.StatusOK, "pages/products", data)
}

func (h *ProductHandler) Archive(ctx *router.Context) error {
	tc, ok := tenantcontext.FromContext(ctx.Request.Context())
	if !ok {
		return httperror.New(httperror.ErrTenantNotFound)
	}

	productID := ctx.Param("productID")
	err := h.service.Archive(ctx.Request.Context(), tc.DB, productID)
	if err != nil {
		return httperror.New(err)
	}

	return ctx.NoContent(http.StatusOK)
}

func dtoToMap(dto ProductDTO) map[string]string {
	return map[string]string{
		"code":         dto.Code,
		"name":         dto.Name,
		"category":     dto.Category,
		"description":  dto.Description,
		"price":        dto.PriceRaw,
		"is_available": formatBool(dto.IsAvailable),
	}
}

func productToMap(p Product) map[string]string {
	return map[string]string{
		"code":         p.Code,
		"name":         p.Name,
		"category":     p.Category,
		"description":  p.Description,
		"price":        p.PriceFormattedRaw(),
		"is_available": formatBool(p.IsAvailable),
	}
}

func formatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
