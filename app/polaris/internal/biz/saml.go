package biz

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"fmt"
	"html"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const defaultSamlNameIDFormat = "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"

type SamlRepo interface {
	List(ctx context.Context, tenantID int64) ([]*ent.SamlApplication, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.SamlApplication, error)
	FindByEntityID(ctx context.Context, entityID string) (*ent.SamlApplication, error)
	Create(ctx context.Context, app *ent.SamlApplication) (*ent.SamlApplication, error)
	Update(ctx context.Context, app *ent.SamlApplication) (*ent.SamlApplication, error)
	Delete(ctx context.Context, tenantID, id int64) error
}

type SamlUsecase struct {
	repo        SamlRepo
	certRepo    CertificateRepo
	accountRepo AccountRepo
	authConf    *conf.Auth
}

func NewSamlUsecase(repo SamlRepo, certRepo CertificateRepo, accountRepo AccountRepo, authConf *conf.Auth) *SamlUsecase {
	return &SamlUsecase{
		repo:        repo,
		certRepo:    certRepo,
		accountRepo: accountRepo,
		authConf:    authConf,
	}
}

func (uc *SamlUsecase) issuerURL() string {
	base := "http://localhost:8080"
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.OidcIssuer) != "" {
		base = strings.TrimRight(strings.TrimSpace(uc.authConf.OidcIssuer), "/")
	}
	return base
}

func (uc *SamlUsecase) ListAppsFromProto(ctx context.Context) (*v1.ListSamlAppsResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.SamlApplication, 0, len(items))
	for _, item := range items {
		res = append(res, convertSamlAppToProto(item))
	}
	return &v1.ListSamlAppsResponse{Items: res}, nil
}

func (uc *SamlUsecase) CreateAppFromProto(ctx context.Context, req *v1.CreateSamlAppRequest) (*v1.SamlApplication, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	name := strings.TrimSpace(req.GetName())
	entityID := strings.TrimSpace(req.GetEntityId())
	acsURL := strings.TrimSpace(req.GetAcsUrl())
	if name == "" || entityID == "" || acsURL == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "应用名称、EntityID 与 ACS URL 均不能为空")
	}
	if parsed, err := url.Parse(acsURL); err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "ACS URL 格式无效")
	}
	nameIDFormat := strings.TrimSpace(req.GetNameIdFormat())
	if nameIDFormat == "" {
		nameIDFormat = defaultSamlNameIDFormat
	}

	created, err := uc.repo.Create(ctx, &ent.SamlApplication{
		TenantID:         tenantID,
		Name:             name,
		EntityID:         entityID,
		AcsURL:           acsURL,
		SloURL:           strings.TrimSpace(req.GetSloUrl()),
		NameIDFormat:     nameIDFormat,
		SpCertificate:    strings.TrimSpace(req.GetSpCertificate()),
		SignAssertion:    req.GetSignAssertion(),
		SignResponse:     req.GetSignResponse(),
		AttributeMapping: req.GetAttributeMapping(),
		Status:           1,
	})
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "saml_app.create",
		OperationType: "CREATE",
		ResourceType:  "saml_application",
		TargetType:    "saml_application",
		TargetID:      strconv.FormatInt(created.ID, 10),
		TargetName:    created.Name,
	})
	return convertSamlAppToProto(created), nil
}

