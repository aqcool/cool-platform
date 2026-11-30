package conf

// SAML SAML configuration
type SAML struct {
	Sp       *SAMLSp       `json:"sp" yaml:"sp"`
	Session  *SAMLSession  `json:"session" yaml:"session"`
	Security *SAMLSecurity `json:"security" yaml:"security"`
}

// SAMLSp SAML Service Provider configuration
type SAMLSp struct {
	EntityId        string `json:"entity_id" yaml:"entity_id"`               // SP Entity ID
	AcsUrl          string `json:"acs_url" yaml:"acs_url"`                   // Assertion Consumer Service URL
	SlsUrl          string `json:"sls_url" yaml:"sls_url"`                   // Single Logout Service URL
	MetadataUrl     string `json:"metadata_url" yaml:"metadata_url"`         // Metadata URL
	CertificatePath string `json:"certificate_path" yaml:"certificate_path"` // SP 证书路径
	PrivateKeyPath  string `json:"private_key_path" yaml:"private_key_path"` // SP 私钥路径
}

// SAMLSession SAML session configuration
type SAMLSession struct {
	Lifetime int64 `json:"lifetime" yaml:"lifetime"` // 会话有效期(秒)，默认 28800
}

// SAMLSecurity SAML security configuration
type SAMLSecurity struct {
	WantSignedAssertion bool  `json:"want_signed_assertion" yaml:"want_signed_assertion"` // 是否要求签名断言
	WantSignedResponse  bool  `json:"want_signed_response" yaml:"want_signed_response"`   // 是否要求签名响应
	AllowIdpInitiated   bool  `json:"allow_idp_initiated" yaml:"allow_idp_initiated"`    // 是否允许 IdP 发起的 SSO
	MaxClockSkew        int64 `json:"max_clock_skew" yaml:"max_clock_skew"`              // 最大时钟偏差(秒)
}
