package saml

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"encoding/xml"
	"fmt"
	"net/url"
	"time"

	"github.com/crewjam/saml"
)

// SAMLServiceProvider SAML ServiceProvider 配置和实例管理
type SAMLServiceProvider struct {
	sp *saml.ServiceProvider
}

// SPConfig ServiceProvider 配置
type SPConfig struct {
	EntityID        string        // SP Entity ID
	ACSURL          string        // Assertion Consumer Service URL
	SLSURL          string        // Single Logout Service URL
	MetadataURL     string        // Metadata URL
	Certificate     string        // SP 证书（PEM 格式）
	PrivateKey      string        // SP 私钥（PEM 格式）
	SessionLifetime time.Duration // 会话有效期
}

// IdPConfig IdentityProvider 配置
type IdPConfig struct {
	EntityID            string // IdP Entity ID
	SSOURL              string // SSO URL
	SLOURL              string // SLO URL（可选）
	Certificate         string // IdP 证书（PEM 格式）
	WantSignedAssertion bool   // 是否要求签名断言
	WantSignedResponse  bool   // 是否要求签名响应
	NameIDFormat        string // NameID 格式
}

// NewSAMLServiceProvider 创建 SAML ServiceProvider
func NewSAMLServiceProvider(spConfig SPConfig, idpConfig IdPConfig) (*SAMLServiceProvider, error) {
	// 解析 SP 证书和私钥
	var certificate *x509.Certificate
	var privateKey *rsa.PrivateKey
	var err error

	if spConfig.Certificate != "" {
		certificate, err = parseCertificate(spConfig.Certificate)
		if err != nil {
			return nil, fmt.Errorf("parse SP certificate failed: %w", err)
		}
	}

	if spConfig.PrivateKey != "" {
		privateKey, err = parsePrivateKey(spConfig.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("parse SP private key failed: %w", err)
		}
	}

	// 解析 URL
	acsURL, err := url.Parse(spConfig.ACSURL)
	if err != nil {
		return nil, fmt.Errorf("parse ACS URL failed: %w", err)
	}

	var slsURL url.URL
	if spConfig.SLSURL != "" {
		slsURLPtr, err := url.Parse(spConfig.SLSURL)
		if err != nil {
			return nil, fmt.Errorf("parse SLS URL failed: %w", err)
		}
		slsURL = *slsURLPtr
	}

	metadataURL, err := url.Parse(spConfig.MetadataURL)
	if err != nil {
		return nil, fmt.Errorf("parse Metadata URL failed: %w", err)
	}

	// 创建 ServiceProvider
	sp := &saml.ServiceProvider{
		EntityID:    spConfig.EntityID,
		Key:         privateKey,
		Certificate: certificate,
		MetadataURL: *metadataURL,
		AcsURL:      *acsURL,
		SloURL:      slsURL,
	}

	// 如果有 IdP 配置，设置 IDPMetadata
	if idpConfig.EntityID != "" && idpConfig.SSOURL != "" {
		idpDescriptor := saml.IDPSSODescriptor{
			SingleSignOnServices: []saml.Endpoint{
				{
					Binding:  saml.HTTPRedirectBinding,
					Location: idpConfig.SSOURL,
				},
			},
		}

		// 添加 SLO 服务
		if idpConfig.SLOURL != "" {
			idpDescriptor.SingleLogoutServices = []saml.Endpoint{
				{
					Binding:  saml.HTTPRedirectBinding,
					Location: idpConfig.SLOURL,
				},
			}
		}

		// 添加证书
		if idpConfig.Certificate != "" {
			idpCertificate, err := parseCertificate(idpConfig.Certificate)
			if err != nil {
				return nil, fmt.Errorf("parse IdP certificate failed: %w", err)
			}
			idpDescriptor.KeyDescriptors = []saml.KeyDescriptor{
				{
					Use: "signing",
					KeyInfo: saml.KeyInfo{
						X509Data: saml.X509Data{
							X509Certificates: []saml.X509Certificate{
								{
									Data: certificateToBase64(idpCertificate),
								},
							},
						},
					},
				},
			}
		}

		sp.IDPMetadata = &saml.EntityDescriptor{
			EntityID:          idpConfig.EntityID,
			IDPSSODescriptors: []saml.IDPSSODescriptor{idpDescriptor},
		}
	}

	return &SAMLServiceProvider{sp: sp}, nil
}

// GetServiceProvider 获取底层 ServiceProvider 实例
func (p *SAMLServiceProvider) GetServiceProvider() *saml.ServiceProvider {
	return p.sp
}

// GenerateMetadata 生成 SP 元数据
func (p *SAMLServiceProvider) GenerateMetadata() (string, error) {
	metadata := p.sp.Metadata()
	data, err := xml.Marshal(metadata)
	if err != nil {
		return "", fmt.Errorf("marshal metadata failed: %w", err)
	}
	return string(data), nil
}

