package authz

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	httpm "github.com/go-kratos/kratos/v2/transport/http"
)

var (
	// ErrPermissionDenied indicates insufficient permissions.
	ErrPermissionDenied = errors.Forbidden("PERMISSION_DENIED", "insufficient permissions")
)

// writeJSONError writes a Kratos-compatible JSON error response.
func writeJSONError(w http.ResponseWriter, err *errors.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(err.Code))
	json.NewEncoder(w).Encode(err)
}

// Middleware creates an authorization middleware for HTTP servers.
// Checks if the authenticated user has permission to access the requested resource.
func Middleware(client *Client) httpm.FilterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip permission checking for whitelisted paths
			if auth.IsCORSPreflight(r) || auth.IsAuthzExemptPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			// Skip non-API paths
			if !strings.HasPrefix(r.URL.Path, "/v1/") {
				next.ServeHTTP(w, r)
				return
			}

			// Get auth info from context
			a, ok := auth.FromContext(r.Context())
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			// Admin users bypass permission checks
			if a.HasAdminAccess() {
				next.ServeHTTP(w, r)
				return
			}

			// Build action from HTTP method + path
			action := buildAction(r.Method, r.URL.Path)

			// Check permission via OpenFGA
			allowed, err := client.CheckActionPermission(r.Context(), a.UserID, action)
			if err != nil {
				// On error, allow access (fail-open for availability)
				// In production, you might want fail-closed instead
				next.ServeHTTP(w, r)
				return
			}

			if !allowed {
				writeJSONError(w, ErrPermissionDenied)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GRPCMiddleware creates an authorization middleware for gRPC servers.
func GRPCMiddleware(client *Client) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			// Get auth info from context
			a, ok := auth.FromContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			// Admin users bypass permission checks
			if a.HasAdminAccess() {
				return handler(ctx, req)
			}

			// Build action from operation
			action := buildActionFromOperation(tr.Operation())

			// Check permission via OpenFGA
			allowed, err := client.CheckActionPermission(ctx, a.UserID, action)
			if err != nil {
				// Fail-open on error
				return handler(ctx, req)
			}

			if !allowed {
				return nil, ErrPermissionDenied
			}

			return handler(ctx, req)
		}
	}
}

// buildAction constructs an action string from HTTP method and path.
// e.g., GET /v1/role/list -> "role:list", POST /v1/role/create -> "role:create"
func buildAction(method, path string) string {
	// Remove /v1/ prefix
	path = strings.TrimPrefix(path, "/v1/")

	// Split into parts
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return method + ":" + path
	}

	// New format: /v1/{entity}/{action}
	// e.g., /v1/role/list -> role:list, /v1/role/update -> role:update
	entity := parts[0]
	action := parts[1]

	return entity + ":" + action
}

// buildActionFromOperation constructs an action string from gRPC operation.
// e.g., /core.v1.RoleService/ListRoles -> "role:list"
func buildActionFromOperation(operation string) string {
	// Remove package prefix
	parts := strings.Split(operation, "/")
	if len(parts) < 2 {
		return operation
	}

	// Extract service and method
	serviceMethod := parts[len(parts)-1]
	serviceParts := strings.Split(serviceMethod, ".")
	if len(serviceParts) < 2 {
		return serviceMethod
	}

	serviceName := strings.ToLower(strings.TrimSuffix(serviceParts[0], "Service"))
	methodName := serviceParts[1]

	// Map gRPC methods to actions (matching HTTP path actions)
	actionMap := map[string]string{
		"List":   "list",
		"Get":    "detail",
		"Create": "create",
		"Update": "update",
		"Delete": "delete",
	}

	action := actionMap[methodName]
	if action == "" {
		action = strings.ToLower(methodName)
	}

	return serviceName + ":" + action
}
