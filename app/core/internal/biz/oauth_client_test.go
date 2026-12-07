package biz

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubOAuthClientRepo struct {
	clients    map[int64]*ent.OAuthClient
	deletedIDs []int64
	regenIDs   []int64
}

func (r *stubOAuthClientRepo) Create(_ context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	r.clients[client.ID] = client
	return client, nil
}
func (r *stubOAuthClientRepo) Update(_ context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	r.clients[client.ID] = client
	return client, nil
}
func (r *stubOAuthClientRepo) Delete(_ context.Context, id int64) error {
	r.deletedIDs = append(r.deletedIDs, id)
	delete(r.clients, id)
	return nil
}
func (r *stubOAuthClientRepo) FindByID(_ context.Context, id int64) (*ent.OAuthClient, error) {
	c, ok := r.clients[id]
	if !ok {
		return nil, ErrClientNotFound
	}
	return c, nil
}
func (r *stubOAuthClientRepo) FindByClientID(_ context.Context, clientID string) (*ent.OAuthClient, error) {
	for _, c := range r.clients {
		if c.ClientID == clientID {
			return c, nil
		}
	}
	return nil, ErrClientNotFound
}
func (r *stubOAuthClientRepo) List(_ context.Context, tenantID int64, _ ...ListOption) ([]*ent.OAuthClient, int, error) {
	var res []*ent.OAuthClient
	for _, c := range r.clients {
		if c.TenantID == tenantID {
			res = append(res, c)
		}
	}
	return res, len(res), nil
}
func (r *stubOAuthClientRepo) RegenerateSecret(_ context.Context, id int64, hashedSecret string) error {
	r.regenIDs = append(r.regenIDs, id)
	r.clients[id].ClientSecret = hashedSecret
	return nil
}

func TestOAuthClientCrossTenantIsolation(t *testing.T) {
	repo := &stubOAuthClientRepo{
		clients: map[int64]*ent.OAuthClient{
			101: {ID: 101, TenantID: 10, ClientID: "c-10", Name: "Tenant10 App"},
			202: {ID: 202, TenantID: 20, ClientID: "c-20", Name: "Tenant20 App"},
		},
	}
	uc := NewOAuthClientUsecase(repo, nil, slog.Default())

	tenant10Ctx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1000",
		UserID:      1000,
		TenantID:    10,
		IsSuper:     false,
	})
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    10,
		IsSuper:     true,
	})

	// 非超管跨租户 Get / Delete / RegenerateSecret 必须返回 Forbidden
	if _, err := uc.GetOAuthClient(tenant10Ctx, &v1.GetOAuthClientRequest{Id: 202}); !errors.IsForbidden(err) {
		t.Fatalf("cross-tenant GetOAuthClient: expected Forbidden, got %v", err)
	}
	if _, err := uc.DeleteOAuthClient(tenant10Ctx, &v1.DeleteOAuthClientRequest{Id: 202}); !errors.IsForbidden(err) {
		t.Fatalf("cross-tenant DeleteOAuthClient: expected Forbidden, got %v", err)
	}
	if _, err := uc.RegenerateClientSecret(tenant10Ctx, &v1.RegenerateClientSecretRequest{Id: 202}); !errors.IsForbidden(err) {
		t.Fatalf("cross-tenant RegenerateClientSecret: expected Forbidden, got %v", err)
	}
	if len(repo.deletedIDs) != 0 || len(repo.regenIDs) != 0 {
		t.Fatalf("cross-tenant operations must not mutate repo: deleted=%v regen=%v", repo.deletedIDs, repo.regenIDs)
	}

	// 非超管访问本租户客户端成功
	got, err := uc.GetOAuthClient(tenant10Ctx, &v1.GetOAuthClientRequest{Id: 101})
	if err != nil || got.Id != 101 {
		t.Fatalf("same-tenant GetOAuthClient failed: got=%+v err=%v", got, err)
	}
	if _, err := uc.RegenerateClientSecret(tenant10Ctx, &v1.RegenerateClientSecretRequest{Id: 101}); err != nil {
		t.Fatalf("same-tenant RegenerateClientSecret failed: %v", err)
	}
	if _, err := uc.DeleteOAuthClient(tenant10Ctx, &v1.DeleteOAuthClientRequest{Id: 101}); err != nil {
		t.Fatalf("same-tenant DeleteOAuthClient failed: %v", err)
	}

	// 超管可访问其他租户客户端
	if _, err := uc.GetOAuthClient(superCtx, &v1.GetOAuthClientRequest{Id: 202}); err != nil {
		t.Fatalf("super admin GetOAuthClient failed: %v", err)
	}
}