func (uc *SamlUsecase) UpdateAppFromProto(ctx context.Context, req *v1.UpdateSamlAppRequest) (*v1.SamlApplication, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	existing, err := uc.repo.FindByID(ctx, tenantID, req.GetId())
	if err != nil {
		return nil, err
	}
	merged := *existing
	if v := strings.TrimSpace(req.GetName()); v != "" {
		merged.Name = v
	}
	if v := strings.TrimSpace(req.GetEntityId()); v != "" {
		merged.EntityID = v
	}
	if v := strings.TrimSpace(req.GetAcsUrl()); v != "" {
		merged.AcsURL = v
	}
	if req.SloUrl != nil {
		merged.SloURL = strings.TrimSpace(*req.SloUrl)
	}
	if req.NameIdFormat != nil && strings.TrimSpace(*req.NameIdFormat) != "" {
		merged.NameIDFormat = strings.TrimSpace(*req.NameIdFormat)
	}
	if req.SpCertificate != nil {
		merged.SpCertificate = strings.TrimSpace(*req.SpCertificate)
	}
	if req.SignAssertion != nil {
		merged.SignAssertion = *req.SignAssertion
	}
	if req.SignResponse != nil {
		merged.SignResponse = *req.SignResponse
	}
	if req.GetUpdateAttributeMapping() || len(req.GetAttributeMapping()) > 0 {
		merged.AttributeMapping = req.GetAttributeMapping()
	}
	if req.Status != nil && (*req.Status == 1 || *req.Status == 2) {
		merged.Status = int(*req.Status)
	}
	updated, err := uc.repo.Update(ctx, &merged)
	if err != nil {
		return nil, err
	}
	return convertSamlAppToProto(updated), nil
}

func (uc *SamlUsecase) DeleteAppFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.Delete(ctx, tenantID, id)
}

