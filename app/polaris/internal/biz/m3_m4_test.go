package biz

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
)

type stubSamlRepo struct {
	app *ent.SamlApplication
}

func (s *stubSamlRepo) List(context.Context, int64) ([]*ent.SamlApplication, error) {
	return nil, nil
}
func (s *stubSamlRepo) FindByID(context.Context, int64, int64) (*ent.SamlApplication, error) {
	return s.app, nil
}
func (s *stubSamlRepo) FindByEntityID(context.Context, string) (*ent.SamlApplication, error) {
	return s.app, nil
}
func (s *stubSamlRepo) Create(context.Context, *ent.SamlApplication) (*ent.SamlApplication, error) {
	return s.app, nil
}
func (s *stubSamlRepo) Update(context.Context, *ent.SamlApplication) (*ent.SamlApplication, error) {
	return s.app, nil
}
func (s *stubSamlRepo) Delete(context.Context, int64, int64) error { return nil }

type stubSamlAccountRepo struct {
	AccountRepo
	acc *ent.Account
}

func (s *stubSamlAccountRepo) FindByID(context.Context, int64) (*ent.Account, error) {
	return s.acc, nil
}

func TestSamlIdpAndSpMetadataAndSignature(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	certRepo := &rotatingCertRepo{
		keys: []*SigningKey{{
			ID:         1,
			Type:       KeyTypeOIDC,
			Algorithm:  AlgorithmRS256,
			KeyID:      "saml-kid",
			PrivateKey: priv,
			PublicKey:  &priv.PublicKey,
			Sequence:   1,
			CreatedAt:  time.Now(),
			Status:     1,
			IsActive:   true,
		}},
	}
	app := &ent.SamlApplication{
		ID:            1,
		TenantID:      10,
		Name:          "Corp Jira",
		EntityID:      "https://jira.corp.com/saml",
		AcsURL:        "https://jira.corp.com/saml/acs",
		NameIDFormat:  defaultSamlNameIDFormat,
		SignAssertion: true,
		Status:        1,
	}

	// 同租户用户签发带 XMLDSig <ds:Signature> 的断言
	ucSame := NewSamlUsecase(
		&stubSamlRepo{app: app},
		certRepo,
		&stubSamlAccountRepo{acc: &ent.Account{ID: 100, TenantID: 10, Username: "alice", Email: "alice@corp.com"}},
		&conf.Auth{OidcIssuer: "https://id.example.com"},
	)
	meta, err := ucSame.GetIdpMetadataFromProto(context.Background())
	if err != nil {
		t.Fatalf("GetIdpMetadataFromProto: %v", err)
	}
	if !strings.Contains(meta.GetMetadataXml(), "IDPSSODescriptor") || !strings.Contains(meta.GetMetadataXml(), "X509Certificate") {
		t.Fatalf("unexpected IdP metadata XML: %s", meta.GetMetadataXml())
	}
	spXML := ucSame.BuildSpMetadataXML("okta-corp")
	if !strings.Contains(spXML, "SPSSODescriptor") || !strings.Contains(spXML, "/saml/sp/okta-corp/acs") {
		t.Fatalf("unexpected SP metadata XML: %s", spXML)
	}

	formHTML, err := ucSame.BuildSamlPostFormHTML(context.Background(), app.EntityID, 100, "state-1")
	if err != nil {
		t.Fatalf("BuildSamlPostFormHTML same tenant failed: %v", err)
	}
	marker := `name="SAMLResponse" value="`
	idx := strings.Index(formHTML, marker)
	if idx < 0 {
		t.Fatalf("missing SAMLResponse input in form")
	}
	rest := formHTML[idx+len(marker):]
	encoded := rest[:strings.Index(rest, `"`)]
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode SAMLResponse: %v", err)
	}
	if !strings.Contains(string(decoded), "<ds:Signature") || !strings.Contains(string(decoded), "<ds:SignatureValue>") {
		t.Fatalf("expected signed SAML assertion with ds:Signature, got: %s", string(decoded))
	}

	// 跨租户普通用户必须被拒绝
	ucCross := NewSamlUsecase(
		&stubSamlRepo{app: app},
		certRepo,
		&stubSamlAccountRepo{acc: &ent.Account{ID: 200, TenantID: 99, Username: "eve", Email: "eve@other.com"}},
		&conf.Auth{OidcIssuer: "https://id.example.com"},
	)
	if _, err := ucCross.BuildSamlPostFormHTML(context.Background(), app.EntityID, 200, ""); err == nil {
		t.Fatalf("expected cross-tenant SAML SSO to be rejected")
	}
}

func TestSSRFBlockedIPs(t *testing.T) {
	blocked := []string{"127.0.0.1", "::1", "10.0.0.1", "172.16.0.1", "192.168.1.10", "169.254.169.254", "0.0.0.0"}
	for _, raw := range blocked {
		if !isBlockedSSRFIP(net.ParseIP(raw)) {
			t.Errorf("expected IP %s to be blocked by SSRF guard", raw)
		}
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "93.184.216.34"}
	for _, raw := range allowed {
		if isBlockedSSRFIP(net.ParseIP(raw)) {
			t.Errorf("expected public IP %s to be allowed by SSRF guard", raw)
		}
	}
}
