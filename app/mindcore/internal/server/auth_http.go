package server

import (
	"net/http"
	"strconv"

	"github.com/aqcool/cool-platform/pkg/auth"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

// withHeaderAuth wraps raw net/http handlers so they receive the same auth context
// as proto routes (Gateway injects X-User-ID / X-Tenant-ID).
func withHeaderAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if userID, err := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64); err == nil && userID > 0 {
			var tenantID int64
			if t, err := strconv.ParseInt(r.Header.Get("X-Tenant-ID"), 10, 64); err == nil {
				tenantID = t
			}
			ctx = auth.NewContext(ctx, &auth.Auth{
				UserID:   userID,
				TenantID: tenantID,
				Access:   auth.Access(r.Header.Get("X-User-Access")),
			})
			if tenantID > 0 {
				ctx = pkgMiddleware.WithTenantID(ctx, tenantID)
			}
		}
		next(w, r.WithContext(ctx))
	}
}