// GetIdpMetadataFromProto 生成标准 OASIS SAML 2.0 IdP Metadata XML 与 X.509 签名证书。
func (uc *SamlUsecase) GetIdpMetadataFromProto(ctx context.Context) (*v1.SamlIdpMetadataResponse, error) {
	issuer := uc.issuerURL()
	entityID := issuer + "/saml/metadata"
	ssoURL := issuer + "/saml/sso"
	sloURL := issuer + "/saml/slo"

	certPEM, certB64, err := uc.buildSigningX509Cert(middleware.SkipTenantScope(ctx))
	if err != nil {
		return nil, err
	}

	metadataXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<md:EntityDescriptor xmlns:md="urn:oasis:names:tc:SAML:2.0:metadata" entityID="%s">
  <md:IDPSSODescriptor WantAuthnRequestsSigned="false" protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <md:KeyDescriptor use="signing">
      <ds:KeyInfo xmlns:ds="http://www.w3.org/2000/09/xmldsig#">
        <ds:X509Data>
          <ds:X509Certificate>%s</ds:X509Certificate>
        </ds:X509Data>
      </ds:KeyInfo>
    </md:KeyDescriptor>
    <md:SingleLogoutService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="%s"/>
    <md:NameIDFormat>%s</md:NameIDFormat>
    <md:SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="%s"/>
    <md:SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="%s"/>
  </md:IDPSSODescriptor>
</md:EntityDescriptor>`,
		xmlEscape(entityID), certB64, xmlEscape(sloURL), defaultSamlNameIDFormat, xmlEscape(ssoURL), xmlEscape(ssoURL))

	return &v1.SamlIdpMetadataResponse{
		EntityId:       entityID,
		SsoUrl:         ssoURL,
		SloUrl:         sloURL,
		CertificatePem: certPEM,
		MetadataXml:    metadataXML,
	}, nil
}

// BuildSamlPostFormHTML 生成标准 SAML 2.0 HTTP-POST Binding 自动提交页面。
func (uc *SamlUsecase) BuildSamlPostFormHTML(ctx context.Context, entityID string, userID int64, relayState string) (string, error) {
	skipCtx := middleware.SkipTenantScope(ctx)
	app, err := uc.repo.FindByEntityID(skipCtx, strings.TrimSpace(entityID))
	if err != nil {
		return "", err
	}
	acc, err := uc.accountRepo.FindByID(skipCtx, userID)
	if err != nil || acc == nil {
		return "", ErrAccountNotFound
	}
	if !acc.IsSuper && acc.TenantID != app.TenantID {
		return "", errors.Forbidden("CROSS_TENANT_OPERATION", "无权访问其他租户的 SAML 应用")
	}

	now := time.Now().UTC()
	respID := "_" + uuid.NewString()
	assertionID := "_" + uuid.NewString()
	issuer := uc.issuerURL() + "/saml/metadata"
	nameID := acc.Email
	if nameID == "" {
		nameID = acc.Username
	}

	unsignedAssertion := fmt.Sprintf(`<saml:Assertion xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" ID="%s" Version="2.0" IssueInstant="%s"><saml:Issuer>%s</saml:Issuer><saml:Subject><saml:NameID Format="%s">%s</saml:NameID><saml:SubjectConfirmation Method="urn:oasis:names:tc:SAML:2.0:cm:bearer"><saml:SubjectConfirmationData NotOnOrAfter="%s" Recipient="%s"/></saml:SubjectConfirmation></saml:Subject><saml:Conditions NotBefore="%s" NotOnOrAfter="%s"><saml:AudienceRestriction><saml:Audience>%s</saml:Audience></saml:AudienceRestriction></saml:Conditions><saml:AuthnStatement AuthnInstant="%s"><saml:AuthnContext><saml:AuthnContextClassRef>urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport</saml:AuthnContextClassRef></saml:AuthnContext></saml:AuthnStatement><saml:AttributeStatement><saml:Attribute Name="username"><saml:AttributeValue>%s</saml:AttributeValue></saml:Attribute><saml:Attribute Name="email"><saml:AttributeValue>%s</saml:AttributeValue></saml:Attribute><saml:Attribute Name="real_name"><saml:AttributeValue>%s</saml:AttributeValue></saml:Attribute></saml:AttributeStatement></saml:Assertion>`,
		assertionID, now.Format(time.RFC3339),
		xmlEscape(issuer),
		xmlEscape(app.NameIDFormat), xmlEscape(nameID),
		now.Add(5*time.Minute).Format(time.RFC3339), xmlEscape(app.AcsURL),
		now.Add(-1*time.Minute).Format(time.RFC3339), now.Add(5*time.Minute).Format(time.RFC3339),
		xmlEscape(app.EntityID),
		now.Format(time.RFC3339),
		xmlEscape(acc.Username), xmlEscape(acc.Email), xmlEscape(acc.RealName),
	)

	assertionXML := unsignedAssertion
	if app.SignAssertion {
		sigBlock, err := uc.signSamlElement(skipCtx, assertionID, unsignedAssertion)
		if err != nil {
			return "", err
		}
		assertionXML = strings.Replace(unsignedAssertion, "</saml:Issuer>", "</saml:Issuer>"+sigBlock, 1)
	}

	samlResponseXML := fmt.Sprintf(`<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" ID="%s" Version="2.0" IssueInstant="%s" Destination="%s"><saml:Issuer>%s</saml:Issuer><samlp:Status><samlp:StatusCode Value="urn:oasis:names:tc:SAML:2.0:status:Success"/></samlp:Status>%s</samlp:Response>`,
		respID, now.Format(time.RFC3339), xmlEscape(app.AcsURL),
		xmlEscape(issuer), assertionXML,
	)

	encoded := base64.StdEncoding.EncodeToString([]byte(samlResponseXML))
	return fmt.Sprintf(`<!DOCTYPE html><html><body onload="document.forms[0].submit()"><form method="POST" action="%s"><input type="hidden" name="SAMLResponse" value="%s"/><input type="hidden" name="RelayState" value="%s"/><noscript><button type="submit">Continue</button></noscript></form></body></html>`,
		html.EscapeString(app.AcsURL), html.EscapeString(encoded), html.EscapeString(relayState)), nil
}

