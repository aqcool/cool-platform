package authn

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/config"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

const (
	tokenTypeAccess  = "access"
	tokenTypeClient  = "client"
	tokenTypeRefresh = "refresh"
)

type platformTokenClaims struct {
	UserID   int64  `json:"uid,omitempty"`
	TenantID int64  `json:"tid,omitempty"`
	IsSuper  bool   `json:"is_super,omitempty"`
	Type     string `json:"typ,omitempty"`
	Scope    string `json:"scp,omitempty"`
	ClientID string `json:"cid,omitempty"`
	Family   string `json:"fam,omitempty"`
	jwt.RegisteredClaims
}

type jwtVerifier struct {
	issuer     string
	audience   string
	clockSkew  time.Duration
	keys       *jwksCache
	revocation *revocationReader
}

func newJWTVerifier(cfg *config.JWTConfig, redisClient *redis.Client, logger *slog.Logger) (*jwtVerifier, error) {
	if cfg.Issuer == "" {
		return nil, errors.New("auth.jwt.issuer is required")
	}
	if cfg.Audience == "" {
		return nil, errors.New("auth.jwt.audience is required")
	}
	clockSkew := cfg.ClockSkew.AsDuration()
	if clockSkew < 0 {
		return nil, errors.New("auth.jwt.clock_skew cannot be negative")
	}
	keys, err := newJWKSCache(cfg.JWKSURL, cfg.CacheTTL.AsDuration(), cfg.MaxStale.AsDuration(), logger)
	if err != nil {
		return nil, err
	}
	return &jwtVerifier{
		issuer:     cfg.Issuer,
		audience:   cfg.Audience,
		clockSkew:  clockSkew,
		keys:       keys,
		revocation: &revocationReader{redis: redisClient},
	}, nil
}

func (v *jwtVerifier) verify(ctx context.Context, raw string) (pkgAuthn.Claims, *authError) {
	claims := new(platformTokenClaims)
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodRS256 {
			return nil, errors.New("unexpected JWT signing algorithm")
		}
		kid, ok := token.Header["kid"].(string)
		if !ok || kid == "" {
			return nil, errUnknownKey
		}
		return v.keys.get(ctx, kid)
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(v.clockSkew),
	)
	if err != nil {
		if errors.Is(err, errJWKSUnavailable) {
			return pkgAuthn.Claims{}, unavailable("jwks_unavailable", err)
		}
		if errors.Is(err, errUnknownKey) {
			return pkgAuthn.Claims{}, unauthorized("unknown_kid")
		}
		return pkgAuthn.Claims{}, unauthorized("invalid_token")
	}
	if !token.Valid || claims.ID == "" || claims.IssuedAt == nil || claims.NotBefore == nil || claims.ExpiresAt == nil {
		return pkgAuthn.Claims{}, unauthorized("invalid_token_claims")
	}

	identity, authErr := tokenIdentity(claims)
	if authErr != nil {
		return pkgAuthn.Claims{}, authErr
	}
	if err := v.revocation.check(ctx, claims, identity.SubjectType == pkgAuthn.SubjectUser); err != nil {
		return pkgAuthn.Claims{}, err
	}
	return identity, nil
}

func tokenIdentity(claims *platformTokenClaims) (pkgAuthn.Claims, *authError) {
	identity := pkgAuthn.Claims{
		TenantID:  claims.TenantID,
		Scopes:    strings.Fields(claims.Scope),
		TokenID:   claims.ID,
		ExpiresAt: claims.ExpiresAt.Time,
	}
	switch claims.Type {
	case tokenTypeAccess:
		if claims.UserID <= 0 || claims.Subject != "user" {
			return pkgAuthn.Claims{}, unauthorized("invalid_user_token")
		}
		if claims.Family != "" && claims.Family != "required" && claims.Family != "none" {
			return pkgAuthn.Claims{}, unauthorized("invalid_token_family_mode")
		}
		identity.SubjectType = pkgAuthn.SubjectUser
		identity.SubjectID = strconv.FormatInt(claims.UserID, 10)
		identity.UserID = claims.UserID
		identity.IsSuper = claims.IsSuper
		identity.ClientID = claims.ClientID
	case tokenTypeClient:
		if claims.ClientID == "" || claims.Subject == "" || claims.Subject != claims.ClientID {
			return pkgAuthn.Claims{}, unauthorized("invalid_client_token")
		}
		identity.SubjectType = pkgAuthn.SubjectOAuthClient
		identity.SubjectID = claims.ClientID
	case tokenTypeRefresh:
		return pkgAuthn.Claims{}, unauthorized("refresh_token_not_allowed")
	default:
		return pkgAuthn.Claims{}, unauthorized("unsupported_token_type")
	}
	if err := identity.Validate(); err != nil {
		return pkgAuthn.Claims{}, unauthorized("invalid_token_identity")
	}
	return identity, nil
}

