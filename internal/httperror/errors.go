package httperror

import (
	"errors"
	"net/http"

	"github.com/lemadane/master-router/router"
)

var (
	ErrTenantNotFound       = errors.New("tenant not found")
	ErrTenantUnavailable    = errors.New("tenant unavailable")
	ErrProductNotFound      = errors.New("product not found")
	ErrProductUnavailable   = errors.New("product is unavailable for purchase")
	ErrDuplicateTenantSlug  = errors.New("tenant slug already registered")
	ErrDuplicateProductCode = errors.New("product code already exists for this tenant")
	ErrInvalidCart          = errors.New("invalid cart contents")
	ErrInsufficientCash     = errors.New("cash received is less than the transaction total")
	ErrSaleNotFound         = errors.New("sale record not found")
	ErrDatabaseUnavailable  = errors.New("tenant database is currently unavailable")
	ErrProvisioningFailure  = errors.New("failed to provision tenant database")
	ErrConflict             = errors.New("conflict occurred")
	ErrInternalFailure      = errors.New("an internal error occurred")
)

// New wraps a standard error into a *router.HTTPError with an appropriate HTTP status.
func New(err error) error {
	if err == nil {
		return nil
	}

	// If it is already an HTTPError, return it as-is
	var httpErr *router.HTTPError
	if errors.As(err, &httpErr) {
		return err
	}

	status := http.StatusInternalServerError
	message := err.Error()

	switch {
	case errors.Is(err, ErrTenantNotFound):
		status = http.StatusNotFound
		message = "The requested carinderia (tenant) does not exist."
	case errors.Is(err, ErrTenantUnavailable):
		status = http.StatusForbidden
		message = "This tenant is currently suspended or inactive."
	case errors.Is(err, ErrProductNotFound):
		status = http.StatusNotFound
		message = "The requested product could not be found."
	case errors.Is(err, ErrProductUnavailable):
		status = http.StatusBadRequest
		message = "This product is currently unavailable or archived."
	case errors.Is(err, ErrDuplicateTenantSlug):
		status = http.StatusConflict
		message = "This business address slug is already taken. Please try another one."
	case errors.Is(err, ErrDuplicateProductCode):
		status = http.StatusConflict
		message = "A product with this menu code already exists."
	case errors.Is(err, ErrInvalidCart):
		status = http.StatusBadRequest
		message = "The shopping cart must contain at least one item, and all quantities must be positive."
	case errors.Is(err, ErrInsufficientCash):
		status = http.StatusBadRequest
		message = "Payment failed: Cash received is less than the total sale amount."
	case errors.Is(err, ErrSaleNotFound):
		status = http.StatusNotFound
		message = "The requested receipt or sale record could not be found."
	case errors.Is(err, ErrDatabaseUnavailable):
		status = http.StatusServiceUnavailable
		message = "Tenant database is currently offline. Please try again later."
	case errors.Is(err, ErrProvisioningFailure):
		status = http.StatusInternalServerError
		message = "Tenant provisioning failed. System is unable to initialize a database."
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, ErrInternalFailure):
		status = http.StatusInternalServerError
		message = "An unexpected server error occurred."
	}

	return router.NewHTTPError(status, message, err)
}

// NewValidation creates a validation error containing field-specific issues.
func NewValidation(fields map[string]string) error {
	return &router.HTTPError{
		Status:  http.StatusUnprocessableEntity,
		Message: "Please correct the highlighted errors.",
		Fields:  fields,
	}
}