// signSamlElement 生成符合 XMLDSig RSA-SHA256 规范的 <ds:Signature> 块（含 X509Certificate）。
func (uc *SamlUsecase) signSamlElement(ctx context.Context, referenceID, canonicalXML string) (string, error) {
	key, err := uc.certRepo.GetOrCreateActiveKey(ctx, 0, KeyTypeOIDC)
	if err != nil {
		return "", err
	}
	rsaPriv, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return "", errors.InternalServer("SAML_KEY_INVALID", "SAML 签名密钥必须为 RSA 密钥")
	}
	_, certB64, err := uc.buildSigningX509Cert(ctx)
	if err != nil {
		return "", err
	}

	digestSum := sha256.Sum256([]byte(canonicalXML))
	digestVal := base64.StdEncoding.EncodeToString(digestSum[:])
	signedInfo := fmt.Sprintf(`<ds:SignedInfo xmlns:ds="http://www.w3.org/2000/09/xmldsig#"><ds:CanonicalizationMethod Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/><ds:SignatureMethod Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"/><ds:Reference URI="#%s"><ds:Transforms><ds:Transform Algorithm="http://www.w3.org/2000/09/xmldsig#enveloped-signature"/><ds:Transform Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/></ds:Transforms><ds:DigestMethod Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"/><ds:DigestValue>%s</ds:DigestValue></ds:Reference></ds:SignedInfo>`,
		xmlEscape(referenceID), digestVal,
	)
	siHash := sha256.Sum256([]byte(signedInfo))
	sigBytes, err := rsa.SignPKCS1v15(rand.Reader, rsaPriv, crypto.SHA256, siHash[:])
	if err != nil {
		return "", err
	}
	sigVal := base64.StdEncoding.EncodeToString(sigBytes)
	return fmt.Sprintf(`<ds:Signature xmlns:ds="http://www.w3.org/2000/09/xmldsig#">%s<ds:SignatureValue>%s</ds:SignatureValue><ds:KeyInfo><ds:X509Data><ds:X509Certificate>%s</ds:X509Certificate></ds:X509Data></ds:KeyInfo></ds:Signature>`,
		signedInfo, sigVal, certB64,
	), nil
}

// BuildSpMetadataXML 生成 Polaris 作为 SAML SP 接入外部 SAML IdP 时的标准 Metadata XML。
func (uc *SamlUsecase) BuildSpMetadataXML(providerName string) string {
	issuer := uc.issuerURL()
	entityID := fmt.Sprintf("%s/saml/sp/%s/metadata", issuer, url.PathEscape(providerName))
	acsURL := fmt.Sprintf("%s/saml/sp/%s/acs", issuer, url.PathEscape(providerName))
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<md:EntityDescriptor xmlns:md="urn:oasis:names:tc:SAML:2.0:metadata" entityID="%s">
  <md:SPSSODescriptor AuthnRequestsSigned="false" WantAssertionsSigned="true" protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <md:NameIDFormat>%s</md:NameIDFormat>
    <md:AssertionConsumerService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="%s" index="1" isDefault="true"/>
  </md:SPSSODescriptor>
</md:EntityDescriptor>`, xmlEscape(entityID), defaultSamlNameIDFormat, xmlEscape(acsURL))
}

func (uc *SamlUsecase) buildSigningX509Cert(ctx context.Context) (string, string, error) {
	key, err := uc.certRepo.GetOrCreateActiveKey(ctx, 0, KeyTypeOIDC)
	if err != nil {
		return "", "", err
	}
	rsaPriv, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return "", "", errors.InternalServer("SAML_KEY_INVALID", "SAML 签名密钥必须为 RSA 密钥")
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "Polaris IAM SAML IdP"},
		NotBefore:    time.Now().Add(-1 * time.Hour),
		NotAfter:     time.Now().AddDate(5, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &rsaPriv.PublicKey, rsaPriv)
	if err != nil {
		return "", "", err
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	certB64 := base64.StdEncoding.EncodeToString(der)
	return certPEM, certB64, nil
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func convertSamlAppToProto(po *ent.SamlApplication) *v1.SamlApplication {
	return &v1.SamlApplication{
		Id:               po.ID,
		TenantId:         po.TenantID,
		Name:             po.Name,
		EntityId:         po.EntityID,
		AcsUrl:           po.AcsURL,
		SloUrl:           po.SloURL,
		NameIdFormat:     po.NameIDFormat,
		SpCertificate:    po.SpCertificate,
		SignAssertion:    po.SignAssertion,
		SignResponse:     po.SignResponse,
		AttributeMapping: po.AttributeMapping,
		Status:           int32(po.Status),
		CreatedAt:        timestamppb.New(po.CreatedAt),
		UpdatedAt:        timestamppb.New(po.UpdatedAt),
	}
}
