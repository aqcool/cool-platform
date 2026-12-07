package authn

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// HeaderInternalToken 是网关与微服务之间、微服务之间传递内部短 JWT 的专用请求头。
	// 独立于外部 Authorization 头，防止外部客户端凭据绕过网关直接混入下游服务。
	HeaderInternalToken = "X-Internal-Token"

	// InternalSecretEnv 为内部 JWT 签发与验签共享密钥的环境变量名。
	// 生产部署必须显式配置强随机密钥，且严禁与对外用户登录 JWT 密钥复用。
	InternalSecretEnv = "COOL_INTERNAL_JWT_SECRET"

	// DefaultInternalTokenTTL 为内部短 JWT 的默认有效期。
	DefaultInternalTokenTTL = 60 * time.Second

	internalTokenIssuer = "cool-platform-internal"
)

type internalJWTClaims struct {
	SubjectType SubjectType `json:"st"`
	ClientID    string      `json:"cid,omitempty"`
	UserID      int64       `json:"uid,omitempty"`
	TenantID    int64       `json:"tid,omitempty"`
	IsSuper     bool        `json:"sup,omitempty"`
	Scopes      []string    `json:"scp,omitempty"`
	TokenID     string      `json:"tok_jti,omitempty"`
	TokenExp    int64       `json:"tok_exp,omitempty"`
	jwt.RegisteredClaims
}

// InternalTokenCodec 负责签发和校验网关到微服务及服务间调用的短生命周期内部 JWT。
type InternalTokenCodec struct {
	secret []byte
	ttl    time.Duration
}

var (
	defaultCodecMu sync.RWMutex
	defaultCodec   *InternalTokenCodec
)

// ResolveInternalSecret 解析内部 JWT 密钥：优先使用显式配置，其次环境变量（兼容 COOL_INTERNAL_JWT_SECRET 与 INTERNAL_JWT_SECRET）；都没有时返回空串。
func ResolveInternalSecret(configured string) string {
	if s := strings.TrimSpace(configured); s != "" {
		return s
	}
	if s := strings.TrimSpace(os.Getenv(InternalSecretEnv)); s != "" {
		return s
	}
	if s := strings.TrimSpace(os.Getenv("INTERNAL_JWT_SECRET")); s != "" {
		return s
	}
	return ""
}

// InitDefaultInternalTokenCodec 在进程启动时从环境变量加载内部 JWT 密钥并注册为默认编解码器，缺失或过短即返回错误。
func InitDefaultInternalTokenCodec() error {
	secret := ResolveInternalSecret("")
	if secret == "" {
		return fmt.Errorf("缺少内部 JWT 密钥：请设置环境变量 %s 或 INTERNAL_JWT_SECRET（可运行 docker/generate-secrets.sh 生成）", InternalSecretEnv)
	}
	codec, err := NewInternalTokenCodec(secret, DefaultInternalTokenTTL)
	if err != nil {
		return err
	}
	SetDefaultInternalTokenCodec(codec)
	return nil
}

// SetDefaultInternalTokenCodec 注册进程级默认内部 JWT 编解码器。
func SetDefaultInternalTokenCodec(codec *InternalTokenCodec) {
	defaultCodecMu.Lock()
	defer defaultCodecMu.Unlock()
	defaultCodec = codec
}

// DefaultInternalTokenCodec 返回进程级默认编解码器；未注册时按环境变量临时创建，未配置密钥时返回 nil（Sign/Verify 会报错）。
func DefaultInternalTokenCodec() *InternalTokenCodec {
	defaultCodecMu.RLock()
	codec := defaultCodec
	defaultCodecMu.RUnlock()
	if codec != nil {
		return codec
	}
	codec, _ = NewInternalTokenCodec(ResolveInternalSecret(""), DefaultInternalTokenTTL)
	return codec
}

// NewInternalTokenCodec 创建内部短 JWT 编解码器。
func NewInternalTokenCodec(secret string, ttl time.Duration) (*InternalTokenCodec, error) {
	secret = strings.TrimSpace(secret)
	if len(secret) < 16 {
		return nil, errors.New("internal JWT secret must be at least 16 bytes")
	}
	if ttl <= 0 {
		ttl = DefaultInternalTokenTTL
	}
	return &InternalTokenCodec{
		secret: []byte(secret),
		ttl:    ttl,
	}, nil
}

// Sign 将已认证的身份签发为短生命周期内部 JWT。
func (c *InternalTokenCodec) Sign(claims Claims) (string, error) {
	if c == nil || len(c.secret) == 0 {
		return "", errors.New("internal token codec is not initialized")
	}
	if err := claims.Validate(); err != nil {
		return "", fmt.Errorf("invalid claims for internal token: %w", err)
	}
	now := time.Now()
	payload := internalJWTClaims{
		SubjectType: claims.SubjectType,
		UserID:      claims.UserID,
		TenantID:    claims.TenantID,
		IsSuper:     claims.IsSuper,
		ClientID:    claims.ClientID,
		Scopes:      append([]string(nil), claims.Scopes...),
		TokenID:     claims.TokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    internalTokenIssuer,
			Subject:   claims.SubjectID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(now.Add(c.ttl)),
		},
	}
	if !claims.ExpiresAt.IsZero() {
		payload.TokenExp = claims.ExpiresAt.Unix()
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	return token.SignedString(c.secret)
}

// SignService 为微服务间调用签发 SubjectService 身份的短命内部 JWT。
func (c *InternalTokenCodec) SignService(serviceName string, tenantID int64, scopes ...string) (string, error) {
	return c.Sign(Claims{
		SubjectType: SubjectService,
		SubjectID:   strings.TrimSpace(serviceName),
		TenantID:    tenantID,
		Scopes:      scopes,
	})
}

// Verify 校验内部 JWT 并还原强类型 Claims。
func (c *InternalTokenCodec) Verify(tokenString string) (Claims, error) {
	if c == nil || len(c.secret) == 0 {
		return Claims{}, errors.New("internal token codec is not initialized")
	}
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return Claims{}, ErrUnauthorized
	}
	var payload internalJWTClaims
	token, err := jwt.ParseWithClaims(
		tokenString,
		&payload,
		func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return c.secret, nil
		},
		jwt.WithIssuer(internalTokenIssuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return Claims{}, ErrUnauthorized
	}
	claims := Claims{
		SubjectType: payload.SubjectType,
		SubjectID:   payload.Subject,
		UserID:      payload.UserID,
		TenantID:    payload.TenantID,
		IsSuper:     payload.IsSuper,
		ClientID:    payload.ClientID,
		Scopes:      append([]string(nil), payload.Scopes...),
		TokenID:     payload.TokenID,
	}
	if payload.TokenExp > 0 {
		claims.ExpiresAt = time.Unix(payload.TokenExp, 0)
	}
	if err := claims.Validate(); err != nil {
		return Claims{}, ErrUnauthorized
	}
	return claims.clone(), nil
}
