package biz

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	GrantTypeTokenExchange = "urn:ietf:params:oauth:grant-type:token-exchange"
	GrantTypeDeviceCode    = "urn:ietf:params:oauth:grant-type:device_code"

	parTTL        = 90 * time.Second
	deviceCodeTTL = 600 * time.Second
)

// TokenExchangeRequest 符合 RFC 8693 的令牌交换请求。
type TokenExchangeRequest struct {
	ClientID         string
	ClientSecret     string
	SubjectToken     string
	SubjectTokenType string
	Audience         string
	Scope            string
}

// TokenExchangeResponse 符合 RFC 8693 的令牌交换响应。
type TokenExchangeResponse struct {
	AccessToken     string `json:"access_token"`
	IssuedTokenType string `json:"issued_token_type"`
	TokenType       string `json:"token_type"`
	ExpiresIn       int64  `json:"expires_in"`
	Scope           string `json:"scope,omitempty"`
}

func (uc *OAuthAuthUsecase) authenticateConfidentialClient(ctx context.Context, clientID, clientSecret string) (*ent.OAuthClient, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, NewOAuthError(OAuthErrInvalidClient, "缺少 client_id")
	}
	client, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), strings.TrimSpace(clientID))
	if err != nil || client == nil || client.Status != 1 {
		return nil, NewOAuthError(OAuthErrInvalidClient, "客户端不存在或已禁用")
	}
	if client.IsConfidential {
		if strings.TrimSpace(clientSecret) == "" || bcrypt.CompareHashAndPassword([]byte(client.ClientSecret), []byte(clientSecret)) != nil {
			return nil, NewOAuthError(OAuthErrInvalidClient, "客户端密钥验证失败")
		}
	}
	return client, nil
}

// ExchangeToken 实现 RFC 8693 OAuth 2.0 Token Exchange（面向 MindCore / Agent 最小权限委派）。
func (uc *OAuthAuthUsecase) ExchangeToken(ctx context.Context, req *TokenExchangeRequest) (*TokenExchangeResponse, error) {
	client, err := uc.authenticateConfidentialClient(ctx, req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, err
	}
	if !client.AllowTokenExchange {
		return nil, NewOAuthError(OAuthErrUnauthorizedClient, "当前客户端未启用 Token Exchange")
	}
	if strings.TrimSpace(req.SubjectToken) == "" {
		return nil, NewOAuthError(OAuthErrInvalidRequest, "缺少 subject_token")
	}
	claims, err := uc.tokens.ParseAccess(strings.TrimSpace(req.SubjectToken))
	if err != nil {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "subject_token 无效或已过期")
	}
	if aud := strings.TrimSpace(req.Audience); aud != "" && len(client.AllowedExchangeTargets) > 0 {
		if !slices.Contains(client.AllowedExchangeTargets, aud) {
			return nil, NewOAuthError(OAuthErrInvalidScope, "目标受众不在客户端允许的委派白名单中")
		}
	}

	requestedScopes := strings.Fields(strings.TrimSpace(req.Scope))
	if len(requestedScopes) == 0 {
		requestedScopes = client.Scopes
	}
	ttl := 15 * time.Minute
	if client.TokenLifetime > 0 && time.Duration(client.TokenLifetime)*time.Second < ttl {
		ttl = time.Duration(client.TokenLifetime) * time.Second
	}

	pair, err := uc.tokens.IssueOAuthUserAccess(claims.UserID, claims.TenantID, false, requestedScopes, client.ClientID, ttl)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "签发委派令牌失败")
	}

	return &TokenExchangeResponse{
		AccessToken:     pair.AccessToken,
		IssuedTokenType: "urn:ietf:params:oauth:token-type:access_token",
		TokenType:       "Bearer",
		ExpiresIn:       int64(ttl.Seconds()),
		Scope:           strings.Join(requestedScopes, " "),
	}, nil
}

// PARResponse 符合 RFC 9126 的 Pushed Authorization Request 响应。
type PARResponse struct {
	RequestURI string `json:"request_uri"`
	ExpiresIn  int64  `json:"expires_in"`
}

func parStoreKey(uri string) string { return "oauth:par:" + uri }

