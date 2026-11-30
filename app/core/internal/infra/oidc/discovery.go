package oidc

import (
	"encoding/json"
	"net/http"
)

// DiscoveryDocument OIDC Discovery 文档
// https://openid.net/specs/openid-connect-discovery-1_0.html
type DiscoveryDocument struct {
	// Issuer 标识符
	Issuer string `json:"issuer"`

	// 授权端点
	AuthorizationEndpoint string `json:"authorization_endpoint"`

	// Token 端点
	TokenEndpoint string `json:"token_endpoint"`

	// UserInfo 端点
	UserInfoEndpoint string `json:"userinfo_endpoint"`

	// JWKS 端点
	JWKSURI string `json:"jwks_uri"`

	// 注册端点（可选）
	RegistrationEndpoint string `json:"registration_endpoint,omitempty"`

	// 吊销端点
	RevocationEndpoint string `json:"revocation_endpoint,omitempty"`

	// 内省端点
	IntrospectionEndpoint string `json:"introspection_endpoint,omitempty"`

	// 结束会话端点（可选）
	EndSessionEndpoint string `json:"end_session_endpoint,omitempty"`

	// 支持的响应类型
	ResponseTypesSupported []string `json:"response_types_supported"`

	// 支持的响应模式
	ResponseModesSupported []string `json:"response_modes_supported,omitempty"`

	// 支持的授权类型
	GrantTypesSupported []string `json:"grant_types_supported"`

	// 支持的 Subject 类型
	SubjectTypesSupported []string `json:"subject_types_supported"`

	// 支持的 ID Token 签名算法
	IDTokenSigningAlgValuesSupported []string `json:"id_token_signing_alg_values_supported"`

	// 支持的 UserInfo 签名算法
	UserInfoSigningAlgValuesSupported []string `json:"userinfo_signing_alg_values_supported,omitempty"`

	// 支持的 Token 端点认证方法
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported,omitempty"`

	// 支持的 Token 端点认证签名算法
	TokenEndpointAuthSigningAlgValuesSupported []string `json:"token_endpoint_auth_signing_alg_values_supported,omitempty"`

	// 支持的 scopes
	ScopesSupported []string `json:"scopes_supported"`

	// 支持的 claims
	ClaimsSupported []string `json:"claims_supported"`

	// 支持的 claim 类型
	ClaimTypesSupported []string `json:"claim_types_supported,omitempty"`

	// 是否支持 claims 参数
	ClaimsParameterSupported bool `json:"claims_parameter_supported,omitempty"`

	// 支持的请求参数
	RequestParameterSupported bool `json:"request_parameter_supported,omitempty"`

	// 支持的 request_uri 参数
	RequestURIParameterSupported bool `json:"request_uri_parameter_supported,omitempty"`

	// 是否需要 request_uri 注册
	RequireRequestURIRegistration bool `json:"require_request_uri_registration,omitempty"`

	// 支持的代码挑战方法（PKCE）
	CodeChallengeMethodsSupported []string `json:"code_challenge_methods_supported,omitempty"`

	// 服务文档
	ServiceDocumentation string `json:"service_documentation,omitempty"`

	// OP Policy URI
	OpPolicyURI string `json:"op_policy_uri,omitempty"`

	// OP Terms of Service URI
	OpTosURI string `json:"op_tos_uri,omitempty"`
}

// DiscoveryHandler Discovery 端点处理器
type DiscoveryHandler struct {
	provider *OIDCProvider
}

// NewDiscoveryHandler 创建 Discovery 处理器
func NewDiscoveryHandler(provider *OIDCProvider) *DiscoveryHandler {
	return &DiscoveryHandler{
		provider: provider,
	}
}

// ServeHTTP 处理 Discovery 请求
// GET /.well-known/openid-configuration
func (h *DiscoveryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 获取 Discovery 文档
	doc := h.provider.GetDiscoveryDocument()

	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400") // 缓存 24 小时
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 返回 Discovery 文档
	_ = json.NewEncoder(w).Encode(doc)
}

// GetDiscoveryDocument 获取 Discovery 文档
func (p *OIDCProvider) GetDiscoveryDocument() *DiscoveryDocument {
	baseURL := p.issuer

	return &DiscoveryDocument{
		Issuer:                p.issuer,
		AuthorizationEndpoint: baseURL + "/oauth/authorize",
		TokenEndpoint:         baseURL + "/oauth/token",
		UserInfoEndpoint:      baseURL + "/oauth/userinfo",
		JWKSURI:               baseURL + "/oauth/jwks",
		RevocationEndpoint:    baseURL + "/oauth/revoke",
		IntrospectionEndpoint: baseURL + "/oauth/introspect",
		EndSessionEndpoint:    baseURL + "/oauth/logout",

		// 支持的响应类型
		ResponseTypesSupported: []string{
			"code",          // 授权码
			"token",         // 隐式授权
			"id_token",      // OIDC 隐式授权
			"code id_token", // 混合流程
		},

		// 支持的响应模式
		ResponseModesSupported: []string{
			"query",
			"fragment",
			"form_post",
		},

		// 支持的授权类型
		GrantTypesSupported: []string{
			"authorization_code",
			"refresh_token",
			"client_credentials",
		},

		// 支持的 Subject 类型
		SubjectTypesSupported: []string{
			"public",
		},

		// 支持的 ID Token 签名算法
		IDTokenSigningAlgValuesSupported: []string{
			"RS256",
			"HS256",
		},

		// 支持的 Token 端点认证方法
		TokenEndpointAuthMethodsSupported: []string{
			"client_secret_basic",
			"client_secret_post",
		},

		// 支持的 scopes
		ScopesSupported: []string{
			"openid",
			"profile",
			"email",
			"phone",
			"address",
			"offline_access",
		},

		// 支持的 claims
		ClaimsSupported: []string{
			"iss",
			"sub",
			"aud",
			"exp",
			"iat",
			"auth_time",
			"nonce",
			"acr",
			"amr",
			"azp",
			"name",
			"given_name",
			"family_name",
			"middle_name",
			"nickname",
			"preferred_username",
			"profile",
			"picture",
			"website",
			"email",
			"email_verified",
			"gender",
			"birthdate",
			"zoneinfo",
			"locale",
			"phone_number",
			"phone_number_verified",
			"address",
			"updated_at",
		},

		// 支持的 claim 类型
		ClaimTypesSupported: []string{
			"normal",
		},

		// 支持 PKCE（仅 S256，plain 方法已被 OAuth 2.1 禁止）
		CodeChallengeMethodsSupported: []string{
			"S256",
		},

		// 其他配置
		ClaimsParameterSupported:         false,
		RequestParameterSupported:        false,
		RequestURIParameterSupported:     false,
		RequireRequestURIRegistration:    false,
	}
}