type revocationReader struct {
	redis *redis.Client
}

func (r *revocationReader) check(ctx context.Context, claims *platformTokenClaims, checkUser bool) *authError {
	if claims.ID == "" {
		return unauthorized("missing_jti")
	}
	revoked, err := r.redis.Exists(ctx, "blacklist:token:"+claims.ID).Result()
	if err != nil {
		return unavailable("revocation_unavailable", err)
	}
	if revoked > 0 {
		return unauthorized("token_revoked")
	}
	if !checkUser {
		return nil
	}
	if err := r.checkFamily(ctx, claims); err != nil {
		return err
	}
	value, err := r.redis.Get(ctx, "blacklist:user:"+strconv.FormatInt(claims.UserID, 10)).Result()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return unavailable("revocation_unavailable", err)
	}
	revokedAt, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return unavailable("revocation_state_invalid", fmt.Errorf("parse user revocation timestamp: %w", err))
	}
	if claims.IssuedAt.Time.Unix() <= revokedAt {
		return unauthorized("user_tokens_revoked")
	}
	return nil
}

func (r *revocationReader) checkFamily(ctx context.Context, claims *platformTokenClaims) *authError {
	if claims.Family == "none" {
		return nil
	}
	legacyFamilyID := ""
	if claims.ClientID != "" && claims.UserID > 0 {
		legacyFamilyID = strconv.FormatInt(claims.UserID, 10) + ":" + claims.ClientID
	}
	refreshJTI, err := r.redis.Get(ctx, "token:access-refresh:"+claims.ID).Result()
	if errors.Is(err, redis.Nil) {
		if claims.Family == "required" {
			// 新版 Core 对所有带 refresh 的用户 access token 显式声明映射要求。
			// 缺失只能表示吊销状态损坏，不能再按旧 token 静默放行。
			return unavailable("revocation_state_invalid", errors.New("access token refresh mapping is missing"))
		}
		// 此映射是在令牌族吊销闭环中新增的。部署前签发的 access token 没有映射，
		// 仍由 JTI、用户级黑名单和 OAuth legacy family 保护，不能因滚动升级被整体拒绝。
		return r.checkFamilyID(ctx, legacyFamilyID)
	}
	if err != nil {
		return unavailable("revocation_unavailable", err)
	}
	if refreshJTI == "" {
		return unavailable("revocation_state_invalid", errors.New("access token refresh mapping is empty"))
	}

	familyID, err := r.redis.Get(ctx, "refresh:family:"+refreshJTI).Result()
	if errors.Is(err, redis.Nil) {
		// 新版 access 与 refresh-family 映射由 Core 原子写入且使用相同 TTL；第一层
		// 存在而第二层缺失代表吊销状态不完整，不能静默降级绕过 family 黑名单。
		return unavailable("revocation_state_invalid", errors.New("refresh token family mapping is missing"))
	}
	if err != nil {
		return unavailable("revocation_unavailable", err)
	}
	if familyID == "" {
		return unavailable("revocation_state_invalid", errors.New("refresh token family mapping is empty"))
	}

	if authErr := r.checkFamilyID(ctx, familyID); authErr != nil {
		return authErr
	}
	if legacyFamilyID == familyID {
		return nil
	}
	return r.checkFamilyID(ctx, legacyFamilyID)
}

func (r *revocationReader) checkFamilyID(ctx context.Context, familyID string) *authError {
	if familyID == "" {
		return nil
	}
	revoked, err := r.redis.Exists(ctx, "blacklist:family:"+familyID).Result()
	if err != nil {
		return unavailable("revocation_unavailable", err)
	}
	if revoked > 0 {
		return unauthorized("token_family_revoked")
	}
	return nil
}