// PushAuthorizationRequest 实现 RFC 9126 PAR，将授权请求参数安全存入 Redis 并返回一次性 request_uri。
func (uc *OAuthAuthUsecase) PushAuthorizationRequest(ctx context.Context, clientID, clientSecret string, req *v1.AuthorizeRequest) (*PARResponse, error) {
	if _, err := uc.authenticateConfidentialClient(ctx, clientID, clientSecret); err != nil {
		return nil, err
	}
	req.ClientId = strings.TrimSpace(clientID)
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "序列化 PAR 请求失败")
	}
	requestURI := "urn:ietf:params:oauth:request_uri:" + uuid.NewString()
	if err := uc.flowStore.SaveFlowState(ctx, parStoreKey(requestURI), raw, parTTL); err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "保存 PAR 请求失败")
	}
	return &PARResponse{
		RequestURI: requestURI,
		ExpiresIn:  int64(parTTL.Seconds()),
	}, nil
}

// ResolvePushedAuthorizationRequest 消费一次性 PAR request_uri 并还原授权请求参数。
func (uc *OAuthAuthUsecase) ResolvePushedAuthorizationRequest(ctx context.Context, clientID, requestURI string) (*v1.AuthorizeRequest, error) {
	raw, found, err := uc.flowStore.GetFlowState(ctx, parStoreKey(requestURI))
	if err != nil || !found {
		return nil, NewOAuthError(OAuthErrInvalidRequest, "request_uri 无效或已过期")
	}
	_ = uc.flowStore.DeleteFlowState(ctx, parStoreKey(requestURI))
	var req v1.AuthorizeRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, NewOAuthError(OAuthErrInvalidRequest, "PAR 请求体已损坏")
	}
	if strings.TrimSpace(clientID) != "" && req.ClientId != strings.TrimSpace(clientID) {
		return nil, NewOAuthError(OAuthErrInvalidClient, "request_uri 与 client_id 不匹配")
	}
	return &req, nil
}

// CheckClientRequirePAR 检查客户端是否强制要求 PAR。
func (uc *OAuthAuthUsecase) CheckClientRequirePAR(ctx context.Context, clientID string) (bool, error) {
	if strings.TrimSpace(clientID) == "" {
		return false, nil
	}
	cli, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), strings.TrimSpace(clientID))
	if err != nil || cli == nil {
		return false, nil
	}
	return cli.RequirePar, nil
}

// CheckClientRequireDPoP 检查客户端是否强制要求 DPoP。
func (uc *OAuthAuthUsecase) CheckClientRequireDPoP(ctx context.Context, clientID string) bool {
	if strings.TrimSpace(clientID) == "" {
		return false
	}
	cli, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), strings.TrimSpace(clientID))
	if err != nil || cli == nil {
		return false
	}
	return cli.RequireDpop
}

type dpopProofClaims struct {
	HTM string `json:"htm"`
	HTU string `json:"htu"`
	jwt.RegisteredClaims
}

// VerifyDPoPProof 实现 RFC 9449 DPoP Proof JWT 基础验签并返回公钥 JWK Thumbprint（jkt）。
func VerifyDPoPProof(rawProof, expectedMethod, expectedURL string) (string, error) {
	if strings.TrimSpace(rawProof) == "" {
		return "", NewOAuthError("invalid_dpop_proof", "缺少 DPoP 请求头")
	}
	claims := &dpopProofClaims{}
	var jwkThumbprint string
	tok, err := jwt.ParseWithClaims(strings.TrimSpace(rawProof), claims, func(t *jwt.Token) (any, error) {
		if typ, _ := t.Header["typ"].(string); !strings.EqualFold(typ, "dpop+jwt") {
			return nil, fmt.Errorf("invalid typ")
		}
		jwkMap, ok := t.Header["jwk"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("missing jwk header")
		}
		pub, jkt, err := parseDPoPJWK(jwkMap)
		if err != nil {
			return nil, err
		}
		jwkThumbprint = jkt
		return pub, nil
	})
	if err != nil || !tok.Valid {
		return "", NewOAuthError("invalid_dpop_proof", "DPoP Proof 签名校验失败")
	}
	if !strings.EqualFold(claims.HTM, expectedMethod) {
		return "", NewOAuthError("invalid_dpop_proof", "DPoP htm 与请求方法不匹配")
	}
	if expectedURL != "" && !strings.HasPrefix(claims.HTU, expectedURL) {
		return "", NewOAuthError("invalid_dpop_proof", "DPoP htu 与请求地址不匹配")
	}
	if strings.TrimSpace(claims.ID) == "" {
		return "", NewOAuthError("invalid_dpop_proof", "DPoP 缺少 jti")
	}
	return jwkThumbprint, nil
}