type recordingAuthorizationCodes struct {
	AuthorizationCodeRepo
	saved *AuthorizationCode
}

func (r *recordingAuthorizationCodes) Save(_ context.Context, code *AuthorizationCode) error {
	r.saved = code
	return nil
}

func TestConsoleAuthorization(t *testing.T) {
	const callback = "https://console.example.test/auth/console/callback"
	clients := &stubOAuthClientRepo{clients: map[int64]*ent.OAuthClient{
		1: {ID: 1, ClientID: WebConsoleClientID, TenantID: 0, Status: 1, RequirePkce: true, GrantTypes: []string{"authorization_code", "refresh_token"}, Scopes: []string{"openid"}, RedirectUris: []string{callback}},
		2: {ID: 2, ClientID: "tenant-app", TenantID: 10, Status: 1, GrantTypes: []string{"authorization_code"}, Scopes: []string{"openid"}, RedirectUris: []string{callback}},
	}}
	for _, tc := range []struct {
		name, target, source, redirect, method string
		tenant                                 int64
		super, allowed, grantSuper             bool
	}{
		{"platform login", WebConsoleClientID, "", callback, "S256", 10, true, true, true},
		{"tenant member", WebConsoleClientID, "", callback, "S256", 20, false, true, false},
		{"missing tenant", WebConsoleClientID, "", callback, "S256", 0, true, false, false},
		{"console session", WebConsoleClientID, WebConsoleClientID, callback, "S256", 20, true, true, true},
		{"delegated user", WebConsoleClientID, "tenant-app", callback, "S256", 10, false, false, false},
		{"unregistered callback", WebConsoleClientID, "", callback + "/", "S256", 10, true, false, false},
		{"plain PKCE", WebConsoleClientID, "", callback, "plain", 10, true, false, false},
		{"ordinary application", "tenant-app", "", callback, "S256", 10, true, true, false},
		{"application in other tenant", "tenant-app", "", callback, "S256", 20, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			codes := &recordingAuthorizationCodes{}
			uc := &OAuthAuthUsecase{clientRepo: clients, codeRepo: codes}
			actor := authn.Claims{SubjectType: authn.SubjectUser, SubjectID: "42", UserID: 42, TenantID: tc.tenant, IsSuper: tc.super, ClientID: tc.source, TokenID: "login-jti"}
			grant, err := uc.AuthorizeFromProto(authn.NewContext(context.Background(), actor), &v1.AuthorizeRequest{
				ClientId: tc.target, RedirectUri: tc.redirect, ResponseType: "code", Scope: "openid", Nonce: "request-nonce", State: "request-state",
				CodeChallenge: PKCES256(strings.Repeat("v", 43)), CodeChallengeMethod: tc.method,
			})
			if !tc.allowed {
				if err == nil || codes.saved != nil {
					t.Fatal("unexpected grant")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := codes.saved
			if grant.State != "request-state" || got == nil || got.Code != grant.Code || got.UserID != 42 || got.TenantID != tc.tenant || got.IsSuper != tc.grantSuper || got.Nonce != "request-nonce" {
				t.Fatal("authorization code lost the requesting identity, tenant, nonce or state")
			}
		})
	}
}
