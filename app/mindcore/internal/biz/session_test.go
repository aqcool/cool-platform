package biz

import (
	"context"
	"testing"

	"github.com/aqcool/cool-platform/pkg/authn"
)

func TestSessionKeyFromContext_OAuthClientAndPathTraversal(t *testing.T) {
	oauthCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectOAuthClient,
		SubjectID:   "client-xyz",
		TenantID:    7,
	})
	key, err := SessionKeyFromContext(oauthCtx, "sess-001")
	if err != nil {
		t.Fatalf("expected oauth client session key, got error: %v", err)
	}
	if key.AppName != "mindcore:7" || key.UserID != "oauth_client:client-xyz" || key.SessionID != "sess-001" {
		t.Fatalf("unexpected oauth client session key: %+v", key)
	}

	apiKeyCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectAPIKey,
		SubjectID:   "99",
		TenantID:    7,
	})
	apiKey, err := SessionKeyFromContext(apiKeyCtx, "")
	if err != nil {
		t.Fatalf("expected api key empty session id to succeed, got error: %v", err)
	}
	if apiKey.UserID != "apikey:99" {
		t.Fatalf("unexpected api key user id: %q", apiKey.UserID)
	}

	userCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "10",
		UserID:      10,
		TenantID:    7,
	})
	for _, badSessionID := range []string{
		"..",
		".",
		"../secret",
		"foo/bar",
		`foo\bar`,
		"sess\x00id",
		"sess\nid",
		"sess\rid",
		"   ",
		" sess",
	} {
		if _, err := SessionKeyFromContext(userCtx, badSessionID); err == nil {
			t.Errorf("expected SessionKeyFromContext to reject %q", badSessionID)
		}
	}
}