func parseDPoPJWK(jwk map[string]any) (any, string, error) {
	kty, _ := jwk["kty"].(string)
	switch kty {
	case "RSA":
		nStr, _ := jwk["n"].(string)
		eStr, _ := jwk["e"].(string)
		nBytes, err1 := base64.RawURLEncoding.DecodeString(nStr)
		eBytes, err2 := base64.RawURLEncoding.DecodeString(eStr)
		if err1 != nil || err2 != nil || len(nBytes) == 0 || len(eBytes) == 0 {
			return nil, "", fmt.Errorf("invalid RSA JWK")
		}
		pub := &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: int(new(big.Int).SetBytes(eBytes).Int64()),
		}
		canon := fmt.Sprintf(`{"e":"%s","kty":"RSA","n":"%s"}`, eStr, nStr)
		sum := sha256.Sum256([]byte(canon))
		return pub, base64.RawURLEncoding.EncodeToString(sum[:]), nil
	case "EC":
		crv, _ := jwk["crv"].(string)
		xStr, _ := jwk["x"].(string)
		yStr, _ := jwk["y"].(string)
		if crv != "P-256" {
			return nil, "", fmt.Errorf("unsupported EC curve")
		}
		xBytes, err1 := base64.RawURLEncoding.DecodeString(xStr)
		yBytes, err2 := base64.RawURLEncoding.DecodeString(yStr)
		if err1 != nil || err2 != nil {
			return nil, "", fmt.Errorf("invalid EC JWK")
		}
		pub := &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(xBytes),
			Y:     new(big.Int).SetBytes(yBytes),
		}
		canon := fmt.Sprintf(`{"crv":"P-256","kty":"EC","x":"%s","y":"%s"}`, xStr, yStr)
		sum := sha256.Sum256([]byte(canon))
		return pub, base64.RawURLEncoding.EncodeToString(sum[:]), nil
	default:
		return nil, "", fmt.Errorf("unsupported JWK kty")
	}
}

// DeviceAuthorizationState RFC 8628 设备授权临时态。
type DeviceAuthorizationState struct {
	DeviceCode string `json:"device_code"`
	UserCode   string `json:"user_code"`
	ClientID   string `json:"client_id"`
	Scope      string `json:"scope"`
	Status     string `json:"status"` // pending / approved / denied
	UserID     int64  `json:"user_id,omitempty"`
	TenantID   int64  `json:"tenant_id,omitempty"`
}

type DeviceAuthorizationResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int64  `json:"expires_in"`
	Interval                int64  `json:"interval"`
}

func deviceCodeKey(code string) string { return "oauth:device:code:" + code }
func deviceUserKey(code string) string {
	return "oauth:device:user:" + strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
}

func generateUserCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	out := make([]byte, 8)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out[:4]) + "-" + string(out[4:])
}