// ParseIdPMetadata 解析 IdP 元数据
func ParseIdPMetadata(metadataXML string) (*IdPConfig, error) {
	entityDescriptor := &saml.EntityDescriptor{}
	if err := xml.Unmarshal([]byte(metadataXML), entityDescriptor); err != nil {
		return nil, fmt.Errorf("parse metadata failed: %w", err)
	}

	if len(entityDescriptor.IDPSSODescriptors) == 0 {
		return nil, ErrSAMLMetadataInvalid
	}

	idpDescriptor := entityDescriptor.IDPSSODescriptors[0]

	// 获取 SSO URL
	var ssoURL string
	for _, service := range idpDescriptor.SingleSignOnServices {
		if service.Binding == saml.HTTPRedirectBinding || service.Binding == saml.HTTPPostBinding {
			ssoURL = service.Location
			break
		}
	}

	if ssoURL == "" {
		return nil, ErrSAMLMetadataInvalid
	}

	// 获取 SLO URL（可选）
	var sloURL string
	for _, service := range idpDescriptor.SingleLogoutServices {
		if service.Binding == saml.HTTPRedirectBinding || service.Binding == saml.HTTPPostBinding {
			sloURL = service.Location
			break
		}
	}

	// 获取证书
	var certificate string
	if len(idpDescriptor.KeyDescriptors) > 0 && len(idpDescriptor.KeyDescriptors[0].KeyInfo.X509Data.X509Certificates) > 0 {
		certData := idpDescriptor.KeyDescriptors[0].KeyInfo.X509Data.X509Certificates[0].Data
		certificate = "-----BEGIN CERTIFICATE-----\n" + certData + "\n-----END CERTIFICATE-----"
	}

	return &IdPConfig{
		EntityID:    entityDescriptor.EntityID,
		SSOURL:      ssoURL,
		SLOURL:      sloURL,
		Certificate: certificate,
	}, nil
}

// GetAuthnRequest 生成 AuthnRequest
func (p *SAMLServiceProvider) GetAuthnRequest(relayState string) (*saml.AuthnRequest, string, error) {
	// 获取 IdP SSO URL
	idpSSOURL := p.sp.GetSSOBindingLocation(saml.HTTPRedirectBinding)
	if idpSSOURL == "" {
		return nil, "", fmt.Errorf("IdP SSO URL not found")
	}

	req, err := p.sp.MakeAuthenticationRequest(idpSSOURL, saml.HTTPRedirectBinding, saml.HTTPRedirectBinding)
	if err != nil {
		return nil, "", fmt.Errorf("make authentication request failed: %w", err)
	}

	// 生成重定向 URL
	redirectURL, err := req.Redirect(relayState, p.sp)
	if err != nil {
		return nil, "", fmt.Errorf("make redirect URL failed: %w", err)
	}

	return req, redirectURL.String(), nil
}

// ValidateResponse 验证 SAML Response
func (p *SAMLServiceProvider) ValidateResponse(ctx context.Context, response *saml.Response) error {
	// 验证 Audience
	if err := p.validateAudience(response); err != nil {
		return err
	}

	// 验证时间
	if err := p.validateTime(response); err != nil {
		return err
	}

	// 验证 Destination
	if err := p.validateDestination(response); err != nil {
		return err
	}

	return nil
}

// validateAudience 验证 Audience
func (p *SAMLServiceProvider) validateAudience(response *saml.Response) error {
	if response.Assertion == nil {
		return ErrInvalidSAMLResponse
	}
	if response.Assertion.Conditions == nil {
		return nil
	}
	for _, audience := range response.Assertion.Conditions.AudienceRestrictions {
		if audience.Audience.Value != p.sp.EntityID {
			return ErrSAMLAudienceInvalid
		}
	}
	return nil
}

// validateTime 验证时间
func (p *SAMLServiceProvider) validateTime(response *saml.Response) error {
	if response.Assertion == nil {
		return ErrInvalidSAMLResponse
	}

	now := time.Now()
	maxClockSkew := 5 * time.Minute

	if response.Assertion.IssueInstant.Add(maxClockSkew).Before(now) {
		return ErrSAMLTimeInvalid
	}

	if response.Assertion.Conditions != nil {
		if response.Assertion.Conditions.NotOnOrAfter.Add(-maxClockSkew).Before(now) {
			return ErrSAMLAssertionExpired
		}
	}
	return nil
}

// validateDestination 验证 Destination
func (p *SAMLServiceProvider) validateDestination(response *saml.Response) error {
	if response.Destination != "" && response.Destination != p.sp.AcsURL.String() {
		return ErrSAMLDestinationInvalid
	}
	return nil
}

// 辅助函数

// parseCertificate 解析 PEM 格式证书
func parseCertificate(pemData string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing certificate")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}

	return cert, nil
}

// parsePrivateKey 解析 PEM 格式私钥
func parsePrivateKey(pemData string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing private key")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// 尝试 PKCS8 格式
		keyInterface, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		key, ok := keyInterface.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA private key")
		}
		return key, nil
	}

	return key, nil
}

// certificateToBase64 将证书转换为 Base64 字符串
func certificateToBase64(cert *x509.Certificate) string {
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: cert.Raw,
	}))
}