package auth

import (
	"context"
	"testing"
)

func TestAuth_HasAdminAccess(t *testing.T) {
	tests := []struct {
		name   string
		auth   *Auth
		expect bool
	}{
		{
			name: "admin access",
			auth: &Auth{UserID: 1, TenantID: 1, Access: AccessPlatformAdmin},
			expect: true,
		},
		{
			name: "user access",
			auth: &Auth{UserID: 2, TenantID: 1, Access: AccessUser},
			expect: false,
		},
		{
			name: "empty access",
			auth: &Auth{UserID: 3, TenantID: 1, Access: ""},
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.auth.HasAdminAccess()
			if result != tt.expect {
				t.Errorf("HasAdminAccess() = %v, want %v", result, tt.expect)
			}
		})
	}
}

func TestAuth_IsTenantMember(t *testing.T) {
	auth := &Auth{UserID: 1, TenantID: 100, Access: "user"}

	tests := []struct {
		name     string
		tenantID int64
		expect   bool
	}{
		{
			name:     "same tenant",
			tenantID: 100,
			expect:   true,
		},
		{
			name:     "different tenant",
			tenantID: 200,
			expect:   false,
		},
		{
			name:     "zero tenant",
			tenantID: 0,
			expect:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auth.IsTenantMember(tt.tenantID)
			if result != tt.expect {
				t.Errorf("IsTenantMember(%d) = %v, want %v", tt.tenantID, result, tt.expect)
			}
		})
	}
}

func TestContext(t *testing.T) {
	ctx := context.Background()
	auth := &Auth{UserID: 1, TenantID: 100, Access: "admin"}

	// Test NewContext
	ctx = NewContext(ctx, auth)

	// Test FromContext
	retrieved, ok := FromContext(ctx)
	if !ok {
		t.Fatal("Failed to retrieve auth from context")
	}
	if retrieved.UserID != auth.UserID {
		t.Errorf("UserID = %d, want %d", retrieved.UserID, auth.UserID)
	}
	if retrieved.TenantID != auth.TenantID {
		t.Errorf("TenantID = %d, want %d", retrieved.TenantID, auth.TenantID)
	}

	// Test GetTenantID
	tenantID := GetTenantID(ctx)
	if tenantID != auth.TenantID {
		t.Errorf("GetTenantID() = %d, want %d", tenantID, auth.TenantID)
	}

	// Test GetUserID
	userID := GetUserID(ctx)
	if userID != auth.UserID {
		t.Errorf("GetUserID() = %d, want %d", userID, auth.UserID)
	}
}

func TestGetTenantID_NoAuth(t *testing.T) {
	ctx := context.Background()
	tenantID := GetTenantID(ctx)
	if tenantID != 0 {
		t.Errorf("GetTenantID() = %d, want 0", tenantID)
	}
}

func TestGetUserID_NoAuth(t *testing.T) {
	ctx := context.Background()
	userID := GetUserID(ctx)
	if userID != 0 {
		t.Errorf("GetUserID() = %d, want 0", userID)
	}
}