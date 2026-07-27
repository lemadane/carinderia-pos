package tenant

import (
	"net/http"

	"github.com/lemadane/carinderia.pos/internal/tenantcontext"
	"github.com/lemadane/master-router/router"
)

// ResolverMiddleware returns a middleware that resolves the tenant context from the "tenantSlug" URL parameter.
func ResolverMiddleware(manager TenantDBManager) router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			slug := r.PathValue("tenantSlug")
			if slug == "" {
				http.Error(w, "Missing tenant slug", http.StatusBadRequest)
				return
			}

			tc, err := manager.ResolveBySlug(r.Context(), slug)
			if err != nil {
				status := http.StatusInternalServerError
				msg := err.Error()

				if err.Error() == "tenant not found" {
					status = http.StatusNotFound
					msg = "Carinderia not found"
				} else if err.Error() == "tenant unavailable" {
					status = http.StatusForbidden
					msg = "This carinderia POS is currently suspended"
				}

				http.Error(w, msg, status)
				return
			}

			// Inject tenant context into request context using tenantcontext package
			ctx := tenantcontext.WithContext(r.Context(), tc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
