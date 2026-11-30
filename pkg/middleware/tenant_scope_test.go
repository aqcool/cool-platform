package middleware

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/pkg/authn"
)

func TestTenantScopeID(t *testing.T) {
	// 1. 优先取已认证 Claims 的 TenantID
	ctx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "10",
		UserID:      10,
		TenantID:    7,
	})
	ctx = WithTenantID(ctx, 99) // 不应覆盖 Claims 中的租户
	if id, ok := TenantScopeID(ctx); !ok || id != 7 {
		t.Fatalf("expected tenantID 7 from claims, got id=%d ok=%v", id, ok)
	}

	// 2. SkipTenantScope 显式跳过
	if id, ok := TenantScopeID(SkipTenantScope(ctx)); ok || id != 0 {
		t.Fatalf("expected skipped scope, got id=%d ok=%v", id, ok)
	}

	// 3. 无 Claims 时回退 context TenantID
	plainCtx := WithTenantID(context.Background(), 12)
	if id, ok := TenantScopeID(plainCtx); !ok || id != 12 {
		t.Fatalf("expected fallback tenantID 12, got id=%d ok=%v", id, ok)
	}

	// 4. 空上下文不施加租户条件
	if id, ok := TenantScopeID(context.Background()); ok || id != 0 {
		t.Fatalf("expected no tenant scope on empty ctx, got id=%d ok=%v", id, ok)
	}
}
