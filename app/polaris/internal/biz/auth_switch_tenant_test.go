package biz

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubCertRepo struct {
	key *SigningKey
}

func (s *stubCertRepo) GetOrCreateActiveKey(context.Context, int64, KeyType) (*SigningKey, error) {
	return s.key, nil
}
func (s *stubCertRepo) GetAllActiveKeys(context.Context, int64, KeyType) ([]*SigningKey, error) {
	return []*SigningKey{s.key}, nil
}
func (s *stubCertRepo) GetJWKS(context.Context, int64, KeyType) (*JWKS, error) {
	return &JWKS{}, nil
}
func (s *stubCertRepo) ListKeys(context.Context, int64, KeyType) ([]*SigningKey, error) {
	return []*SigningKey{s.key}, nil
}
func (s *stubCertRepo) RotateKey(context.Context, int64, KeyType, Algorithm, time.Duration) (*SigningKey, error) {
	return s.key, nil
}
func (s *stubCertRepo) Revoke(context.Context, int64) error {
	return nil
}

type stubTenantResolver struct {
	tenants map[int64]*middleware.TenantInfo
}

func (s *stubTenantResolver) ResolveBySlug(_ context.Context, slug string) (int64, int, error) {
	for _, t := range s.tenants {
		if t.Slug == slug {
			return t.ID, t.Status, nil
		}
	}
	return 0, 0, errors.NotFound("TENANT_NOT_FOUND", "租户不存在")
}

func (s *stubTenantResolver) GetTenant(_ context.Context, tenantID int64) (*middleware.TenantInfo, error) {
	t, ok := s.tenants[tenantID]
	if !ok {
		return nil, errors.NotFound("TENANT_NOT_FOUND", "租户不存在")
	}
	return t, nil
}

type stubRevocationRepo struct {
	TokenRevocationRepo
	registered []TokenPairRegistration
}

func (s *stubRevocationRepo) RegisterTokenPair(_ context.Context, reg TokenPairRegistration) (bool, error) {
	s.registered = append(s.registered, reg)
	return true, nil
}

func newTestTokens(t *testing.T) *Tokens {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	key := &SigningKey{
		KeyID:      "test-kid-1",
		Type:       KeyTypeJWT,
		Algorithm:  AlgorithmRS256,
		PrivateKey: priv,
		PublicKey:  &priv.PublicKey,
		IsActive:   true,
	}
	tokens, err := NewTokens(&stubCertRepo{key: key}, &conf.Auth{
		Issuer:             "cool-test",
		Audience:           []string{"cool-api"},
		AccessTokenExpire:  60,
		RefreshTokenExpire: 7,
	})
	if err != nil {
		t.Fatalf("new tokens: %v", err)
	}
	return tokens
}

func TestSwitchTenant(t *testing.T) {
	tokens := newTestTokens(t)
	revocations := &stubRevocationRepo{}
	resolver := &stubTenantResolver{
		tenants: map[int64]*middleware.TenantInfo{
			1: {ID: 1, Slug: "default", Status: 1},
			2: {ID: 2, Slug: "acme", Status: 1},
			3: {ID: 3, Slug: "disabled", Status: 2},
		},
	}
	uc := &AuthUsecase{
		tenantResolver: resolver,
		tokens:         tokens,
		revocations:    revocations,
	}

	t.Run("super admin switches to enabled tenant", func(t *testing.T) {
		ctx := authn.NewContext(context.Background(), authn.Claims{
			SubjectType: authn.SubjectUser,
			SubjectID:   "100",
			UserID:      100,
			TenantID:    1,
			IsSuper:     true,
		})
		resp, err := uc.SwitchTenantFromProto(ctx, &v1.SwitchTenantRequest{TenantId: 2})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.AccessToken == "" || resp.RefreshToken == "" || resp.TokenType != "Bearer" {
			t.Fatalf("unexpected token response: %+v", resp)
		}
		accessClaims, err := tokens.ParseAccess(resp.AccessToken)
		if err != nil {
			t.Fatalf("parse access token: %v", err)
		}
		if accessClaims.TenantID != 2 || accessClaims.UserID != 100 || !accessClaims.IsSuper {
			t.Fatalf("unexpected access claims: %+v", accessClaims)
		}
		refreshClaims, err := tokens.ParseRefresh(resp.RefreshToken)
		if err != nil {
			t.Fatalf("parse refresh token: %v", err)
		}
		if refreshClaims.TenantID != 2 || refreshClaims.UserID != 100 || !refreshClaims.IsSuper {
			t.Fatalf("unexpected refresh claims: %+v", refreshClaims)
		}
		if len(revocations.registered) != 1 || revocations.registered[0].AccessJTI != accessClaims.ID {
			t.Fatalf("expected token pair to be registered in revocations")
		}
	})

	t.Run("non-super admin is forbidden", func(t *testing.T) {
		ctx := authn.NewContext(context.Background(), authn.Claims{
			SubjectType: authn.SubjectUser,
			SubjectID:   "200",
			UserID:      200,
			TenantID:    1,
			IsSuper:     false,
		})
		_, err := uc.SwitchTenantFromProto(ctx, &v1.SwitchTenantRequest{TenantId: 2})
		if err == nil || !errors.IsForbidden(err) {
			t.Fatalf("expected Forbidden error, got: %v", err)
		}
	})

	t.Run("disabled target tenant is rejected", func(t *testing.T) {
		ctx := authn.NewContext(context.Background(), authn.Claims{
			SubjectType: authn.SubjectUser,
			SubjectID:   "100",
			UserID:      100,
			TenantID:    1,
			IsSuper:     true,
		})
		_, err := uc.SwitchTenantFromProto(ctx, &v1.SwitchTenantRequest{TenantId: 3})
		if err == nil || !errors.IsForbidden(err) {
			t.Fatalf("expected Forbidden error for disabled tenant, got: %v", err)
		}
	})

	t.Run("non-existent target tenant is rejected", func(t *testing.T) {
		ctx := authn.NewContext(context.Background(), authn.Claims{
			SubjectType: authn.SubjectUser,
			SubjectID:   "100",
			UserID:      100,
			TenantID:    1,
			IsSuper:     true,
		})
		_, err := uc.SwitchTenantFromProto(ctx, &v1.SwitchTenantRequest{TenantId: 999})
		if err == nil || !errors.IsNotFound(err) {
			t.Fatalf("expected NotFound error, got: %v", err)
		}
	})
}

func TestWebAuthNFinishAuthenticationRejectsEmptyPayload(t *testing.T) {
	uc := &WebAuthNUsecase{}
	_, err := uc.FinishAuthenticationFromProto(context.Background(), &v1.FinishAuthenticationRequest{
		ChallengeId: "1",
	})
	if err == nil || !errors.IsBadRequest(err) {
		t.Fatalf("expected BadRequest error for missing credential payload, got: %v", err)
	}
	se := errors.FromError(err)
	if se.Reason != "WEBAUTHN_INVALID_REQUEST" {
		t.Fatalf("expected WEBAUTHN_INVALID_REQUEST, got reason=%s", se.Reason)
	}
}
