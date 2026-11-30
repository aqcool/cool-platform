package middleware

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
)

// mockTenantResolver is a mock implementation of TenantResolver for testing.
type mockTenantResolver struct {
	tenants map[int64]*TenantInfo
	slugs   map[string]int64
}

func newMockTenantResolver() *mockTenantResolver {
	return &mockTenantResolver{
		tenants: make(map[int64]*TenantInfo),
		slugs:   make(map[string]int64),
	}
}

func (m *mockTenantResolver) ResolveBySlug(ctx context.Context, slug string) (tenantID int64, status int, err error) {
	if id, ok := m.slugs[slug]; ok {
		if tenant, exists := m.tenants[id]; exists {
			return tenant.ID, tenant.Status, nil
		}
	}
	return 0, 0, errors.New(404, "TENANT_NOT_FOUND", "tenant not found")
}

func (m *mockTenantResolver) GetTenant(ctx context.Context, tenantID int64) (*TenantInfo, error) {
	if tenant, ok := m.tenants[tenantID]; ok {
		return tenant, nil
	}
	return nil, errors.New(404, "TENANT_NOT_FOUND", "tenant not found")
}

func TestTenantMiddleware_FromJWT(t *testing.T) {
	resolver := newMockTenantResolver()
	resolver.tenants[100] = &TenantInfo{ID: 100, Slug: "test", Status: 1}
	resolver.slugs["test"] = 100

	middleware := TenantMiddleware(resolver, "")

	// Create context with auth
	authCtx := auth.NewContext(context.Background(), &auth.Auth{
		UserID:   1,
		TenantID: 100,
		Access:   "user",
	})

	// Test handler
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		tenantID := GetTenantIDFromContext(ctx)
		if tenantID != 100 {
			t.Errorf("Expected tenant ID 100, got %d", tenantID)
		}
		return "success", nil
	}

	// Execute middleware
	result, err := middleware(handler)(authCtx, nil)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "success" {
		t.Errorf("Expected 'success', got %v", result)
	}
}

func TestTenantMiddleware_TenantSuspended(t *testing.T) {
	resolver := newMockTenantResolver()
	resolver.tenants[100] = &TenantInfo{ID: 100, Slug: "test", Status: 2} // Suspended
	resolver.slugs["test"] = 100

	middleware := TenantMiddleware(resolver, "")

	// Create context with auth
	authCtx := auth.NewContext(context.Background(), &auth.Auth{
		UserID:   1,
		TenantID: 100,
		Access:   "user",
	})

	// Test handler
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	// Execute middleware
	_, err := middleware(handler)(authCtx, nil)
	if err == nil {
		t.Error("Expected error for suspended tenant")
	}
	if !errors.Is(err, ErrTenantSuspended) {
		t.Errorf("Expected ErrTenantSuspended, got %v", err)
	}
}

func TestTenantMiddleware_NoTenant(t *testing.T) {
	resolver := newMockTenantResolver()
	middleware := TenantMiddleware(resolver, "")

	// Create context without auth
	ctx := context.Background()

	// Test handler
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	// Execute middleware
	_, err := middleware(handler)(ctx, nil)
	if err == nil {
		t.Error("Expected error for missing tenant")
	}
	if !errors.Is(err, ErrTenantNotFound) {
		t.Errorf("Expected ErrTenantNotFound, got %v", err)
	}
}

func TestWithTenantID(t *testing.T) {
	ctx := context.Background()

	// Test WithTenantID
	ctx = WithTenantID(ctx, 100)

	// Test GetTenantIDFromContext
	tenantID := GetTenantIDFromContext(ctx)
	if tenantID != 100 {
		t.Errorf("Expected tenant ID 100, got %d", tenantID)
	}
}

func TestGetTenantIDFromContext_NoTenant(t *testing.T) {
	ctx := context.Background()
	tenantID := GetTenantIDFromContext(ctx)
	if tenantID != 0 {
		t.Errorf("Expected tenant ID 0, got %d", tenantID)
	}
}
