package webauthn

import (
	"time"
)

// Credential WebAuthN 凭证模型
type Credential struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	CredentialID    string    `json:"credential_id"` // WebAuthN Credential ID (base64url)
	PublicKey       string    `json:"public_key"`    // COSE format public key
	SignCount       int64     `json:"sign_count"`
	AAGUID          string    `json:"aaguid"`
	CredentialType  string    `json:"credential_type"`
	Transports      []string  `json:"transports,omitempty"`
	DisplayName     string    `json:"display_name,omitempty"`
	Flags           int32     `json:"flags"`
	Status          int32     `json:"status"`
	LastUsedAt      *time.Time `json:"last_used_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Challenge WebAuthN 挑战模型
type Challenge struct {
	ID                  int64     `json:"id"`
	UserID              int64     `json:"user_id"`
	SessionID           *int64    `json:"session_id,omitempty"`
	ChallengeType       string    `json:"challenge_type"` // registration / authentication
	Challenge           string    `json:"challenge"`
	SessionData         string    `json:"session_data"` // JSON format
	UserVerification    string    `json:"user_verification"`
	AuthenticatorSelection *string `json:"authenticator_selection,omitempty"`
	ResidentKey         bool      `json:"resident_key"`
	Origin              *string   `json:"origin,omitempty"`
	Status              string    `json:"status"`
	ExpiresAt           time.Time `json:"expires_at"`
	CompletedAt         *time.Time `json:"completed_at,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

// ClientData WebAuthN 客户端数据
type ClientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

// AttestationResponse 认证器响应
type AttestationResponse struct {
	AuthData     []byte `json:"authData"`
	Format       string `json:"fmt"`
	AttStatement map[string]interface{} `json:"attStmt,omitempty"`
}

// AuthenticatorData 认证器数据结构
type AuthenticatorData struct {
	RPIDHash                  []byte
	Flags                     byte
	SignCount                 uint32
	AttestedCredentialData    *AttestedCredentialData
	Extensions                map[string]interface{}
}

// AttestedCredentialData 已认证凭证数据
type AttestedCredentialData struct {
	AAGUID            []byte
	CredentialID      []byte
	CredentialPublicKey []byte
}

// Flags 定义
const (
	FlagUP = 0x01 // User Present
	FlagUV = 0x04 // User Verified
	FlagBE = 0x08 // Backup Eligibility
	FlagBS = 0x10 // Backup State
	FlagAT = 0x40 // Attested Credential Data
	FlagED = 0x80 // Extension Data
)

// 挑战类型
const (
	ChallengeTypeRegistration   = "registration"
	ChallengeTypeAuthentication = "authentication"
)

// 用户验证要求
const (
	UserVerificationRequired   = "required"
	UserVerificationPreferred  = "preferred"
	UserVerificationDiscouraged = "discouraged"
)

// 认证器类型
const (
	AuthenticatorTypePlatform       = "platform"
	AuthenticatorTypeCrossPlatform  = "cross-platform"
)

// 凭证状态
const (
	CredentialStatusEnabled  = 1
	CredentialStatusDisabled = 0
)