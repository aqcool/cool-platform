package authn

import (
	"testing"
	"time"
)

func TestInitDefaultInternalTokenCodecRequiresSecret(t *testing.T) {
	t.Setenv(InternalSecretEnv, "")
	t.Setenv("INTERNAL_JWT_SECRET", "")
	if err := InitDefaultInternalTokenCodec(); err == nil {
		t.Fatal("expected error when internal JWT secret is not configured")
	}
}

func TestInternalTokenSignAndVerify(t *testing.T) {
	codec, err := NewInternalTokenCodec("super-secret-internal-key-for-test-only", time.Minute)
	if err != nil {
		t.Fatalf("NewInternalTokenCodec failed: %v", err)
	}

	input := Claims{
		SubjectType: SubjectUser,
		SubjectID:   "42",
		UserID:      42,
		TenantID:    7,
		IsSuper:     true,
		Scopes:      []string{"mindcore:agent:run"},
		TokenID:     "jti-123",
		ExpiresAt:   time.Now().Add(time.Hour).Truncate(time.Second),
	}

	token, err := codec.Sign(input)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	got, err := codec.Verify(token)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if got.UserID != input.UserID || got.TenantID != input.TenantID || !got.IsSuper || got.TokenID != input.TokenID {
		t.Fatalf("unexpected verified claims: %+v", got)
	}
	if !got.HasScope("mindcore:agent:run") {
		t.Fatalf("expected scope preserved, got %v", got.Scopes)
	}

	// 验证不同密钥必须验签失败（内外密钥隔离）
	otherCodec, _ := NewInternalTokenCodec("another-different-secret-key-value", time.Minute)
	if _, err := otherCodec.Verify(token); err == nil {
		t.Fatal("expected Verify with wrong secret to fail")
	}
}

func TestInternalTokenServiceSubjectAllowsZeroTenant(t *testing.T) {
	codec, err := NewInternalTokenCodec("super-secret-internal-key-for-test-only", time.Minute)
	if err != nil {
		t.Fatalf("NewInternalTokenCodec failed: %v", err)
	}

	token, err := codec.SignService("gateway", 0, "core:apikey:validate")
	if err != nil {
		t.Fatalf("SignService failed: %v", err)
	}

	got, err := codec.Verify(token)
	if err != nil {
		t.Fatalf("Verify service token failed: %v", err)
	}
	if got.SubjectType != SubjectService || got.SubjectID != "gateway" || got.TenantID != 0 {
		t.Fatalf("unexpected service claims: %+v", got)
	}
	if !got.HasScope("core:apikey:validate") {
		t.Fatalf("expected service scope preserved, got %v", got.Scopes)
	}
}
