package biz

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
	TokenTypeClient  = "client"

	TokenFamilyRequired = "required"
	TokenFamilyNone     = "none"

	KeyTypeJWT   KeyType = "jwt"
	KeyTypeOIDC  KeyType = "oidc"
	KeyTypeOAuth KeyType = "oauth"

	AlgorithmRS256 Algorithm = "RS256"
	AlgorithmRS384 Algorithm = "RS384"
	AlgorithmRS512 Algorithm = "RS512"
	AlgorithmES256 Algorithm = "ES256"
	AlgorithmES384 Algorithm = "ES384"
	AlgorithmES512 Algorithm = "ES512"
)

type KeyType string

type Algorithm string

// SigningKey 是 Core 持久化的签名密钥领域模型。PEM 编解码与生成由 Data 负责。
type SigningKey struct {
	ID           int64
	TenantID     int64
	Type         KeyType
	Algorithm    Algorithm
	KeyID        string
	PrivateKey   any
	PublicKey    any
	PublicKeyPEM string
	Sequence     int32
	CreatedAt    time.Time
	ExpiresAt    *time.Time
	RevokedAt    *time.Time
	Status       int32
	IsActive     bool
}

type JWK struct {
	KeyType   string `json:"kty"`
	KeyID     string `json:"kid,omitempty"`
	Algorithm string `json:"alg,omitempty"`
	Use       string `json:"use,omitempty"`
	N         string `json:"n,omitempty"`
	E         string `json:"e,omitempty"`
	X         string `json:"x,omitempty"`
	Y         string `json:"y,omitempty"`
	Crv       string `json:"crv,omitempty"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type CertificateRepo interface {
	GetOrCreateActiveKey(context.Context, int64, KeyType) (*SigningKey, error)
	GetAllActiveKeys(context.Context, int64, KeyType) ([]*SigningKey, error)
	GetJWKS(context.Context, int64, KeyType) (*JWKS, error)
	ListKeys(context.Context, int64, KeyType) ([]*SigningKey, error)
	RotateKey(context.Context, int64, KeyType, Algorithm, time.Duration) (*SigningKey, error)
	Revoke(context.Context, int64) error
}

// TokenRevocationRepo 是 Biz 对 Redis 吊销状态的唯一写入边界。Gateway 仅复用相同 key 契约读取。
type TokenRevocationRepo interface {
	Revoke(context.Context, string, time.Time) error
	IsRevoked(context.Context, string) (bool, error)
	RevokeUser(context.Context, int64) error
	IsUserRevoked(context.Context, int64, time.Time) (bool, error)
	FamilyForRefresh(context.Context, string) (string, bool, error)
	FamilyForSession(context.Context, int64) (string, bool, error)
	SessionForFamily(context.Context, string) (int64, bool, error)
	MarkSessionActivityThrottled(context.Context, int64, time.Duration) (bool, error)
	MarkRotated(context.Context, string, string, string, int64, time.Time, time.Time, time.Time) (bool, error)
	RotatedTo(context.Context, string) (string, error)
	RevokeFamily(context.Context, string, time.Time) error
	RevokeFamilyAndTokens(context.Context, string, time.Time, map[string]time.Time) error
	IsFamilyRevoked(context.Context, string) (bool, error)
	AcquireRefreshLock(context.Context, string, time.Duration) (string, bool, error)
	ReleaseRefreshLock(context.Context, string, string) error
	RegisterTokenPair(context.Context, TokenPairRegistration) (bool, error)
	TrackUserToken(context.Context, int64, time.Time, time.Time, time.Time) (bool, error)
	RefreshForAccess(context.Context, string) (string, time.Time, error)
}

// TokenPairRegistration 将一对用户令牌登记到吊销索引。GrantIssuedAt 是产生
// 这对令牌的原始凭据时间：刷新令牌用旧 refresh 的 iat，授权码用创建时间，
// 新登录则用本次认证后签发令牌的时间。TokenIssuedAt 单独保留新 JWT 的 iat，
// 用于避免秒级兼容 cutoff 接受一个 Gateway 随后必然拒绝的同秒令牌。
type TokenPairRegistration struct {
	UserID           int64
	SessionID        int64
	AccessJTI        string
	RefreshJTI       string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	GrantIssuedAt    time.Time
	TokenIssuedAt    time.Time
}

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	AccessJTI        string
	RefreshJTI       string
	IssuedAt         time.Time
	ExpiresAt        time.Time
	RefreshExpiresAt time.Time
}

type OAuthToken struct {
	ID                   int64
	TenantID             int64
	ClientID             string
	UserID               *int64
	AccessTokenJTI       string
	AccessTokenHash      string
	RefreshTokenJTI      *string
	RefreshTokenHash     *string
	PreviousRefreshJTI   *string
	TokenType            string
	Scope                string
	Audience             []string
	Nonce                string
	AuthMethods          []string
	AuthTime             *time.Time
	SessionID            *int64
	AccessExpiresAt      time.Time
	RefreshExpiresAt     *time.Time
	RefreshIdleExpiresAt *time.Time
	LastUsedAt           *time.Time
	Status               string
	RevokedAt            *time.Time
	RevokeReason         string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type OAuthTokenRepo interface {
	Create(context.Context, *OAuthToken) error
	GetByAccessJTI(context.Context, string) (*OAuthToken, error)
	GetByRefreshJTI(context.Context, string) (*OAuthToken, error)
	Revoke(context.Context, string, string) error
	RevokeByFamily(context.Context, string, string) error
	ListActiveByUserAndClient(context.Context, int64, string) ([]*OAuthToken, error)
	ListActiveClientIDsByUser(context.Context, int64) ([]string, error)
	RevokeByUserAndClient(context.Context, int64, string, string) error
	UpdateRotation(context.Context, string, string) error
	DeleteExpired(context.Context) (int, error)
}

type TokenClaims struct {
	UserID     int64  `json:"uid,omitempty"`
	TenantID   int64  `json:"tid,omitempty"`
	IsSuper    bool   `json:"is_super,omitempty"`
	Type       string `json:"typ,omitempty"`
	Scope      string `json:"scp,omitempty"`
	ClientID   string `json:"cid,omitempty"`
	FamilyMode string `json:"fam,omitempty"`
	ActSub     int64  `json:"act,omitempty"`
	jwt.RegisteredClaims
}

// Tokens 是 Core 唯一的 JWT 签发与解析组件。
type Tokens struct {
	mu         sync.RWMutex
	repo       CertificateRepo
	privateKey *rsa.PrivateKey
	publicKeys map[string]*rsa.PublicKey
	keyID      string
	accessTTL  time.Duration
	refreshTTL time.Duration
	issuer     string
	audience   []string
}

func NewTokens(repo CertificateRepo, cfg *conf.Auth) (*Tokens, error) {
	key, err := repo.GetOrCreateActiveKey(context.Background(), 0, KeyTypeJWT)
	if err != nil {
		return nil, fmt.Errorf("获取 JWT 签名密钥: %w", err)
	}
	privateKey, err := validateJWTSigningKey(key)
	if err != nil {
		return nil, err
	}
	keys, err := repo.GetAllActiveKeys(context.Background(), 0, KeyTypeJWT)
	if err != nil {
		return nil, fmt.Errorf("获取 JWT 验证密钥: %w", err)
	}
	publicKeys := make(map[string]*rsa.PublicKey, len(keys))
	for _, candidate := range keys {
		publicKey, err := validateJWTVerificationKey(candidate)
		if err != nil {
			return nil, err
		}
		if _, exists := publicKeys[candidate.KeyID]; exists {
			return nil, fmt.Errorf("JWT 验证密钥 kid 重复: %s", candidate.KeyID)
		}
		publicKeys[candidate.KeyID] = publicKey
	}
	if _, ok := publicKeys[key.KeyID]; !ok {
		return nil, fmt.Errorf("当前 JWT 签名密钥不在有效验证密钥集合中")
	}
	accessTTL := 12 * time.Hour
	refreshTTL := 7 * 24 * time.Hour
	if cfg.AccessTokenExpire > 0 {
		accessTTL = time.Duration(cfg.AccessTokenExpire) * time.Minute
	}
	if cfg.RefreshTokenExpire > 0 {
		refreshTTL = time.Duration(cfg.RefreshTokenExpire) * 24 * time.Hour
	}
	audience := append([]string(nil), cfg.Audience...)
	if len(audience) == 0 {
		audience = []string{"kratos-api"}
	}
	issuer := strings.TrimSpace(cfg.Issuer)
	if issuer == "" {
		issuer = "kratos"
	}
	return &Tokens{
		repo:       repo,
		privateKey: privateKey,
		publicKeys: publicKeys,
		keyID:      key.KeyID,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		issuer:     issuer,
		audience:   audience,
	}, nil
}

// Reload 从证书仓库重新加载当前活跃 JWT 签名私钥与全部有效验签公钥，实现密钥轮换零重启热切换。
func (t *Tokens) Reload(ctx context.Context) error {
	if t == nil || t.repo == nil {
		return nil
	}
	key, err := t.repo.GetOrCreateActiveKey(ctx, 0, KeyTypeJWT)
	if err != nil {
		return fmt.Errorf("重新加载 JWT 签名密钥: %w", err)
	}
	privateKey, err := validateJWTSigningKey(key)
	if err != nil {
		return err
	}
	keys, err := t.repo.GetAllActiveKeys(ctx, 0, KeyTypeJWT)
	if err != nil {
		return fmt.Errorf("重新加载 JWT 验证密钥: %w", err)
	}
	publicKeys := make(map[string]*rsa.PublicKey, len(keys))
	for _, candidate := range keys {
		publicKey, err := validateJWTVerificationKey(candidate)
		if err != nil {
			return err
		}
		publicKeys[candidate.KeyID] = publicKey
	}
	if _, ok := publicKeys[key.KeyID]; !ok {
		return fmt.Errorf("当前 JWT 签名密钥不在有效验证密钥集合中")
	}
	t.mu.Lock()
	t.privateKey = privateKey
	t.publicKeys = publicKeys
	t.keyID = key.KeyID
	t.mu.Unlock()
	return nil
}

func (t *Tokens) IssueUser(userID, tenantID int64, isSuper bool) (*TokenPair, error) {
	return t.issueUser(userID, tenantID, isSuper, "", "", t.accessTTL, t.refreshTTL, true)
}

// IssueImpersonation 签发管理员身份模拟专用受限短期 Access Token（无 Refresh Token、不可升权、带 act 操作者标识）。
func (t *Tokens) IssueImpersonation(actorID, targetUserID, targetTenantID int64, ttl time.Duration) (*TokenPair, error) {
	if ttl <= 0 || ttl > 30*time.Minute {
		ttl = 15 * time.Minute
	}
	now := time.Now()
	jti := uuid.NewString()
	expiresAt := now.Add(ttl)
	access, err := t.sign(TokenClaims{
		UserID:           targetUserID,
		TenantID:         targetTenantID,
		IsSuper:          false,
		Type:             TokenTypeAccess,
		FamilyMode:       TokenFamilyNone,
		ActSub:           actorID,
		RegisteredClaims: t.registered(jti, fmt.Sprintf("%d", targetUserID), now, expiresAt),
	})
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken: access,
		AccessJTI:   jti,
		IssuedAt:    now,
		ExpiresAt:   expiresAt,
	}, nil
}

func (t *Tokens) IssueOAuthUser(userID, tenantID int64, isSuper bool, scopes []string, clientID string, accessTTL, refreshTTL time.Duration) (*TokenPair, error) {
	return t.issueOAuthUser(userID, tenantID, isSuper, scopes, clientID, accessTTL, refreshTTL, true)
}

func (t *Tokens) IssueOAuthUserAccess(userID, tenantID int64, isSuper bool, scopes []string, clientID string, accessTTL time.Duration) (*TokenPair, error) {
	return t.issueOAuthUser(userID, tenantID, isSuper, scopes, clientID, accessTTL, 0, false)
}

func (t *Tokens) issueOAuthUser(userID, tenantID int64, isSuper bool, scopes []string, clientID string, accessTTL, refreshTTL time.Duration, withRefresh bool) (*TokenPair, error) {
	if err := authn.ValidateScopes(scopes); err != nil {
		return nil, fmt.Errorf("OAuth 用户令牌 scope 无效: %w", err)
	}
	if strings.TrimSpace(clientID) == "" {
		return nil, fmt.Errorf("OAuth 用户令牌缺少 client ID")
	}
	if accessTTL <= 0 {
		accessTTL = t.accessTTL
	}
	if withRefresh && refreshTTL <= 0 {
		refreshTTL = t.refreshTTL
	}
	return t.issueUser(userID, tenantID, isSuper, strings.Join(scopes, " "), clientID, accessTTL, refreshTTL, withRefresh)
}

func (t *Tokens) issueUser(userID, tenantID int64, isSuper bool, scope, clientID string, accessTTL, refreshTTL time.Duration, withRefresh bool) (*TokenPair, error) {
	now := time.Now()
	accessJTI := uuid.NewString()
	accessExpiresAt := now.Add(accessTTL)
	familyMode := TokenFamilyNone
	if withRefresh {
		familyMode = TokenFamilyRequired
	}
	access, err := t.sign(TokenClaims{
		UserID: userID, TenantID: tenantID, IsSuper: isSuper, Type: TokenTypeAccess, Scope: scope, ClientID: clientID, FamilyMode: familyMode,
		RegisteredClaims: t.registered(accessJTI, "user", now, accessExpiresAt),
	})
	if err != nil {
		return nil, err
	}
	pair := &TokenPair{AccessToken: access, AccessJTI: accessJTI, IssuedAt: now, ExpiresAt: accessExpiresAt}
	if !withRefresh {
		return pair, nil
	}
	refreshJTI := uuid.NewString()
	refreshExpiresAt := now.Add(refreshTTL)
	refresh, err := t.sign(TokenClaims{
		UserID: userID, TenantID: tenantID, IsSuper: isSuper, Type: TokenTypeRefresh, Scope: scope, ClientID: clientID, FamilyMode: TokenFamilyRequired,
		RegisteredClaims: t.registered(refreshJTI, "user", now, refreshExpiresAt),
	})
	if err != nil {
		return nil, err
	}
	pair.RefreshToken = refresh
	pair.RefreshJTI = refreshJTI
	pair.RefreshExpiresAt = refreshExpiresAt
	return pair, nil
}

func (t *Tokens) IssueOAuthClient(clientID string, tenantID int64, scopes []string, ttl time.Duration) (*TokenPair, error) {
	if err := (authn.Claims{
		SubjectType: authn.SubjectOAuthClient,
		SubjectID:   clientID,
		TenantID:    tenantID,
		Scopes:      scopes,
	}).Validate(); err != nil {
		return nil, fmt.Errorf("OAuth 客户端令牌身份无效: %w", err)
	}
	if ttl <= 0 {
		ttl = t.accessTTL
	}
	now := time.Now()
	jti := uuid.NewString()
	expiresAt := now.Add(ttl)
	access, err := t.sign(TokenClaims{
		TenantID: tenantID, Type: TokenTypeClient, Scope: strings.Join(scopes, " "), ClientID: clientID,
		RegisteredClaims: t.registered(jti, clientID, now, expiresAt),
	})
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, AccessJTI: jti, IssuedAt: now, ExpiresAt: expiresAt}, nil
}

func (t *Tokens) registered(jti, subject string, issuedAt, expiresAt time.Time) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		ID: jti, Issuer: t.issuer, Subject: subject, Audience: append([]string(nil), t.audience...),
		IssuedAt: jwt.NewNumericDate(issuedAt), NotBefore: jwt.NewNumericDate(issuedAt), ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
}

func (t *Tokens) sign(claims TokenClaims) (string, error) {
	t.mu.RLock()
	keyID := t.keyID
	privateKey := t.privateKey
	t.mu.RUnlock()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyID
	return token.SignedString(privateKey)
}

func (t *Tokens) Parse(raw string) (*TokenClaims, error) {
	claims := new(TokenClaims)
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodRS256 {
			return nil, ErrInvalidToken
		}
		kid, ok := token.Header["kid"].(string)
		if !ok || kid == "" {
			return nil, ErrInvalidToken
		}
		t.mu.RLock()
		publicKey, ok := t.publicKeys[kid]
		t.mu.RUnlock()
		if !ok {
			return nil, ErrInvalidToken
		}
		return publicKey, nil
	}, jwt.WithIssuer(t.issuer), jwt.WithAudience(t.audience...), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid || claims.ID == "" || claims.IssuedAt == nil || claims.NotBefore == nil || claims.ExpiresAt == nil {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (t *Tokens) ParseAccess(raw string) (*TokenClaims, error) {
	claims, err := t.Parse(raw)
	if err != nil || claims.Type != TokenTypeAccess ||
		(claims.FamilyMode != "" && claims.FamilyMode != TokenFamilyRequired && claims.FamilyMode != TokenFamilyNone) {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (t *Tokens) ParseRefresh(raw string) (*TokenClaims, error) {
	claims, err := t.Parse(raw)
	// 空值兼容重构前已签发的 refresh token；新签发 token 必须声明 required。
	if err != nil || claims.Type != TokenTypeRefresh ||
		(claims.FamilyMode != "" && claims.FamilyMode != TokenFamilyRequired) {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (t *Tokens) AccessTTL() time.Duration { return t.accessTTL }

func (t *Tokens) RefreshTTL() time.Duration { return t.refreshTTL }

func (t *Tokens) Issuer() string { return t.issuer }

func validateJWTSigningKey(key *SigningKey) (*rsa.PrivateKey, error) {
	if key == nil || key.Algorithm != AlgorithmRS256 || strings.TrimSpace(key.KeyID) == "" {
		return nil, fmt.Errorf("JWT 签名密钥必须是带 kid 的 RS256 密钥")
	}
	privateKey, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok || privateKey.N.BitLen() < 2048 {
		return nil, fmt.Errorf("JWT 签名私钥必须是至少 2048 位的 RSA 密钥")
	}
	if err := privateKey.Validate(); err != nil {
		return nil, fmt.Errorf("JWT 签名私钥无效: %w", err)
	}
	publicKey, ok := key.PublicKey.(*rsa.PublicKey)
	if !ok || publicKey.N.BitLen() < 2048 || publicKey.E != privateKey.E || publicKey.N.Cmp(privateKey.N) != 0 {
		return nil, fmt.Errorf("JWT 签名密钥的公私钥不匹配")
	}
	return privateKey, nil
}

func validateJWTVerificationKey(key *SigningKey) (*rsa.PublicKey, error) {
	if key == nil || key.Algorithm != AlgorithmRS256 || strings.TrimSpace(key.KeyID) == "" {
		return nil, fmt.Errorf("JWT 验证密钥必须是带 kid 的 RS256 密钥")
	}
	publicKey, ok := key.PublicKey.(*rsa.PublicKey)
	if !ok || publicKey.N.BitLen() < 2048 || publicKey.E < 3 {
		return nil, fmt.Errorf("JWT 验证公钥必须是至少 2048 位的 RSA 密钥")
	}
	return publicKey, nil
}

func (c *TokenClaims) Scopes() []string { return strings.Fields(c.Scope) }

func EncodePrivateKeyPEM(key *SigningKey) (string, error) {
	switch privateKey := key.PrivateKey.(type) {
	case *rsa.PrivateKey:
		return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})), nil
	case *ecdsa.PrivateKey:
		der, err := x509.MarshalECPrivateKey(privateKey)
		if err != nil {
			return "", err
		}
		return string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})), nil
	default:
		return "", fmt.Errorf("不支持的私钥类型")
	}
}

func EncodePublicKeyPEM(key *SigningKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(key.PublicKey)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), nil
}

func ParsePEMKeyPair(privatePEM, publicPEM string, algorithm Algorithm) (any, any, error) {
	privateBlock, _ := pem.Decode([]byte(privatePEM))
	publicBlock, _ := pem.Decode([]byte(publicPEM))
	if privateBlock == nil || publicBlock == nil {
		return nil, nil, fmt.Errorf("密钥 PEM 格式无效")
	}
	var privateKey any
	var err error
	switch algorithm {
	case AlgorithmRS256, AlgorithmRS384, AlgorithmRS512:
		privateKey, err = x509.ParsePKCS1PrivateKey(privateBlock.Bytes)
	case AlgorithmES256, AlgorithmES384, AlgorithmES512:
		privateKey, err = x509.ParseECPrivateKey(privateBlock.Bytes)
	default:
		return nil, nil, fmt.Errorf("不支持的签名算法 %s", algorithm)
	}
	if err != nil {
		return nil, nil, err
	}
	publicKey, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	return privateKey, publicKey, err
}

func PKCES256(verifier string) string {
	digest := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(digest[:])
}
