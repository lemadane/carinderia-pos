package tenantcontext

import (
	"context"
	"time"

	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/masterkeeper"
)

const ProfileID = "tenant-profile"

type TenantProfile struct {
	ID             string `keeper:"id"`
	BusinessName   string
	Address        string
	ContactNumber  string
	CurrencyCode   string
	TimeZone       string
	ReceiptMessage string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type TenantContext struct {
	Tenant  model.Tenant
	DB      *masterkeeper.Database
	Profile TenantProfile
}

type contextKey string

const tenantContextKey contextKey = "carinderia-tenant-context"

// FromContext extracts the TenantContext from a request context.
func FromContext(ctx context.Context) (*TenantContext, bool) {
	tc, ok := ctx.Value(tenantContextKey).(*TenantContext)
	return tc, ok
}

// WithContext inserts the TenantContext into a parent context.
func WithContext(parent context.Context, tc *TenantContext) context.Context {
	return context.WithValue(parent, tenantContextKey, tc)
}