// CreateDeviceAuthorization 实现 RFC 8628 /oauth/device_authorization。
func (uc *OAuthAuthUsecase) CreateDeviceAuthorization(ctx context.Context, clientID, scope string) (*DeviceAuthorizationResponse, error) {
	cli, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), strings.TrimSpace(clientID))
	if err != nil || cli == nil || cli.Status != 1 {
		return nil, NewOAuthError(OAuthErrInvalidClient, "客户端不存在或已禁用")
	}
	devCode := uuid.NewString() + "-" + uuid.NewString()
	userCode := generateUserCode()
	st := DeviceAuthorizationState{
		DeviceCode: devCode,
		UserCode:   userCode,
		ClientID:   cli.ClientID,
		Scope:      strings.TrimSpace(scope),
		Status:     "pending",
	}
	raw, _ := json.Marshal(st)
	if err := uc.flowStore.SaveFlowState(ctx, deviceCodeKey(devCode), raw, deviceCodeTTL); err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "保存设备授权码失败")
	}
	if err := uc.flowStore.SaveFlowState(ctx, deviceUserKey(userCode), []byte(devCode), deviceCodeTTL); err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "保存用户确认码失败")
	}
	consoleBase := "http://localhost:8002"
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.ConsoleURL) != "" {
		consoleBase = strings.TrimRight(strings.TrimSpace(uc.authConf.ConsoleURL), "/")
	}
	verifyURI := consoleBase + "/auth/device"
	return &DeviceAuthorizationResponse{
		DeviceCode:              devCode,
		UserCode:                userCode,
		VerificationURI:         verifyURI,
		VerificationURIComplete: fmt.Sprintf("%s?user_code=%s", verifyURI, userCode),
		ExpiresIn:               int64(deviceCodeTTL.Seconds()),
		Interval:                5,
	}, nil
}

// ApproveDeviceAuthorization 由已登录用户在 /auth/device 页面确认或拒绝设备授权。
func (uc *OAuthAuthUsecase) ApproveDeviceAuthorization(ctx context.Context, userCode string, userID, tenantID int64, approve bool) error {
	devCodeBytes, found, err := uc.flowStore.GetFlowState(ctx, deviceUserKey(userCode))
	if err != nil || !found {
		return NewOAuthError(OAuthErrInvalidGrant, "设备确认码无效或已过期")
	}
	devCode := string(devCodeBytes)
	raw, found, err := uc.flowStore.GetFlowState(ctx, deviceCodeKey(devCode))
	if err != nil || !found {
		return NewOAuthError(OAuthErrInvalidGrant, "设备授权会话已过期")
	}
	var st DeviceAuthorizationState
	if err := json.Unmarshal(raw, &st); err != nil {
		return NewOAuthError(OAuthErrServerError, "设备授权状态损坏")
	}
	if approve {
		st.Status = "approved"
		st.UserID = userID
		st.TenantID = tenantID
	} else {
		st.Status = "denied"
	}
	updated, _ := json.Marshal(st)
	_ = uc.flowStore.DeleteFlowState(ctx, deviceUserKey(userCode))
	return uc.flowStore.SaveFlowState(ctx, deviceCodeKey(devCode), updated, 5*time.Minute)
}

// PollDeviceToken 实现 RFC 8628 设备码轮询换票。
func (uc *OAuthAuthUsecase) PollDeviceToken(ctx context.Context, clientID, deviceCode string) (*TokenResponse, error) {
	raw, found, err := uc.flowStore.GetFlowState(ctx, deviceCodeKey(strings.TrimSpace(deviceCode)))
	if err != nil || !found {
		return nil, NewOAuthError("expired_token", "设备授权码已过期")
	}
	var st DeviceAuthorizationState
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "设备授权状态损坏")
	}
	if st.ClientID != strings.TrimSpace(clientID) {
		return nil, NewOAuthError(OAuthErrInvalidClient, "client_id 不匹配")
	}
	switch st.Status {
	case "pending":
		return nil, NewOAuthError("authorization_pending", "等待用户在浏览器中确认授权")
	case "denied":
		_ = uc.flowStore.DeleteFlowState(ctx, deviceCodeKey(st.DeviceCode))
		return nil, NewOAuthError("access_denied", "用户已拒绝本次设备授权")
	case "approved":
		_ = uc.flowStore.DeleteFlowState(ctx, deviceCodeKey(st.DeviceCode))
		pair, err := uc.tokens.IssueUser(st.UserID, st.TenantID, false)
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "签发设备令牌失败")
		}
		return &TokenResponse{
			AccessToken:  pair.AccessToken,
			RefreshToken: pair.RefreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    int64(time.Until(pair.ExpiresAt).Seconds()),
			Scope:        st.Scope,
		}, nil
	default:
		return nil, NewOAuthError(OAuthErrInvalidGrant, "无效的设备授权状态")
	}
}
