package biz

import (
	"strings"
	"testing"
	"time"
)

func TestIssueImpersonationTokenClaims(t *testing.T) {
	tokens := newTestTokens(t)
	pair, err := tokens.IssueImpersonation(9001, 2002, 10, 15*time.Minute)
	if err != nil {
		t.Fatalf("IssueImpersonation: %v", err)
	}
	if pair.RefreshToken != "" {
		t.Fatalf("impersonation token must not include refresh token")
	}
	claims, err := tokens.ParseAccess(pair.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.UserID != 2002 || claims.ActSub != 9001 || claims.IsSuper {
		t.Fatalf("unexpected impersonation claims: %+v", claims)
	}
}

func TestSignWebhookPayloadDeterministic(t *testing.T) {
	sig1 := signWebhookPayload("whsec_test", "1700000000", `{"event":"user.created"}`)
	sig2 := signWebhookPayload("whsec_test", "1700000000", `{"event":"user.created"}`)
	if sig1 != sig2 || !strings.HasPrefix(sig1, "sha256=") {
		t.Fatalf("unexpected webhook signature: %q vs %q", sig1, sig2)
	}
}
