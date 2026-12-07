package biz

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
)

type rotatingCertRepo struct {
	keys []*SigningKey
}

func (r *rotatingCertRepo) GetOrCreateActiveKey(context.Context, int64, KeyType) (*SigningKey, error) {
	return r.keys[len(r.keys)-1], nil
}
func (r *rotatingCertRepo) GetAllActiveKeys(context.Context, int64, KeyType) ([]*SigningKey, error) {
	return r.keys, nil
}
func (r *rotatingCertRepo) GetJWKS(context.Context, int64, KeyType) (*JWKS, error) {
	return &JWKS{}, nil
}
func (r *rotatingCertRepo) ListKeys(context.Context, int64, KeyType) ([]*SigningKey, error) {
	return r.keys, nil
}
func (r *rotatingCertRepo) RotateKey(context.Context, int64, KeyType, Algorithm, time.Duration) (*SigningKey, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	k := &SigningKey{
		ID:         int64(len(r.keys) + 1),
		Type:       KeyTypeJWT,
		Algorithm:  AlgorithmRS256,
		KeyID:      "kid-rotated",
		PrivateKey: priv,
		PublicKey:  &priv.PublicKey,
		Sequence:   int32(len(r.keys) + 1),
		CreatedAt:  time.Now(),
		Status:     1,
		IsActive:   true,
	}
	r.keys = append(r.keys, k)
	return k, nil
}
func (r *rotatingCertRepo) Revoke(context.Context, int64) error { return nil }

func TestTokensReloadSupportsDualKeyVerification(t *testing.T) {
	priv1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	repo := &rotatingCertRepo{
		keys: []*SigningKey{{
			ID:         1,
			Type:       KeyTypeJWT,
			Algorithm:  AlgorithmRS256,
			KeyID:      "kid-initial",
			PrivateKey: priv1,
			PublicKey:  &priv1.PublicKey,
			Sequence:   1,
			CreatedAt:  time.Now(),
			Status:     1,
			IsActive:   true,
		}},
	}
	tokens, err := NewTokens(repo, &conf.Auth{Issuer: "kratos", Audience: []string{"kratos-api"}})
	if err != nil {
		t.Fatalf("NewTokens: %v", err)
	}

	pairBefore, err := tokens.IssueUser(101, 1, false)
	if err != nil {
		t.Fatalf("IssueUser before rotate: %v", err)
	}

	if _, err := repo.RotateKey(context.Background(), 0, KeyTypeJWT, AlgorithmRS256, 24*time.Hour); err != nil {
		t.Fatalf("RotateKey: %v", err)
	}
	if err := tokens.Reload(context.Background()); err != nil {
		t.Fatalf("Reload: %v", err)
	}

	// 旧密钥签发的 Token 在宽限期内仍可验签
	if _, err := tokens.ParseAccess(pairBefore.AccessToken); err != nil {
		t.Fatalf("expected old token to remain valid after rotation reload, got: %v", err)
	}
	// 新签发的 Token 使用新密钥且可正常验签
	pairAfter, err := tokens.IssueUser(101, 1, false)
	if err != nil {
		t.Fatalf("IssueUser after rotate: %v", err)
	}
	if _, err := tokens.ParseAccess(pairAfter.AccessToken); err != nil {
		t.Fatalf("expected new token to be valid after rotation reload, got: %v", err)
	}
}

func TestOIDCDiscoveryBackChannelLogoutFlags(t *testing.T) {
	uc := &OIDCUsecase{issuer: "https://auth.example.com"}
	doc, err := uc.GetDiscoveryDocument()
	if err != nil {
		t.Fatalf("GetDiscoveryDocument: %v", err)
	}
	if !doc.BackchannelLogoutSupported || !doc.BackchannelLogoutSessionSupported {
		t.Fatalf("expected backchannel logout flags to be true, got %+v", doc)
	}
}

func TestSanitizeCSVCell(t *testing.T) {
	cases := map[string]string{
		"alice":           "alice",
		"=CMD|' /C calc'": "'=CMD|' /C calc'",
		"+1234":           "'+1234",
		"-formula":        "'-formula",
		"@SUM(A1)":        "'@SUM(A1)",
	}
	for in, want := range cases {
		if got := sanitizeCSVCell(in); got != want {
			t.Errorf("sanitizeCSVCell(%q) = %q, want %q", in, got, want)
		}
	}
}
