package biz

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// 错误定义
var (
	ErrInvalidClient  = errors.Unauthorized("INVALID_CLIENT", "客户端凭据无效")
	ErrClientNotFound = errors.NotFound("CLIENT_NOT_FOUND", "客户端不存在")
	ErrClientDisabled = errors.Forbidden("CLIENT_DISABLED", "客户端已禁用")

	// OIDC 错误
	ErrOIDCNotConfigured  = errors.InternalServer("OIDC_NOT_CONFIGURED", "未配置 OIDC 签发者")
	ErrOIDCUnauthorized   = errors.Unauthorized("OIDC_UNAUTHORIZED", "令牌缺失或无效")
	ErrOIDCInvalidRequest = errors.BadRequest("OIDC_INVALID_REQUEST", "请求无效")
)

const (
	OAuthErrInvalidRequest          = "invalid_request"
	OAuthErrUnauthorizedClient      = "unauthorized_client"
	OAuthErrAccessDenied            = "access_denied"
	OAuthErrUnsupportedResponseType = "unsupported_response_type"
	OAuthErrInvalidScope            = "invalid_scope"
	OAuthErrServerError             = "server_error"
	OAuthErrInvalidClient           = "invalid_client"
	OAuthErrInvalidGrant            = "invalid_grant"
	OAuthErrUnsupportedGrantType    = "unsupported_grant_type"
	OAuthErrInvalidCodeVerifier     = "invalid_code_verifier"
	OAuthErrInvalidCodeChallenge    = "invalid_code_challenge"
	OAuthErrMissingCodeVerifier     = "missing_code_verifier"
)

type OAuthError struct {
	ErrorCode        string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
	State            string `json:"state,omitempty"`
}

func (e *OAuthError) Error() string { return e.ErrorCode + ": " + e.ErrorDescription }

// Unwrap keeps OAuth protocol semantics in Biz while allowing Kratos transports
// to preserve the intended HTTP status instead of collapsing every error to 500.
func (e *OAuthError) Unwrap() error {
	status := 400
	switch e.ErrorCode {
	case OAuthErrInvalidClient:
		status = 401
	case OAuthErrAccessDenied:
		status = 403
	case OAuthErrServerError:
		status = 500
	}
	wrapped := errors.New(status, e.ErrorCode, e.ErrorDescription)
	if e.State != "" {
		wrapped = wrapped.WithMetadata(map[string]string{"state": e.State})
	}
	return wrapped
}

func NewOAuthError(code, description string) *OAuthError {
	return &OAuthError{ErrorCode: code, ErrorDescription: description}
}

func newOAuthErrorWithState(code, description, state string) *OAuthError {
	return &OAuthError{ErrorCode: code, ErrorDescription: description, State: state}
}

// OAuthClientRepo OAuth 客户端仓库接口
const (
	WebConsoleClientID  = "app_0195a7e3c4b27d108f2a6c9e41b0d501"
	WebMindCoreClientID = "app_0195a7e3c4b27d108f2a6c9e41b0d502"
)

// IsFirstPartyClientID 判断是否为平台内置第一方公共客户端。
func IsFirstPartyClientID(clientID string) bool {
	return clientID == WebConsoleClientID || clientID == WebMindCoreClientID
}

func clientTenantID(client *ent.OAuthClient) int64 {
	if client == nil || client.TenantID == nil {
		return 0
	}
	return *client.TenantID
}

func isFirstPartyClient(client *ent.OAuthClient) bool {
	if client == nil {
		return false
	}
	return (client.IsBuiltin || IsFirstPartyClientID(client.ClientID)) && client.TenantID == nil
}

func clientAcceptsTenant(client *ent.OAuthClient, tenantID int64) bool {
	if isFirstPartyClient(client) {
		return tenantID > 0
	}
	return tenantID > 0 && clientTenantID(client) == tenantID
}

func hasString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

type OAuthClientRepo interface {
	Create(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error)
	Update(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthClient, error)
	FindByClientID(ctx context.Context, clientID string) (*ent.OAuthClient, error)
	List(ctx context.Context, tenantID int64, opts ...ListOption) ([]*ent.OAuthClient, int, error)
	RegenerateSecret(ctx context.Context, id int64, hashedSecret string) error
}

// OAuthClientUsecase OAuth 客户端业务逻辑
type OAuthClientUsecase struct {
	repo  OAuthClientRepo
	authz AuthorizationService
	log   *slog.Logger
}

// NewOAuthClientUsecase 创建 OAuth 客户端业务逻辑
func NewOAuthClientUsecase(repo OAuthClientRepo, authz AuthorizationService, logger *slog.Logger) *OAuthClientUsecase {
	return &OAuthClientUsecase{
		repo:  repo,
		authz: authz,
		log:   logger,
	}
}

func parseAppAccessPolicyJSON(raw string) (mode string, roleIDs, groupIDs, userIDs []int64) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "allow_all", nil, nil, nil
	}
	var payload struct {
		Mode     string `json:"mode"`
		RoleIDs  []any  `json:"role_ids"`
		GroupIDs []any  `json:"group_ids"`
		UserIDs  []any  `json:"user_ids"`
	}
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return "allow_all", nil, nil, nil
	}
	mode = "allow_all"
	if payload.Mode == "restricted" {
		mode = "restricted"
	}
	parseIDs := func(items []any) []int64 {
		if len(items) == 0 {
			return nil
		}
		out := make([]int64, 0, len(items))
		for _, item := range items {
			switch v := item.(type) {
			case string:
				if id, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && id > 0 {
					out = append(out, id)
				}
			case float64:
				if int64(v) > 0 {
					out = append(out, int64(v))
				}
			}
		}
		return out
	}
	return mode, parseIDs(payload.RoleIDs), parseIDs(payload.GroupIDs), parseIDs(payload.UserIDs)
}

// HashClientSecret 使用 bcrypt 对客户端密钥进行哈希
func (uc *OAuthClientUsecase) HashClientSecret(secret string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyClientSecret 验证客户端密钥是否匹配
func (uc *OAuthClientUsecase) VerifyClientSecret(secret, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(secret))
	return err == nil
}

// createClient 创建 OAuth 客户端（内部方法）
func (uc *OAuthClientUsecase) createClient(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, string, error) {
	// 设置默认值
	if client.RedirectUris == nil {
		client.RedirectUris = []string{}
	}
	if client.CorsOrigins == nil {
		client.CorsOrigins = []string{}
	}
	if client.AllowedAudiences == nil {
		client.AllowedAudiences = []string{}
	}
	if client.PostLogoutRedirectUris == nil {
		client.PostLogoutRedirectUris = []string{}
	}
	if len(client.GrantTypes) == 0 {
		client.GrantTypes = []string{"authorization_code", "refresh_token"}
	}
	if len(client.Scopes) == 0 {
		client.Scopes = []string{"openid", "profile", "email"}
	}
	if client.TokenLifetime == 0 {
		client.TokenLifetime = 43200 // 12 小时
	}
	if client.RefreshTokenLifetime == 0 {
		client.RefreshTokenLifetime = 604800 // 7 天
	}
	if client.IDTokenLifetime == 0 {
		client.IDTokenLifetime = 3600 // 1 小时
	}
	if client.Status == 0 {
		client.Status = 1 // 启用
	}

	// 生成 client_id 和 client_secret（如果未提供）
	if client.ClientID == "" {
		clientID, err := generateClientID()
		if err != nil {
			uc.log.Error(fmt.Sprintf("failed to generate client ID: %v", err))
			return nil, "", err
		}
		client.ClientID = clientID
	}

	plainSecret := ""
	hashedSecret := ""
	if client.IsConfidential {
		if client.ClientSecret == "" {
			var err error
			plainSecret, err = generateClientSecret()
			if err != nil {
				return nil, "", err
			}
			client.ClientSecret = plainSecret
		} else {
			plainSecret = client.ClientSecret
		}

		// 哈希密钥用于存储
		var err error
		hashedSecret, err = uc.HashClientSecret(plainSecret)
		if err != nil {
			uc.log.Error(fmt.Sprintf("failed to hash client secret: %v", err))
			return nil, "", err
		}
	}

	// 创建客户端记录（公开客户端不保存密钥，机密客户端传入哈希后的密钥）
	createReq := *client
	createReq.ClientSecret = hashedSecret
	created, err := uc.repo.Create(ctx, &createReq)
	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to create oauth client: %v", err))
		return nil, "", err
	}

	return created, plainSecret, nil
}

// cleanStringSlice 清理并去重字符串切片，保证返回非 nil 切片。
func cleanStringSlice(items []string) []string {
	cleaned := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, raw := range items {
		val := strings.TrimSpace(raw)
		if val == "" {
			continue
		}
		if _, ok := seen[val]; ok {
			continue
		}
		seen[val] = struct{}{}
		cleaned = append(cleaned, val)
	}
	return cleaned
}

// validateOptionalJSONObject 校验可选 JSON 对象配置字段（空字符串允许清空）。
func validateOptionalJSONObject(raw, fieldName string) (string, map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil, nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil || obj == nil {
		return "", nil, errors.BadRequest("INVALID_ARGUMENT", fmt.Sprintf("%s 必须为合法 JSON 对象", fieldName))
	}
	return trimmed, obj, nil
}

// updateClient 更新 OAuth 客户端（内部方法）
func (uc *OAuthClientUsecase) updateClient(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	// 更新客户端
	updated, err := uc.repo.Update(ctx, client)
	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to update oauth client: %v", err))
		return nil, err
	}

	return updated, nil
}

// generateClientID 生成客户端 ID
func generateClientID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "app_" + hex.EncodeToString(bytes), nil
}

// generateClientSecret 生成客户端密钥
func generateClientSecret() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "sec_" + hex.EncodeToString(bytes), nil
}

// ValidateClient 验证客户端
func (uc *OAuthClientUsecase) ValidateClient(ctx context.Context, clientID, clientSecret string) (*ent.OAuthClient, error) {
	// 查询客户端
	client, err := uc.repo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, ErrClientNotFound
	}

	// 检查客户端状态
	if client.Status != 1 {
		return nil, ErrClientDisabled
	}

	// 公共客户端不需要验证密钥
	if !client.IsConfidential {
		return client, nil
	}

	// 验证密钥
	if !uc.VerifyClientSecret(clientSecret, client.ClientSecret) {
		return nil, ErrInvalidClient
	}

	return client, nil
}

// CreateOAuthClient 创建 OAuth 客户端
func (uc *OAuthClientUsecase) CreateOAuthClient(ctx context.Context, req *v1.CreateOAuthClientRequest) (*v1.CreateOAuthClientResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if !req.IsConfidential && hasString(req.GrantTypes, "client_credentials") {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "公共客户端不支持 client_credentials 授权模式")
	}

	// 构建客户端对象
	tenantID := claims.TenantID
	client := &ent.OAuthClient{
		TenantID:             &tenantID,
		IsBuiltin:            false,
		Name:                 req.Name,
		RedirectUris:         req.RedirectUris,
		GrantTypes:           req.GrantTypes,
		Scopes:               req.Scopes,
		IsConfidential:       req.IsConfidential,
		IsThirdParty:         req.IsThirdParty,
		TokenLifetime:        int(req.TokenLifetime),
		RefreshTokenLifetime: int(req.RefreshTokenLifetime),
		Description:          req.Description,
		LogoURL:              req.LogoUrl,
		HomepageURL:          req.HomepageUrl,
	}

	created, plainSecret, err := uc.createClient(ctx, client)
	if err != nil {
		return nil, err
	}
	if createdTID := clientTenantID(created); uc.authz != nil && createdTID > 0 {
		mode, roleIDs, groupIDs, userIDs := parseAppAccessPolicyJSON(created.AccessPolicy)
		if err := uc.authz.SyncAppAccessPolicy(ctx, createdTID, created.ID, mode, roleIDs, groupIDs, userIDs); err != nil {
			uc.log.Warn("sync app access policy to openfga failed on create", "client_id", created.ID, "err", err)
		}
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      clientTenantID(created),
		EventType:     "oauth_client.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceOAuthClient,
		TargetType:    "oauth_client",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("创建应用 %s (%s)", created.Name, created.ClientID),
		Representation: map[string]any{
			"client_id":       created.ClientID,
			"name":            created.Name,
			"is_confidential": created.IsConfidential,
			"is_third_party":  created.IsThirdParty,
			"grant_types":     created.GrantTypes,
			"scopes":          created.Scopes,
		},
	})

	return &v1.CreateOAuthClientResponse{
		Client:       convertOAuthClient(created),
		ClientSecret: plainSecret,
	}, nil
}

// ensureClientAccess 校验当前身份对 OAuth 客户端的访问归属（非超管严禁跨租户操作）。
func (uc *OAuthClientUsecase) ensureClientAccess(ctx context.Context, id int64) (*ent.OAuthClient, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	client, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !claims.IsSuper && clientTenantID(client) != claims.TenantID {
		return nil, pkgAuthz.ErrForbidden
	}
	return client, nil
}

// GetOAuthClient 获取 OAuth 客户端
func (uc *OAuthClientUsecase) GetOAuthClient(ctx context.Context, req *v1.GetOAuthClientRequest) (*v1.OAuthClient, error) {
	client, err := uc.ensureClientAccess(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertOAuthClient(client), nil
}

// ListOAuthClients 列出 OAuth 客户端
func (uc *OAuthClientUsecase) ListOAuthClients(ctx context.Context, req *v1.ListOAuthClientsRequest) (*v1.ListOAuthClientsResponse, error) {
	claims, _ := authn.FromContext(ctx)

	opts := []ListOption{ListPage(req.Page), ListPageSize(req.PageSize)}
	if req.IsThirdParty != nil {
		opts = append(opts, ListBoolFilter("is_third_party", req.GetIsThirdParty()))
	}
	clients, total, err := uc.repo.List(ctx, claims.TenantID, opts...)
	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to list oauth clients: %v", err))
		return nil, err
	}

	return &v1.ListOAuthClientsResponse{
		Items: convertOAuthClients(clients),
		Total: int32(total),
	}, nil
}

// UpdateOAuthClient 更新 OAuth 客户端
func (uc *OAuthClientUsecase) UpdateOAuthClient(ctx context.Context, req *v1.UpdateOAuthClientRequest) (*v1.UpdateOAuthClientResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	builtin := isFirstPartyClient(existing)
	if builtin {
		if !claims.IsSuper {
			return nil, pkgAuthz.ErrForbidden
		}
	} else if !claims.IsSuper && clientTenantID(existing) != claims.TenantID {
		return nil, pkgAuthz.ErrForbidden
	}

	merged := *existing
	if name := strings.TrimSpace(req.Name); name != "" {
		merged.Name = name
	}
	if req.UpdateDescription || req.Description != "" {
		merged.Description = strings.TrimSpace(req.Description)
	}
	if logo := strings.TrimSpace(req.LogoUrl); logo != "" {
		merged.LogoURL = logo
	}
	if req.UpdateHomepageUrl || req.HomepageUrl != "" {
		merged.HomepageURL = strings.TrimSpace(req.HomepageUrl)
	}
	if req.UpdateRedirectUris || len(req.RedirectUris) > 0 {
		merged.RedirectUris = cleanStringSlice(req.RedirectUris)
	}
	if req.UpdateCorsOrigins || len(req.CorsOrigins) > 0 {
		merged.CorsOrigins = cleanStringSlice(req.CorsOrigins)
	}
	if req.UpdatePostLogoutRedirectUris || len(req.PostLogoutRedirectUris) > 0 {
		merged.PostLogoutRedirectUris = cleanStringSlice(req.PostLogoutRedirectUris)
	}
	if req.BackchannelLogoutUri != nil {
		bclURI := strings.TrimSpace(*req.BackchannelLogoutUri)
		if bclURI != "" {
			parsed, err := url.Parse(bclURI)
			if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
				return nil, errors.BadRequest("INVALID_ARGUMENT", "backchannel_logout_uri 必须是有效的 http/https 地址")
			}
		}
		merged.BackchannelLogoutURI = bclURI
	}
	if req.BackchannelLogoutSessionRequired != nil {
		merged.BackchannelLogoutSessionRequired = *req.BackchannelLogoutSessionRequired
	}
	if req.ClaimsMapping != nil {
		raw := strings.TrimSpace(*req.ClaimsMapping)
		if raw != "" && !json.Valid([]byte(raw)) {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "claims_mapping 必须是有效的 JSON")
		}
		merged.ClaimsMapping = raw
	}
	if req.LoginOverride != nil {
		raw := strings.TrimSpace(*req.LoginOverride)
		if raw != "" && !json.Valid([]byte(raw)) {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "login_override 必须是有效的 JSON")
		}
		merged.LoginOverride = raw
	}
	if req.RequireDpop != nil {
		merged.RequireDpop = *req.RequireDpop
	}
	if req.RequirePar != nil {
		merged.RequirePar = *req.RequirePar
	}
	if req.AllowTokenExchange != nil {
		merged.AllowTokenExchange = *req.AllowTokenExchange
	}
	if req.UpdateAllowedExchangeTargets || len(req.AllowedExchangeTargets) > 0 {
		merged.AllowedExchangeTargets = cleanStringSlice(req.AllowedExchangeTargets)
	}
	if req.UpdateAllowedAudiences || len(req.AllowedAudiences) > 0 {
		merged.AllowedAudiences = cleanStringSlice(req.AllowedAudiences)
	}
	if len(req.GrantTypes) > 0 {
		cleanedGrants := cleanStringSlice(req.GrantTypes)
		if !merged.IsConfidential && hasString(cleanedGrants, "client_credentials") {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "公共客户端不支持 client_credentials 授权模式")
		}
		if builtin && !hasString(cleanedGrants, "authorization_code") {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "内置应用必须保留 authorization_code 授权模式")
		}
		merged.GrantTypes = cleanedGrants
	}
	if len(req.Scopes) > 0 {
		merged.Scopes = cleanStringSlice(req.Scopes)
	}
	if req.TokenLifetime > 0 {
		merged.TokenLifetime = int(req.TokenLifetime)
	}
	if req.RefreshTokenLifetime > 0 {
		merged.RefreshTokenLifetime = int(req.RefreshTokenLifetime)
	}
	if req.IdTokenLifetime != nil && *req.IdTokenLifetime > 0 {
		merged.IDTokenLifetime = int(*req.IdTokenLifetime)
	}
	if req.Status > 0 {
		if builtin && req.Status != 1 {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "内置应用不可禁用")
		}
		merged.Status = int(req.Status)
	}
	if req.RequirePkce != nil {
		merged.RequirePkce = *req.RequirePkce
	}
	if builtin {
		merged.Status = 1
		merged.RequirePkce = true
	}
	if req.RequireMfa != nil {
		merged.RequireMfa = *req.RequireMfa
	}
	if req.CustomData != nil {
		trimmed, _, err := validateOptionalJSONObject(*req.CustomData, "custom_data")
		if err != nil {
			return nil, err
		}
		merged.CustomData = trimmed
	}
	if req.AccessPolicy != nil {
		trimmed, obj, err := validateOptionalJSONObject(*req.AccessPolicy, "access_policy")
		if err != nil {
			return nil, err
		}
		if modeRaw, exists := obj["mode"]; exists {
			mode, ok := modeRaw.(string)
			if !ok || (mode != "allow_all" && mode != "restricted") {
				return nil, errors.BadRequest("INVALID_ARGUMENT", "access_policy.mode 仅支持 allow_all 或 restricted")
			}
		}
		merged.AccessPolicy = trimmed
	}

	updated, err := uc.updateClient(ctx, &merged)
	if err != nil {
		return nil, err
	}
	if updatedTID := clientTenantID(updated); uc.authz != nil && updatedTID > 0 {
		mode, roleIDs, groupIDs, userIDs := parseAppAccessPolicyJSON(updated.AccessPolicy)
		if err := uc.authz.SyncAppAccessPolicy(ctx, updatedTID, updated.ID, mode, roleIDs, groupIDs, userIDs); err != nil {
			return nil, err
		}
	}

	auditTenantID := clientTenantID(updated)
	if auditTenantID == 0 {
		auditTenantID = claims.TenantID
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      auditTenantID,
		EventType:     "oauth_client.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceOAuthClient,
		TargetType:    "oauth_client",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新应用 %s (%s)", updated.Name, updated.ClientID),
		Representation: map[string]any{
			"client_id":    updated.ClientID,
			"name":         updated.Name,
			"status":       updated.Status,
			"require_pkce": updated.RequirePkce,
			"require_mfa":  updated.RequireMfa,
		},
	})

	return &v1.UpdateOAuthClientResponse{
		Client: convertOAuthClient(updated),
	}, nil
}

// DeleteOAuthClient 删除 OAuth 客户端
func (uc *OAuthClientUsecase) DeleteOAuthClient(ctx context.Context, req *v1.DeleteOAuthClientRequest) (*emptypb.Empty, error) {
	client, err := uc.ensureClientAccess(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if isFirstPartyClient(client) {
		return nil, pkgAuthz.ErrForbidden
	}

	err = uc.repo.Delete(ctx, req.Id)
	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to delete oauth client: %v", err))
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      clientTenantID(client),
		EventType:     "oauth_client.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceOAuthClient,
		TargetType:    "oauth_client",
		TargetID:      auditID(client.ID),
		TargetName:    client.Name,
		Summary:       fmt.Sprintf("删除应用 %s (%s)", client.Name, client.ClientID),
		Representation: map[string]any{
			"client_id": client.ClientID,
			"name":      client.Name,
		},
	})

	return &emptypb.Empty{}, nil
}

// RegenerateClientSecret 重新生成客户端密钥
func (uc *OAuthClientUsecase) RegenerateClientSecret(ctx context.Context, req *v1.RegenerateClientSecretRequest) (*v1.RegenerateClientSecretResponse, error) {
	client, err := uc.ensureClientAccess(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if isFirstPartyClient(client) {
		return nil, pkgAuthz.ErrForbidden
	}
	if !client.IsConfidential {
		return nil, errors.BadRequest("PUBLIC_CLIENT_NO_SECRET", "公开客户端不包含客户端密钥，无需重置")
	}

	// 生成新密钥
	plainSecret, err := generateClientSecret()
	if err != nil {
		return nil, err
	}

	// 哈希密钥用于存储
	hashedSecret, err := uc.HashClientSecret(plainSecret)
	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to hash client secret: %v", err))
		return nil, err
	}

	// 更新密钥
	if err := uc.repo.RegenerateSecret(ctx, req.Id, hashedSecret); err != nil {
		uc.log.Error(fmt.Sprintf("failed to regenerate client secret: %v", err))
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      clientTenantID(client),
		EventType:     "oauth_client.secret.regenerated",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceOAuthClient,
		TargetType:    "oauth_client",
		TargetID:      auditID(client.ID),
		TargetName:    client.Name,
		Summary:       fmt.Sprintf("重置应用 %s 的客户端密钥", client.Name),
		Representation: map[string]any{
			"client_id": client.ClientID,
		},
	})

	return &v1.RegenerateClientSecretResponse{
		ClientSecret: plainSecret,
	}, nil
}

// ==================== 类型转换 ====================

// convertOAuthClient 转换为 Proto 消息
// 注意：ClientSecret 字段置空，不在查询接口中返回
// 明文密钥仅在创建和重新生成时通过单独字段返回
func convertOAuthClient(m *ent.OAuthClient) *v1.OAuthClient {
	return &v1.OAuthClient{
		Id:                               m.ID,
		TenantId:                         clientTenantID(m),
		IsBuiltin:                        isFirstPartyClient(m),
		ClientId:                         m.ClientID,
		ClientSecret:                     "", // 不返回密钥，安全考虑
		Name:                             m.Name,
		RedirectUris:                     m.RedirectUris,
		GrantTypes:                       m.GrantTypes,
		Scopes:                           m.Scopes,
		IsConfidential:                   m.IsConfidential,
		IsThirdParty:                     m.IsThirdParty,
		TokenLifetime:                    int32(m.TokenLifetime),
		RefreshTokenLifetime:             int32(m.RefreshTokenLifetime),
		RequirePkce:                      m.RequirePkce,
		CorsOrigins:                      m.CorsOrigins,
		IdTokenLifetime:                  int32(m.IDTokenLifetime),
		RequireMfa:                       m.RequireMfa,
		AllowedAudiences:                 m.AllowedAudiences,
		PostLogoutRedirectUris:           m.PostLogoutRedirectUris,
		BackchannelLogoutUri:             m.BackchannelLogoutURI,
		BackchannelLogoutSessionRequired: m.BackchannelLogoutSessionRequired,
		CustomData:                       m.CustomData,
		AccessPolicy:                     m.AccessPolicy,
		ClaimsMapping:                    m.ClaimsMapping,
		LoginOverride:                    m.LoginOverride,
		RequireDpop:                      m.RequireDpop,
		RequirePar:                       m.RequirePar,
		AllowTokenExchange:               m.AllowTokenExchange,
		AllowedExchangeTargets:           m.AllowedExchangeTargets,
		Description:                      m.Description,
		LogoUrl:                          m.LogoURL,
		HomepageUrl:                      m.HomepageURL,
		Status:                           int32(m.Status),
		CreatedAt:                        timestamppb.New(m.CreatedAt),
		UpdatedAt:                        timestamppb.New(m.UpdatedAt),
	}
}

// convertOAuthClients 批量转换
func convertOAuthClients(clients []*ent.OAuthClient) []*v1.OAuthClient {
	result := make([]*v1.OAuthClient, 0, len(clients))
	for _, client := range clients {
		result = append(result, convertOAuthClient(client))
	}
	return result
}

// ==================== OAuth 授权记录 ====================

// OAuthConsentRepo OAuth 授权记录仓库接口
type OAuthConsentRepo interface {
	Create(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error)
	Update(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthConsent, error)
	FindByUserAndClient(ctx context.Context, userID int64, clientID string) (*ent.OAuthConsent, error)
	ListByUserID(ctx context.Context, userID int64) ([]*ent.OAuthConsent, error)
	ListByClientID(ctx context.Context, clientID string) ([]*ent.OAuthConsent, error)
	DeleteByUserAndClient(ctx context.Context, userID int64, clientID string) error
	DeleteExpired(ctx context.Context, before time.Time) (int, error)
}

// OAuthConsentUsecase OAuth 授权记录业务逻辑
type OAuthConsentUsecase struct {
	consentRepo OAuthConsentRepo
	log         *slog.Logger
}

// NewOAuthConsentUsecase 创建 OAuth 授权记录业务逻辑
func NewOAuthConsentUsecase(consentRepo OAuthConsentRepo, logger *slog.Logger) *OAuthConsentUsecase {
	return &OAuthConsentUsecase{
		consentRepo: consentRepo,
		log:         logger,
	}
}

// CreateConsent 创建授权记录
func (uc *OAuthConsentUsecase) CreateConsent(ctx context.Context, userID int64, clientID string, scopes []string, remember bool) (*ent.OAuthConsent, error) {
	consent := &ent.OAuthConsent{
		UserID:   userID,
		ClientID: clientID,
		Scopes:   scopes,
		Remember: remember,
	}

	return uc.consentRepo.Create(ctx, consent)
}

// UpdateConsent 更新授权记录
func (uc *OAuthConsentUsecase) UpdateConsent(ctx context.Context, id int64, scopes []string, remember bool) (*ent.OAuthConsent, error) {
	consent := &ent.OAuthConsent{
		ID:       id,
		Scopes:   scopes,
		Remember: remember,
	}

	return uc.consentRepo.Update(ctx, consent)
}

// DeleteConsent 删除授权记录
func (uc *OAuthConsentUsecase) DeleteConsent(ctx context.Context, id int64) error {
	return uc.consentRepo.Delete(ctx, id)
}

// GetConsent 获取授权记录
func (uc *OAuthConsentUsecase) GetConsent(ctx context.Context, id int64) (*ent.OAuthConsent, error) {
	return uc.consentRepo.FindByID(ctx, id)
}

// GetConsentByUserAndClient 获取用户对客户端的授权记录
func (uc *OAuthConsentUsecase) GetConsentByUserAndClient(ctx context.Context, userID int64, clientID string) (*ent.OAuthConsent, error) {
	return uc.consentRepo.FindByUserAndClient(ctx, userID, clientID)
}

// ListUserConsents 列出用户的所有授权记录
func (uc *OAuthConsentUsecase) ListUserConsents(ctx context.Context, userID int64) ([]*ent.OAuthConsent, error) {
	return uc.consentRepo.ListByUserID(ctx, userID)
}

// RevokeConsent 撤销用户对客户端的授权
func (uc *OAuthConsentUsecase) RevokeConsent(ctx context.Context, userID int64, clientID string) error {
	return uc.consentRepo.DeleteByUserAndClient(ctx, userID, clientID)
}

// CheckConsent 检查用户是否已授权客户端
// 返回：已授权的 scope 列表，是否需要重新授权
func (uc *OAuthConsentUsecase) CheckConsent(ctx context.Context, userID int64, clientID string, requestedScopes []string) ([]string, bool, error) {
	// 查询授权记录
	consent, err := uc.consentRepo.FindByUserAndClient(ctx, userID, clientID)
	if err != nil {
		return nil, true, err
	}

	// 无授权记录，需要授权
	if consent == nil {
		return nil, true, nil
	}

	// 检查授权范围是否覆盖请求范围
	authorizedScopes := consent.Scopes
	needNewConsent := false

	// 检查请求的 scope 是否都已授权
	for _, reqScope := range requestedScopes {
		found := false
		for _, authScope := range authorizedScopes {
			if reqScope == authScope {
				found = true
				break
			}
		}
		if !found {
			needNewConsent = true
			break
		}
	}

	// 如果需要新的授权且用户选择了记住，则更新授权范围
	if needNewConsent && consent.Remember {
		// 合并授权范围
		newScopes := mergeScopes(authorizedScopes, requestedScopes)
		_, err = uc.consentRepo.Update(ctx, &ent.OAuthConsent{
			ID:     consent.ID,
			Scopes: newScopes,
		})
		if err != nil {
			return nil, true, err
		}
		return newScopes, false, nil
	}

	// 如果不需要新授权，返回已授权的范围
	if !needNewConsent {
		return authorizedScopes, false, nil
	}

	// 需要重新授权
	return nil, true, nil
}

// mergeScopes 合并授权范围（去重）
func mergeScopes(scopes1, scopes2 []string) []string {
	scopeMap := make(map[string]bool)
	for _, scope := range scopes1 {
		scopeMap[scope] = true
	}
	for _, scope := range scopes2 {
		scopeMap[scope] = true
	}

	result := make([]string, 0, len(scopeMap))
	for scope := range scopeMap {
		result = append(result, scope)
	}
	return result
}

// CleanupExpiredConsents 清理过期的授权记录
func (uc *OAuthConsentUsecase) CleanupExpiredConsents(ctx context.Context, days int) (int, error) {
	before := time.Now().AddDate(0, 0, -days)
	return uc.consentRepo.DeleteExpired(ctx, before)
}

// ==================== OAuth 授权流程 ====================

const (
	authorizationCodeLifetime   = 10 * time.Minute
	defaultAccessTokenLifetime  = 12 * time.Hour
	defaultRefreshTokenLifetime = 7 * 24 * time.Hour
)

type AuthorizationCode struct {
	SourceAccessJTI     string
	SourceSessionID     int64
	IsSuper             bool
	Nonce               string
	Code                string
	ClientID            string
	UserID              int64
	TenantID            int64
	RedirectURI         string
	Scopes              []string
	CodeChallenge       string
	CodeChallengeMethod string
	ExpiresAt           time.Time
	CreatedAt           time.Time
}

// ConsentRequestPayload 暂存于 Redis 的一次性 OAuth 授权确认上下文。
type ConsentRequestPayload struct {
	Nonce               string   `json:"nonce,omitempty"`
	ClientID            string   `json:"client_id"`
	UserID              int64    `json:"user_id"`
	TenantID            int64    `json:"tenant_id"`
	RedirectURI         string   `json:"redirect_uri"`
	Scopes              []string `json:"scopes"`
	State               string   `json:"state"`
	CodeChallenge       string   `json:"code_challenge"`
	CodeChallengeMethod string   `json:"code_challenge_method"`
	SourceSessionID     int64    `json:"source_session_id,omitempty"`
}

type AuthorizationCodeRepo interface {
	Save(context.Context, *AuthorizationCode) error
	Consume(context.Context, string) (*AuthorizationCode, error)
	SaveConsentRequest(context.Context, string, *ConsentRequestPayload, time.Duration) error
	ConsumeConsentRequest(context.Context, string) (*ConsentRequestPayload, error)
}

// OAuthAuthUsecase OAuth 授权业务逻辑
type OAuthAuthUsecase struct {
	oidc           *OIDCUsecase
	clientRepo     OAuthClientRepo
	codeRepo       AuthorizationCodeRepo
	tokenRepo      OAuthTokenRepo
	consentRepo    OAuthConsentRepo
	accountRepo    AccountRepo
	sessionRepo    LoginSessionRepo
	authz          AuthorizationService
	tokens         *Tokens
	revocations    TokenRevocationRepo
	flowStore      LoginFlowStore
	authConf       *conf.Auth
	eventPublisher event.Publisher
	log            *slog.Logger
}

// NewOAuthAuthUsecase 创建 OAuth 授权业务逻辑
func NewOAuthAuthUsecase(
	oidc *OIDCUsecase,
	clientRepo OAuthClientRepo,
	codeRepo AuthorizationCodeRepo,
	tokenRepo OAuthTokenRepo,
	consentRepo OAuthConsentRepo,
	accountRepo AccountRepo,
	sessionRepo LoginSessionRepo,
	authz AuthorizationService,
	tokens *Tokens,
	revocations TokenRevocationRepo,
	flowStore LoginFlowStore,
	authConf *conf.Auth,
	eventPublisher event.Publisher,
	logger *slog.Logger,
) *OAuthAuthUsecase {
	return &OAuthAuthUsecase{
		oidc:           oidc,
		clientRepo:     clientRepo,
		codeRepo:       codeRepo,
		tokenRepo:      tokenRepo,
		consentRepo:    consentRepo,
		accountRepo:    accountRepo,
		sessionRepo:    sessionRepo,
		authz:          authz,
		tokens:         tokens,
		revocations:    revocations,
		flowStore:      flowStore,
		authConf:       authConf,
		eventPublisher: eventPublisher,
		log:            logger,
	}
}

// AuthorizeRequest 授权请求
type AuthorizeRequest struct {
	Nonce               string
	ClientID            string
	RedirectURI         string
	ResponseType        string
	Scope               string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	UserID              int64
	TenantID            int64
	SourceSessionID     int64
}

// BrowserAuthorizeResult 浏览器 OIDC 授权端点决策结果（跳转地址或已签发授权码）。
type BrowserAuthorizeResult struct {
	RedirectURL string
	Code        string
	State       string
}

// SessionSatisfiesMFA 判断登录会话认证方法是否已完成多因素认证。
func SessionSatisfiesMFA(authMethods []string) bool {
	for _, method := range authMethods {
		switch strings.ToLower(strings.TrimSpace(method)) {
		case "mfa", "otp", "totp", "hwk", "webauthn", "passkey":
			return true
		}
	}
	return false
}

// AuthorizeResponse 授权响应
type AuthorizeResponse struct {
	Code  string
	State string
}

type oauthProtocolTokenPair struct {
	AccessToken      string
	RefreshToken     string
	AccessJTI        string
	RefreshJTI       string
	TokenType        string
	ExpiresIn        int64
	Scope            string
	IDToken          string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type oauthIntrospection struct {
	Active    bool
	Scope     string
	ClientID  string
	TokenType string
	ExpiresAt int64
	IssuedAt  int64
	NotBefore int64
	Subject   string
	Audience  string
	Issuer    string
	JTI       string
	UserID    int64
	TenantID  int64
	IsSuper   bool
	ACR       string
	AuthTime  int64
}

func parseScopes(scope string) []string { return strings.Fields(scope) }

func filterScopes(requested, allowed []string) []string {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, scope := range allowed {
		allowedSet[scope] = struct{}{}
	}
	filtered := make([]string, 0, len(requested))
	for _, scope := range requested {
		if _, ok := allowedSet[scope]; ok {
			filtered = append(filtered, scope)
		}
	}
	return filtered
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func validPKCEValue(value string) bool {
	if len(value) < 43 || len(value) > 128 {
		return false
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '.' || char == '_' || char == '~' {
			continue
		}
		return false
	}
	return true
}

func (uc *OAuthAuthUsecase) validateOAuthClient(ctx context.Context, clientID, clientSecret string) (*ent.OAuthClient, error) {
	client, err := uc.clientRepo.FindByClientID(ctx, clientID)
	if err != nil || client.Status != 1 {
		return nil, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	if client.IsConfidential && bcrypt.CompareHashAndPassword([]byte(client.ClientSecret), []byte(clientSecret)) != nil {
		return nil, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	return client, nil
}

func (uc *OAuthAuthUsecase) validateConfidentialOAuthClient(ctx context.Context, clientID, clientSecret string) (*ent.OAuthClient, error) {
	client, err := uc.clientRepo.FindByClientID(ctx, clientID)
	if err != nil || client.Status != 1 || !client.IsConfidential || clientSecret == "" ||
		bcrypt.CompareHashAndPassword([]byte(client.ClientSecret), []byte(clientSecret)) != nil {
		return nil, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	return client, nil
}

func oauthBasicCredentials(ctx context.Context) (string, string, bool, error) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return "", "", false, nil
	}
	authorization := strings.TrimSpace(tr.RequestHeader().Get("Authorization"))
	if authorization == "" {
		return "", "", false, nil
	}
	parts := strings.Fields(authorization)
	if len(parts) == 0 || !strings.EqualFold(parts[0], "Basic") {
		return "", "", false, nil
	}
	if len(parts) != 2 {
		return "", "", true, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", true, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	clientID, clientSecret, found := strings.Cut(string(decoded), ":")
	if !found {
		return "", "", true, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	clientID, err = url.QueryUnescape(clientID)
	if err != nil {
		return "", "", true, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	clientSecret, err = url.QueryUnescape(clientSecret)
	if err != nil {
		return "", "", true, NewOAuthError(OAuthErrInvalidClient, "客户端认证失败")
	}
	return clientID, clientSecret, true, nil
}

func resolveOAuthTokenCredentials(ctx context.Context, bodyClientID, bodyClientSecret string) (string, string, error) {
	clientID, clientSecret, basic, err := oauthBasicCredentials(ctx)
	if err != nil {
		return "", "", err
	}
	if !basic {
		return bodyClientID, bodyClientSecret, nil
	}
	if (bodyClientID != "" && bodyClientID != clientID) || bodyClientSecret != "" {
		return "", "", NewOAuthError(OAuthErrInvalidClient, "Basic 与请求体客户端凭据冲突")
	}
	return clientID, clientSecret, nil
}

func requireOAuthBasicCredentials(ctx context.Context) (string, string, error) {
	clientID, clientSecret, basic, err := oauthBasicCredentials(ctx)
	if err != nil {
		return "", "", err
	}
	if !basic || clientID == "" {
		return "", "", NewOAuthError(OAuthErrInvalidClient, "必须使用 HTTP Basic 客户端认证")
	}
	return clientID, clientSecret, nil
}

func (uc *OAuthAuthUsecase) generateAuthorizationCode(ctx context.Context, req *ConsentRequestPayload, client *ent.OAuthClient) (string, error) {
	actor, _ := authn.FromContext(ctx)
	if isFirstPartyClient(client) && (actor.SubjectType != authn.SubjectUser || (actor.TokenID == "" && req.SourceSessionID <= 0) || (actor.ClientID != "" && !IsFirstPartyClientID(actor.ClientID))) {
		return "", NewOAuthError(OAuthErrAccessDenied, "授权请求与当前身份不匹配")
	}
	code, err := utils.GenerateRandomString(32)
	if err != nil {
		return "", NewOAuthError(OAuthErrServerError, "生成授权码失败")
	}
	now := time.Now()
	err = uc.codeRepo.Save(ctx, &AuthorizationCode{
		Code: code, ClientID: client.ClientID, UserID: req.UserID, TenantID: req.TenantID, RedirectURI: req.RedirectURI,
		Scopes: req.Scopes, CodeChallenge: req.CodeChallenge, CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce: req.Nonce, IsSuper: isFirstPartyClient(client) && actor.IsSuper, SourceAccessJTI: actor.TokenID,
		SourceSessionID: req.SourceSessionID, CreatedAt: now, ExpiresAt: now.Add(authorizationCodeLifetime),
	})
	if err != nil {
		return "", NewOAuthError(OAuthErrServerError, "保存授权码失败")
	}
	return code, nil
}

func (uc *OAuthAuthUsecase) exchangeAuthorizationCode(ctx context.Context, code, clientID, clientSecret, redirectURI, verifier string) (*oauthProtocolTokenPair, error) {
	client, err := uc.validateOAuthClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	if !containsString(client.GrantTypes, "authorization_code") {
		return nil, NewOAuthError(OAuthErrUnauthorizedClient, "客户端无权使用 authorization_code")
	}
	// 授权码只允许被原子消费一次；后续校验失败也不能让攻击者反复试探 PKCE 或 redirect_uri。
	authCode, err := uc.codeRepo.Consume(ctx, code)
	if err != nil || time.Now().After(authCode.ExpiresAt) {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "授权码无效或已过期")
	}
	if authCode.ClientID != clientID || !clientAcceptsTenant(client, authCode.TenantID) || authCode.RedirectURI != redirectURI || !validClientRedirect(client, redirectURI) {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "授权码与客户端不匹配")
	}
	if (client.RequirePkce || !client.IsConfidential) && authCode.CodeChallenge == "" {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "该客户端的授权码必须使用 PKCE")
	}
	if authCode.CodeChallenge != "" {
		if authCode.CodeChallengeMethod != "S256" && authCode.CodeChallengeMethod != "plain" {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "授权码 PKCE 方法无效")
		}
		if verifier == "" {
			return nil, NewOAuthError(OAuthErrMissingCodeVerifier, "必须提供 code_verifier")
		}
		if !validPKCEValue(verifier) {
			return nil, NewOAuthError(OAuthErrInvalidCodeVerifier, "code_verifier 格式无效")
		}
		expected := verifier
		if authCode.CodeChallengeMethod == "S256" {
			expected = PKCES256(verifier)
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(authCode.CodeChallenge)) != 1 {
			return nil, NewOAuthError(OAuthErrInvalidCodeVerifier, "code_verifier 不匹配")
		}
	}
	userRevoked, err := uc.revocations.IsUserRevoked(ctx, authCode.UserID, authCode.CreatedAt)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "无法检查授权码用户状态")
	}
	if userRevoked {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "授权码已因用户登出失效")
	}
	if authCode.SourceAccessJTI != "" {
		revoked, revErr := uc.revocations.IsRevoked(ctx, authCode.SourceAccessJTI)
		if revErr != nil {
			return nil, NewOAuthError(OAuthErrServerError, "无法检查授权来源令牌状态")
		}
		if revoked {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "登录会话已失效")
		}
	}
	if authCode.SourceSessionID > 0 && uc.sessionRepo != nil {
		sess, sessErr := uc.sessionRepo.GetByID(middleware.SkipTenantScope(ctx), authCode.SourceSessionID)
		if sessErr != nil || !IsSessionActive(sess) {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "登录会话已失效")
		}
	}
	var idToken string
	if containsScope(authCode.Scopes, "openid") {
		idToken, _, err = uc.oidc.GenerateIDToken(ctx, authCode.TenantID, client, authCode.UserID, authCode.Scopes, authCode.Nonce)
		if err != nil {
			return nil, err
		}
	}
	actor := authn.Claims{UserID: authCode.UserID, TenantID: authCode.TenantID, IsSuper: authCode.IsSuper, TokenID: authCode.SourceAccessJTI}
	// 授权码换票始终为目标应用签发独立令牌族，避免从控制台跳转到 MindCore 等第一方应用时把控制台自身的刷新令牌轮换吊销。
	pair, err := uc.issueOAuthUser(ctx, client, actor, authCode.Scopes, authCode.CreatedAt)
	if err != nil {
		return nil, err
	}
	pair.IDToken = idToken
	return pair, nil
}

// 第一方客户端通过 Bearer 换票时延续原登录令牌族；通过浏览器 IdP Cookie 单点登录时签发独立子应用令牌对，避免吊销控制台既有会话。
func (uc *OAuthAuthUsecase) issueAuthorizationGrant(ctx context.Context, client *ent.OAuthClient, actor authn.Claims, scopes []string, issuedAt time.Time) (*oauthProtocolTokenPair, error) {
	if !isFirstPartyClient(client) || actor.TokenID == "" {
		return uc.issueOAuthUser(ctx, client, actor, scopes, issuedAt)
	}
	refreshJTI, _, err := uc.revocations.RefreshForAccess(ctx, actor.TokenID)
	if err != nil {
		return nil, err
	}
	if refreshJTI == "" {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "登录会话已失效")
	}
	familyID, found, err := uc.revocations.FamilyForRefresh(ctx, refreshJTI)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "登录会话已失效")
	}
	pair, err := uc.issueOAuthUser(ctx, client, actor, scopes, issuedAt)
	if err != nil {
		return nil, err
	}
	return uc.rotateOAuthPair(ctx, pair, familyID, refreshJTI, actor.UserID, issuedAt)
}

func (uc *OAuthAuthUsecase) issueOAuthUser(ctx context.Context, client *ent.OAuthClient, actor authn.Claims, scopes []string, grantIssuedAt time.Time) (*oauthProtocolTokenPair, error) {
	userID, tenantID := actor.UserID, actor.TenantID
	isSuper := false
	if isFirstPartyClient(client) {
		account, err := uc.accountRepo.FindByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		// 换票、续期都受原登录身份和账号当前状态约束；切租户仅对仍具超管身份的会话有效。
		isSuper = actor.IsSuper && account.IsSuper
		if account.Status != 1 || (!isSuper && account.TenantID != tenantID) {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "账号状态或租户无效")
		}
	}
	accessTTL := time.Duration(client.TokenLifetime) * time.Second
	if accessTTL <= 0 {
		accessTTL = defaultAccessTokenLifetime
	}
	refreshTTL := time.Duration(client.RefreshTokenLifetime) * time.Second
	if refreshTTL <= 0 {
		refreshTTL = defaultRefreshTokenLifetime
	}
	issueRefresh := containsString(client.GrantTypes, "refresh_token")
	var (
		pair *TokenPair
		err  error
	)
	if issueRefresh {
		pair, err = uc.tokens.IssueOAuthUser(userID, tenantID, isSuper, scopes, client.ClientID, accessTTL, refreshTTL)
	} else {
		pair, err = uc.tokens.IssueOAuthUserAccess(userID, tenantID, isSuper, scopes, client.ClientID, accessTTL)
	}
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "生成令牌失败")
	}
	if issueRefresh {
		registered, err := uc.revocations.RegisterTokenPair(ctx, TokenPairRegistration{
			UserID:           userID,
			AccessJTI:        pair.AccessJTI,
			RefreshJTI:       pair.RefreshJTI,
			AccessExpiresAt:  pair.ExpiresAt,
			RefreshExpiresAt: pair.RefreshExpiresAt,
			GrantIssuedAt:    grantIssuedAt,
			TokenIssuedAt:    pair.IssuedAt,
		})
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "记录令牌关联失败")
		}
		if !registered {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "授权凭据已因用户登出失效")
		}
	} else {
		registered, err := uc.revocations.TrackUserToken(ctx, userID, pair.ExpiresAt, grantIssuedAt, pair.IssuedAt)
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "记录用户令牌失败")
		}
		if !registered {
			return nil, NewOAuthError(OAuthErrInvalidGrant, "授权凭据已因用户登出失效")
		}
	}
	scope := strings.Join(scopes, " ")
	userIDValue := userID
	token := &OAuthToken{
		TenantID: tenantID, ClientID: client.ClientID, UserID: &userIDValue, AccessTokenJTI: pair.AccessJTI,
		TokenType: "Bearer", Scope: scope, AccessExpiresAt: pair.ExpiresAt,
		Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if issueRefresh {
		refreshJTI := pair.RefreshJTI
		refreshExpiresAt := pair.RefreshExpiresAt
		token.RefreshTokenJTI = &refreshJTI
		token.RefreshExpiresAt = &refreshExpiresAt
	}
	if err := uc.tokenRepo.Create(ctx, token); err != nil {
		uc.log.Warn("persist_oauth_token_failed", slog.Any("error", err))
	}
	return &oauthProtocolTokenPair{
		AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken,
		AccessJTI: pair.AccessJTI, RefreshJTI: pair.RefreshJTI, TokenType: "Bearer",
		ExpiresIn: int64(accessTTL.Seconds()), Scope: scope,
		AccessExpiresAt: pair.ExpiresAt, RefreshExpiresAt: pair.RefreshExpiresAt,
	}, nil
}

func (uc *OAuthAuthUsecase) refreshTokenWithRotation(ctx context.Context, raw, clientID, clientSecret string, scopes []string) (*oauthProtocolTokenPair, error) {
	client, err := uc.validateOAuthClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	if !containsString(client.GrantTypes, "refresh_token") {
		return nil, NewOAuthError(OAuthErrUnauthorizedClient, "客户端无权使用 refresh_token")
	}
	claims, err := uc.tokens.ParseRefresh(raw)
	if err != nil || claims.ClientID != clientID || claims.Subject != "user" || claims.UserID <= 0 || !clientAcceptsTenant(client, claims.TenantID) {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "刷新令牌无效")
	}
	familyID, found, err := uc.revocations.FamilyForRefresh(ctx, claims.ID)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "无法读取刷新令牌族")
	}
	if !found {
		return nil, NewOAuthError(OAuthErrInvalidGrant, "刷新令牌会话已失效")
	}
	checkRefreshState := func() error {
		rotatedTo, err := uc.revocations.RotatedTo(ctx, claims.ID)
		if err != nil {
			return NewOAuthError(OAuthErrServerError, "无法检查刷新令牌状态")
		}
		if rotatedTo != "" {
			redisErr := uc.revocations.RevokeFamilyAndTokens(ctx, familyID, claims.ExpiresAt.Time, nil)
			dbErr := uc.tokenRepo.RevokeByFamily(ctx, familyID, "refresh_replay")
			if redisErr != nil || dbErr != nil {
				return NewOAuthError(OAuthErrServerError, "撤销重放令牌族失败")
			}
			return NewOAuthError(OAuthErrInvalidGrant, "刷新令牌已被使用")
		}
		jtiRevoked, err := uc.revocations.IsRevoked(ctx, claims.ID)
		if err != nil {
			return NewOAuthError(OAuthErrServerError, "无法检查刷新令牌状态")
		}
		if jtiRevoked {
			return NewOAuthError(OAuthErrInvalidGrant, "刷新令牌已被吊销")
		}
		userRevoked, err := uc.revocations.IsUserRevoked(ctx, claims.UserID, claims.IssuedAt.Time)
		if err != nil {
			return NewOAuthError(OAuthErrServerError, "无法检查用户令牌状态")
		}
		if userRevoked {
			return NewOAuthError(OAuthErrInvalidGrant, "用户令牌已被吊销")
		}
		revoked, err := uc.revocations.IsFamilyRevoked(ctx, familyID)
		if err != nil {
			return NewOAuthError(OAuthErrServerError, "无法检查令牌族状态")
		}
		if revoked {
			return NewOAuthError(OAuthErrInvalidGrant, "令牌族已被吊销")
		}
		return nil
	}
	if err := checkRefreshState(); err != nil {
		return nil, err
	}
	owner, locked, err := uc.revocations.AcquireRefreshLock(ctx, claims.ID, 30*time.Second)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "无法锁定刷新令牌")
	}
	if !locked {
		return nil, NewOAuthError(OAuthErrInvalidRequest, "正在刷新令牌")
	}
	defer func() { _ = uc.revocations.ReleaseRefreshLock(ctx, claims.ID, owner) }()
	if err := checkRefreshState(); err != nil {
		return nil, err
	}
	if len(scopes) == 0 {
		scopes = filterScopes(claims.Scopes(), client.Scopes)
	} else {
		originalScopes := claims.Scopes()
		for _, scope := range scopes {
			if !containsString(originalScopes, scope) || !containsString(client.Scopes, scope) {
				return nil, NewOAuthError(OAuthErrInvalidScope, "请求的 scope 超出原令牌或客户端授权范围")
			}
		}
	}
	if len(scopes) == 0 {
		return nil, NewOAuthError(OAuthErrInvalidScope, "没有有效的权限范围")
	}
	actor := authn.Claims{UserID: claims.UserID, TenantID: claims.TenantID, IsSuper: claims.IsSuper}
	pair, err := uc.issueOAuthUser(ctx, client, actor, scopes, claims.IssuedAt.Time)
	if err != nil {
		return nil, err
	}
	if stateErr := checkRefreshState(); stateErr != nil {
		if cleanupErr := uc.discardOAuthPair(ctx, pair); cleanupErr != nil {
			return nil, NewOAuthError(OAuthErrServerError, "清理并发签发令牌失败")
		}
		return nil, stateErr
	}
	return uc.rotateOAuthPair(ctx, pair, familyID, claims.ID, claims.UserID, claims.IssuedAt.Time)
}

func (uc *OAuthAuthUsecase) discardOAuthPair(ctx context.Context, pair *oauthProtocolTokenPair) error {
	if err := uc.revocations.RevokeFamilyAndTokens(ctx, pair.RefreshJTI, pair.RefreshExpiresAt, map[string]time.Time{
		pair.AccessJTI:  pair.AccessExpiresAt,
		pair.RefreshJTI: pair.RefreshExpiresAt,
	}); err != nil {
		return err
	}
	return uc.tokenRepo.Revoke(ctx, pair.AccessJTI, "refresh_state_changed")
}

func (uc *OAuthAuthUsecase) rotateOAuthPair(ctx context.Context, pair *oauthProtocolTokenPair, familyID, refreshJTI string, userID int64, issuedAt time.Time) (*oauthProtocolTokenPair, error) {
	rotated, err := uc.revocations.MarkRotated(
		ctx, familyID, refreshJTI, pair.RefreshJTI, userID,
		issuedAt, pair.AccessExpiresAt, pair.RefreshExpiresAt,
	)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "记录刷新轮换失败")
	}
	if !rotated {
		if cleanupErr := uc.discardOAuthPair(ctx, pair); cleanupErr != nil {
			return nil, NewOAuthError(OAuthErrServerError, "清理并发签发令牌失败")
		}
		return nil, NewOAuthError(OAuthErrInvalidGrant, "刷新令牌已被吊销")
	}
	if err := uc.tokenRepo.UpdateRotation(ctx, refreshJTI, pair.RefreshJTI); err != nil {
		uc.log.Warn("persist_oauth_rotation_failed", slog.Any("error", err))
	}
	return pair, nil
}

func (uc *OAuthAuthUsecase) generateClientCredentialsToken(ctx context.Context, clientID, clientSecret string, scopes []string) (*oauthProtocolTokenPair, error) {
	client, err := uc.validateConfidentialOAuthClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	if !containsString(client.GrantTypes, "client_credentials") {
		return nil, NewOAuthError(OAuthErrUnauthorizedClient, "客户端无权使用 client_credentials")
	}
	scopes = filterScopes(scopes, client.Scopes)
	if len(scopes) == 0 {
		return nil, NewOAuthError(OAuthErrInvalidScope, "没有有效的权限范围")
	}
	ttl := time.Duration(client.TokenLifetime) * time.Second
	if ttl <= 0 {
		ttl = defaultAccessTokenLifetime
	}
	tid := clientTenantID(client)
	pair, err := uc.tokens.IssueOAuthClient(client.ClientID, tid, scopes, ttl)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "生成令牌失败")
	}
	scope := strings.Join(scopes, " ")
	if err := uc.tokenRepo.Create(ctx, &OAuthToken{
		TenantID: tid, ClientID: client.ClientID, UserID: nil, AccessTokenJTI: pair.AccessJTI,
		TokenType: "Bearer", Scope: scope, AccessExpiresAt: pair.ExpiresAt, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}); err != nil {
		uc.log.Warn("persist_oauth_client_token_failed", slog.Any("error", err))
	}
	return &oauthProtocolTokenPair{AccessToken: pair.AccessToken, TokenType: "Bearer", ExpiresIn: int64(ttl.Seconds()), Scope: scope}, nil
}

func (uc *OAuthAuthUsecase) introspectToken(ctx context.Context, raw, ownerClientID string) (*oauthIntrospection, error) {
	claims, err := uc.tokens.Parse(raw)
	if err != nil {
		return &oauthIntrospection{}, nil
	}
	if ownerClientID != "" && claims.ClientID != ownerClientID {
		return &oauthIntrospection{}, nil
	}
	revoked, err := uc.revocations.IsRevoked(ctx, claims.ID)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "无法检查令牌状态")
	}
	if revoked {
		return &oauthIntrospection{}, nil
	}
	if claims.UserID > 0 {
		userRevoked, err := uc.revocations.IsUserRevoked(ctx, claims.UserID, claims.IssuedAt.Time)
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "无法检查用户令牌状态")
		}
		if userRevoked {
			return &oauthIntrospection{}, nil
		}
		familyRevoked, err := uc.oauthTokenFamilyRevoked(ctx, claims)
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "无法检查令牌族状态")
		}
		if familyRevoked {
			return &oauthIntrospection{}, nil
		}
	}
	response := &oauthIntrospection{
		Active: true, Scope: claims.Scope, ClientID: claims.ClientID, TokenType: "Bearer", ExpiresAt: claims.ExpiresAt.Unix(),
		IssuedAt: claims.IssuedAt.Unix(), NotBefore: claims.NotBefore.Unix(), Subject: claims.Subject,
		Audience: strings.Join(claims.Audience, " "), Issuer: claims.Issuer, JTI: claims.ID,
		UserID: claims.UserID, TenantID: claims.TenantID, IsSuper: claims.IsSuper,
	}
	if claims.Type == TokenTypeAccess {
		response.ACR = "urn:ietf:params:acrf:rba"
	}
	return response, nil
}

func (uc *OAuthAuthUsecase) oauthTokenFamilyRevoked(ctx context.Context, claims *TokenClaims) (bool, error) {
	if claims == nil || claims.ClientID == "" || claims.UserID <= 0 {
		return false, nil
	}
	refreshJTI := claims.ID
	if claims.Type == TokenTypeAccess {
		mapped, _, err := uc.revocations.RefreshForAccess(ctx, claims.ID)
		if err != nil {
			return false, err
		}
		if mapped == "" {
			return true, nil
		}
		refreshJTI = mapped
	} else if claims.Type != TokenTypeRefresh {
		return false, nil
	}
	familyID, found, err := uc.revocations.FamilyForRefresh(ctx, refreshJTI)
	if err != nil {
		return false, err
	}
	if !found {
		return true, nil
	}
	return uc.revocations.IsFamilyRevoked(ctx, familyID)
}

func (uc *OAuthAuthUsecase) revokeToken(ctx context.Context, raw, ownerClientID string) error {
	claims, err := uc.tokens.Parse(raw)
	if err != nil {
		return nil
	}
	if claims.ClientID != ownerClientID {
		// RFC 7009 对无效令牌保持幂等成功；跨客户端令牌按无效令牌处理，但绝不能代为吊销。
		return nil
	}
	if err := uc.revocations.Revoke(ctx, claims.ID, claims.ExpiresAt.Time); err != nil {
		return NewOAuthError(OAuthErrServerError, "撤销令牌失败")
	}
	if err := uc.tokenRepo.Revoke(ctx, claims.ID, "oauth_revoke"); err != nil {
		return NewOAuthError(OAuthErrServerError, "持久化令牌吊销失败")
	}
	return nil
}

// Authorize 处理授权请求
func (uc *OAuthAuthUsecase) Authorize(ctx context.Context, req *AuthorizeRequest) (*AuthorizeResponse, error) {
	client, scopes, err := uc.validateAuthorizeRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	code, err := uc.generateAuthorizationCode(ctx, &ConsentRequestPayload{
		UserID: req.UserID, TenantID: req.TenantID, RedirectURI: req.RedirectURI,
		Scopes: scopes, CodeChallenge: req.CodeChallenge, CodeChallengeMethod: req.CodeChallengeMethod, Nonce: req.Nonce,
	}, client)
	if err != nil {
		return nil, err
	}
	return &AuthorizeResponse{Code: code, State: req.State}, nil
}

// TokenRequest Token 请求
type TokenRequest struct {
	GrantType    string
	Code         string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
	Scope        string
}

// TokenResponse Token 响应
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}

// Token 处理 Token 请求
func (uc *OAuthAuthUsecase) Token(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	switch req.GrantType {
	case "authorization_code":
		return uc.handleAuthorizationCodeGrant(ctx, req)
	case "refresh_token":
		return uc.handleRefreshTokenGrant(ctx, req)
	case "client_credentials":
		return uc.handleClientCredentialsGrant(ctx, req)
	default:
		return nil, NewOAuthError(OAuthErrUnsupportedGrantType, "不支持的 grant_type")
	}
}

// handleAuthorizationCodeGrant 处理授权码授权
func (uc *OAuthAuthUsecase) handleAuthorizationCodeGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 使用授权码换取 Token
	tokenPair, err := uc.exchangeAuthorizationCode(
		ctx,
		req.Code,
		req.ClientID,
		req.ClientSecret,
		req.RedirectURI,
		req.CodeVerifier,
	)

	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to exchange authorization code: %v", err))
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  tokenPair.AccessToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		RefreshToken: tokenPair.RefreshToken,
		Scope:        tokenPair.Scope,
		IDToken:      tokenPair.IDToken,
	}, nil
}

// handleRefreshTokenGrant 处理刷新 Token 授权（使用轮换机制防止重放攻击）
func (uc *OAuthAuthUsecase) handleRefreshTokenGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 解析 scope
	scopes := parseScopes(req.Scope)

	// 使用 refresh_token 刷新 Token（增强的轮换机制）
	// 检测重放攻击，自动撤销整个 Token 家族
	tokenPair, err := uc.refreshTokenWithRotation(
		ctx,
		req.RefreshToken,
		req.ClientID,
		req.ClientSecret,
		scopes,
	)

	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to refresh token: %v", err))
		return nil, err
	}

	// 发布 Token 刷新成功事件
	if uc.eventPublisher != nil {
		// 从新 token 解析用户信息
		claims, parseErr := uc.introspectToken(ctx, tokenPair.AccessToken, "")
		if parseErr == nil {
			evt := event.NewSessionEvent(event.EventTokenRefreshed, 0, claims.UserID, claims.TenantID).
				WithMetadata("client_id", req.ClientID).
				WithMetadata("scope", tokenPair.Scope)
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}
	}

	return &TokenResponse{
		AccessToken:  tokenPair.AccessToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		RefreshToken: tokenPair.RefreshToken,
		Scope:        tokenPair.Scope,
		IDToken:      tokenPair.IDToken,
	}, nil
}

// handleClientCredentialsGrant 处理客户端凭证授权
func (uc *OAuthAuthUsecase) handleClientCredentialsGrant(ctx context.Context, req *TokenRequest) (*TokenResponse, error) {
	// 解析 scope
	scopes := parseScopes(req.Scope)

	// 生成 client_credentials Token
	tokenPair, err := uc.generateClientCredentialsToken(
		ctx,
		req.ClientID,
		req.ClientSecret,
		scopes,
	)

	if err != nil {
		uc.log.Error(fmt.Sprintf("failed to generate client credentials token: %v", err))
		return nil, err
	}

	return &TokenResponse{
		AccessToken: tokenPair.AccessToken,
		TokenType:   tokenPair.TokenType,
		ExpiresIn:   tokenPair.ExpiresIn,
		Scope:       tokenPair.Scope,
		IDToken:     tokenPair.IDToken,
	}, nil
}

// IntrospectRequest Token 内省请求
type IntrospectRequest struct {
	Token         string
	TokenTypeHint string // access_token/refresh_token
	ClientID      string
}

// IntrospectResponse Token 内省响应 (RFC 7662)
type IntrospectResponse struct {
	Active    bool   `json:"active"`
	Scope     string `json:"scope,omitempty"`
	ClientID  string `json:"client_id,omitempty"`
	Username  string `json:"username,omitempty"`
	TokenType string `json:"token_type,omitempty"`
	ExpiresAt int64  `json:"exp,omitempty"`
	IssuedAt  int64  `json:"iat,omitempty"`
	NotBefore int64  `json:"nbf,omitempty"`
	Subject   string `json:"sub,omitempty"`
	Audience  string `json:"aud,omitempty"`
	Issuer    string `json:"iss,omitempty"`
	JTI       string `json:"jti,omitempty"`
	UserID    int64  `json:"uid,omitempty"`
	TenantID  int64  `json:"tid,omitempty"`
	IsSuper   bool   `json:"is_super,omitempty"`
	ACR       string `json:"acr,omitempty"`
	AuthTime  int64  `json:"auth_time,omitempty"`
}

// Introspect Token 内省 (RFC 7662)
func (uc *OAuthAuthUsecase) Introspect(ctx context.Context, req *IntrospectRequest) (*IntrospectResponse, error) {
	response, err := uc.introspectToken(ctx, req.Token, req.ClientID)
	if err != nil {
		return nil, err
	}

	return &IntrospectResponse{
		Active:    response.Active,
		Scope:     response.Scope,
		ClientID:  response.ClientID,
		TokenType: response.TokenType,
		ExpiresAt: response.ExpiresAt,
		IssuedAt:  response.IssuedAt,
		NotBefore: response.NotBefore,
		Subject:   response.Subject,
		Audience:  response.Audience,
		Issuer:    response.Issuer,
		JTI:       response.JTI,
		UserID:    response.UserID,
		TenantID:  response.TenantID,
		IsSuper:   response.IsSuper,
		ACR:       response.ACR,
		AuthTime:  response.AuthTime,
	}, nil
}

// RevokeRequest Token 吊销请求 (RFC 7009)
type RevokeRequest struct {
	Token         string
	TokenTypeHint string // access_token/refresh_token
	ClientID      string
}

// Revoke Token 吊销 (RFC 7009)
func (uc *OAuthAuthUsecase) Revoke(ctx context.Context, req *RevokeRequest) error {
	return uc.revokeToken(ctx, req.Token, req.ClientID)
}

// AuthorizeFromProto 授权端点（Proto 入口）
func (uc *OAuthAuthUsecase) AuthorizeFromProto(ctx context.Context, req *v1.AuthorizeRequest) (*v1.AuthorizeResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, errors.Unauthorized("OAUTH_UNAUTHORIZED", "用户未登录")
	}
	sessionID := uc.resolveSessionIDFromContext(ctx)
	authorizeReq := &AuthorizeRequest{
		ClientID:            req.ClientId,
		RedirectURI:         req.RedirectUri,
		ResponseType:        req.ResponseType,
		Scope:               req.Scope,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce:               req.Nonce,
		UserID:              claims.UserID,
		TenantID:            claims.TenantID,
		SourceSessionID:     sessionID,
	}

	response, err := uc.Authorize(ctx, authorizeReq)
	if err != nil {
		return nil, err
	}

	return &v1.AuthorizeResponse{
		Code:        response.Code,
		State:       response.State,
		RedirectUrl: buildAuthorizeRedirectURL(req.RedirectUri, response.Code, response.State, "", ""),
	}, nil
}

func (uc *OAuthAuthUsecase) resolveConsoleBaseURL() string {
	if uc.authConf != nil {
		if base := strings.TrimRight(strings.TrimSpace(uc.authConf.ConsoleURL), "/"); base != "" {
			return base
		}
	}
	if uc.oidc != nil {
		if issuer := strings.TrimRight(strings.TrimSpace(uc.oidc.issuer), "/"); issuer != "" {
			return issuer
		}
	}
	return "http://localhost:8002"
}

func (uc *OAuthAuthUsecase) resolveSessionIDFromContext(ctx context.Context) int64 {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.TokenID == "" || uc.revocations == nil {
		return 0
	}
	refreshJTI, _, err := uc.revocations.RefreshForAccess(ctx, claims.TokenID)
	if err != nil || refreshJTI == "" {
		return 0
	}
	familyID, found, err := uc.revocations.FamilyForRefresh(ctx, refreshJTI)
	if err != nil || !found || familyID == "" {
		return 0
	}
	sessionID, mapped, err := uc.revocations.SessionForFamily(ctx, familyID)
	if err != nil || !mapped {
		return 0
	}
	return sessionID
}

// AuthorizeBrowser 标准浏览器 OIDC 302 授权决策入口：未登录跳控制台 /login，需授权跳控制台确认页，已满足条件直接 302 回传 code。
func (uc *OAuthAuthUsecase) AuthorizeBrowser(ctx context.Context, req *v1.AuthorizeRequest, sessionCookieToken, rawQuery string) (*BrowserAuthorizeResult, error) {
	if strings.TrimSpace(req.ClientId) == "" {
		return nil, NewOAuthError(OAuthErrInvalidClient, "client_id 不能为空")
	}
	// 先校验客户端与 redirect_uri 合法性，未通过登记前严禁执行重定向（防开放重定向）。
	client, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), req.ClientId)
	if err != nil {
		return nil, newOAuthErrorWithState(OAuthErrInvalidClient, "客户端不存在", req.State)
	}
	if client.Status != 1 {
		return nil, newOAuthErrorWithState(OAuthErrUnauthorizedClient, "客户端已禁用", req.State)
	}
	if !validClientRedirect(client, req.RedirectUri) {
		return nil, newOAuthErrorWithState(OAuthErrInvalidRequest, "redirect_uri 无效", req.State)
	}

	var (
		claims          authn.Claims
		sourceSessionID int64
		authenticated   bool
	)
	if strings.TrimSpace(sessionCookieToken) != "" && uc.sessionRepo != nil && uc.accountRepo != nil {
		session, sessErr := uc.sessionRepo.Get(middleware.SkipTenantScope(ctx), sessionCookieToken)
		if sessErr == nil && IsSessionActive(session) {
			account, accErr := uc.accountRepo.FindByID(middleware.SkipTenantScope(ctx), session.UserID)
			if accErr == nil && account != nil && account.Status == 1 {
				tenantID := account.TenantID
				if account.IsSuper && session.TenantID > 0 {
					tenantID = session.TenantID
				}
				claims = authn.Claims{
					SubjectType: authn.SubjectUser,
					SubjectID:   strconv.FormatInt(account.ID, 10),
					UserID:      account.ID,
					TenantID:    tenantID,
					IsSuper:     account.IsSuper,
				}
				sourceSessionID = session.ID
				authenticated = true
			}
		}
	}
	if !authenticated {
		if bearerClaims, ok := authn.FromContext(ctx); ok && bearerClaims.SubjectType == authn.SubjectUser && bearerClaims.UserID > 0 {
			claims = bearerClaims
			sourceSessionID = uc.resolveSessionIDFromContext(ctx)
			authenticated = true
		}
	}

	querySuffix := ""
	if rawQuery != "" {
		querySuffix = "?" + rawQuery
	}
	consoleBase := uc.resolveConsoleBaseURL()
	if !authenticated {
		authorizeTarget := "/oauth/authorize" + querySuffix
		return &BrowserAuthorizeResult{
			RedirectURL: consoleBase + "/login?redirect=" + url.QueryEscape(authorizeTarget),
			State:       req.State,
		}, nil
	}

	authCtx := authn.NewContext(ctx, claims)
	validatedClient, allowedScopes, valErr := uc.validateAuthorizeRequest(authCtx, &AuthorizeRequest{
		ClientID:            req.ClientId,
		RedirectURI:         req.RedirectUri,
		ResponseType:        req.ResponseType,
		Scope:               req.Scope,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce:               req.Nonce,
		UserID:              claims.UserID,
		TenantID:            claims.TenantID,
		SourceSessionID:     sourceSessionID,
	})
	if valErr != nil {
		var oauthErr *OAuthError
		if stderrors.As(valErr, &oauthErr) {
			return &BrowserAuthorizeResult{
				RedirectURL: buildAuthorizeRedirectURL(req.RedirectUri, "", req.State, oauthErr.ErrorCode, oauthErr.ErrorDescription),
				State:       req.State,
			}, nil
		}
		return nil, valErr
	}

	consentRequired := !isFirstPartyClient(validatedClient)
	if consentRequired && uc.consentRepo != nil {
		if consent, cErr := uc.consentRepo.FindByUserAndClient(authCtx, claims.UserID, validatedClient.ClientID); cErr == nil && consent != nil {
			if consent.Remember && allScopesCovered(allowedScopes, consent.Scopes) {
				consentRequired = false
			}
		}
	}
	if consentRequired {
		return &BrowserAuthorizeResult{
			RedirectURL: consoleBase + "/oauth/authorize" + querySuffix,
			State:       req.State,
		}, nil
	}

	code, codeErr := uc.generateAuthorizationCode(authCtx, &ConsentRequestPayload{
		ClientID:            validatedClient.ClientID,
		UserID:              claims.UserID,
		TenantID:            claims.TenantID,
		RedirectURI:         req.RedirectUri,
		Scopes:              allowedScopes,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce:               req.Nonce,
		SourceSessionID:     sourceSessionID,
	}, validatedClient)
	if codeErr != nil {
		var oauthErr *OAuthError
		if stderrors.As(codeErr, &oauthErr) {
			return &BrowserAuthorizeResult{
				RedirectURL: buildAuthorizeRedirectURL(req.RedirectUri, "", req.State, oauthErr.ErrorCode, oauthErr.ErrorDescription),
				State:       req.State,
			}, nil
		}
		return nil, codeErr
	}

	return &BrowserAuthorizeResult{
		RedirectURL: buildAuthorizeRedirectURL(req.RedirectUri, code, req.State, "", ""),
		Code:        code,
		State:       req.State,
	}, nil
}

func buildAuthorizeRedirectURL(redirectURI, code, state, errCode, errDesc string) string {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return redirectURI
	}
	query := parsed.Query()
	if errCode != "" {
		query.Set("error", errCode)
		if errDesc != "" {
			query.Set("error_description", errDesc)
		}
	} else if code != "" {
		query.Set("code", code)
	}
	if state != "" {
		query.Set("state", state)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func (uc *OAuthAuthUsecase) validateAuthorizeRequest(ctx context.Context, req *AuthorizeRequest) (*ent.OAuthClient, []string, error) {
	client, err := uc.clientRepo.FindByClientID(ctx, req.ClientID)
	if err != nil {
		return nil, nil, newOAuthErrorWithState(OAuthErrInvalidClient, "客户端不存在", req.State)
	}
	if client.Status != 1 {
		return nil, nil, newOAuthErrorWithState(OAuthErrUnauthorizedClient, "客户端已禁用", req.State)
	}
	if !clientAcceptsTenant(client, req.TenantID) {
		return nil, nil, newOAuthErrorWithState(OAuthErrUnauthorizedClient, "客户端不属于当前租户", req.State)
	}
	if !containsString(client.GrantTypes, "authorization_code") {
		return nil, nil, newOAuthErrorWithState(OAuthErrUnauthorizedClient, "客户端无权使用 authorization_code", req.State)
	}
	if req.ResponseType != "code" {
		return nil, nil, newOAuthErrorWithState(OAuthErrUnsupportedResponseType, "不支持的 response_type", req.State)
	}
	if !validClientRedirect(client, req.RedirectURI) {
		return nil, nil, newOAuthErrorWithState(OAuthErrInvalidRequest, "redirect_uri 无效", req.State)
	}
	// 通过 OpenFGA 校验用户对租户应用级的访问门禁；第一方平台应用或平台超管放行。
	if clientTID := clientTenantID(client); !isFirstPartyClient(client) && uc.authz != nil && clientTID > 0 && req.UserID > 0 {
		if claims, ok := authn.FromContext(ctx); !ok || !claims.IsSuper {
			allowed, accessErr := uc.authz.CheckAppAccess(ctx, clientTID, req.UserID, client.ID)
			if accessErr != nil {
				return nil, nil, accessErr
			}
			if !allowed {
				return nil, nil, newOAuthErrorWithState(OAuthErrAccessDenied, "您没有访问该应用的权限", req.State)
			}
		}
	}

	// 对要求强认证的应用强制校验会话是否已完成 MFA；第一方内置平台应用遵循租户全局 MFA 策略。
	if client.RequireMfa && !isFirstPartyClient(client) && uc.sessionRepo != nil {
		sessionID := req.SourceSessionID
		if sessionID <= 0 {
			sessionID = uc.resolveSessionIDFromContext(ctx)
		}
		var mfaOK bool
		if sessionID > 0 {
			if sess, sessErr := uc.sessionRepo.GetByID(middleware.SkipTenantScope(ctx), sessionID); sessErr == nil && IsSessionActive(sess) {
				mfaOK = SessionSatisfiesMFA(sess.AuthMethods)
			}
		}
		if !mfaOK {
			return nil, nil, newOAuthErrorWithState(OAuthErrAccessDenied, "该应用要求完成多因素认证 (MFA) 后才能访问", req.State)
		}
	}

	scopes := parseScopes(req.Scope)
	if len(scopes) == 0 {
		scopes = []string{"openid"}
	}
	allowedScopes := filterScopes(scopes, client.Scopes)
	if len(allowedScopes) == 0 {
		return nil, nil, newOAuthErrorWithState(OAuthErrInvalidScope, "没有有效的 scope", req.State)
	}

	requirePKCE := client.RequirePkce || !client.IsConfidential
	if requirePKCE {
		if !validPKCEValue(req.CodeChallenge) || req.CodeChallengeMethod != "S256" {
			return nil, nil, newOAuthErrorWithState(OAuthErrInvalidCodeChallenge, "该客户端必须提供 S256 code_challenge", req.State)
		}
	} else if req.CodeChallenge != "" {
		if !validPKCEValue(req.CodeChallenge) || (req.CodeChallengeMethod != "S256" && req.CodeChallengeMethod != "plain") {
			return nil, nil, newOAuthErrorWithState(OAuthErrInvalidCodeChallenge, "code_challenge_method 无效", req.State)
		}
	}

	return client, allowedScopes, nil
}

func validClientRedirect(client *ent.OAuthClient, uri string) bool {
	if isFirstPartyClient(client) {
		return containsString(client.RedirectUris, uri)
	}
	return utils.ValidateRedirectURI(uri, client.RedirectUris)
}

func allScopesCovered(requested, granted []string) bool {
	if len(granted) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(granted))
	for _, s := range granted {
		set[s] = struct{}{}
	}
	for _, s := range requested {
		if _, ok := set[s]; !ok {
			return false
		}
	}
	return true
}

// PreviewAuthorizationFromProto 预览 OAuth 授权请求，校验参数并返回一次性确认令牌。
func (uc *OAuthAuthUsecase) PreviewAuthorizationFromProto(ctx context.Context, req *v1.AuthorizeRequest) (*v1.OAuthConsentPreview, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, errors.Unauthorized("OAUTH_UNAUTHORIZED", "用户未登录")
	}

	sessionID := uc.resolveSessionIDFromContext(ctx)
	client, allowedScopes, err := uc.validateAuthorizeRequest(ctx, &AuthorizeRequest{
		ClientID:            req.ClientId,
		RedirectURI:         req.RedirectUri,
		ResponseType:        req.ResponseType,
		Scope:               req.Scope,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce:               req.Nonce,
		UserID:              claims.UserID,
		TenantID:            claims.TenantID,
		SourceSessionID:     sessionID,
	})
	if err != nil {
		return nil, err
	}

	// 第一方内置公共客户端无需弹用户授权确认页。
	consentRequired := !isFirstPartyClient(client)
	if consentRequired {
		if consent, err := uc.consentRepo.FindByUserAndClient(ctx, claims.UserID, client.ClientID); err == nil && consent != nil {
			if consent.Remember && allScopesCovered(allowedScopes, consent.Scopes) {
				consentRequired = false
			}
		}
	}

	requestToken, err := utils.GenerateRandomString(32)
	if err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "生成授权请求令牌失败")
	}
	if err := uc.codeRepo.SaveConsentRequest(ctx, requestToken, &ConsentRequestPayload{
		ClientID:            client.ClientID,
		UserID:              claims.UserID,
		TenantID:            claims.TenantID,
		RedirectURI:         req.RedirectUri,
		Scopes:              allowedScopes,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce:               req.Nonce,
		SourceSessionID:     sessionID,
	}, authorizationCodeLifetime); err != nil {
		return nil, NewOAuthError(OAuthErrServerError, "保存授权请求失败")
	}

	return &v1.OAuthConsentPreview{
		RequestToken:    requestToken,
		ClientName:      client.Name,
		HomepageUrl:     client.HomepageURL,
		Scopes:          allowedScopes,
		ConsentRequired: consentRequired,
		RedirectUri:     req.RedirectUri,
		LogoUrl:         client.LogoURL,
		Description:     client.Description,
	}, nil
}

// DecideAuthorizationFromProto 处理用户授权同意/拒绝决策，并签发回调地址。
func (uc *OAuthAuthUsecase) DecideAuthorizationFromProto(ctx context.Context, req *v1.OAuthConsentDecision) (*v1.AuthorizeResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, errors.Unauthorized("OAUTH_UNAUTHORIZED", "用户未登录")
	}
	token := strings.TrimSpace(req.GetRequestToken())
	if token == "" {
		return nil, NewOAuthError(OAuthErrInvalidRequest, "缺少授权请求令牌")
	}

	payload, err := uc.codeRepo.ConsumeConsentRequest(ctx, token)
	if err != nil {
		return nil, err
	}
	// 防止跨用户/跨租户重放他人的授权确认令牌。
	if payload.UserID != claims.UserID || payload.TenantID != claims.TenantID {
		return nil, NewOAuthError(OAuthErrAccessDenied, "授权请求与当前身份不匹配")
	}

	if !req.GetApprove() {
		return &v1.AuthorizeResponse{
			State:       payload.State,
			RedirectUrl: buildAuthorizeRedirectURL(payload.RedirectURI, "", payload.State, OAuthErrAccessDenied, "用户拒绝了授权请求"),
		}, nil
	}

	if req.GetRemember() {
		existing, err := uc.consentRepo.FindByUserAndClient(ctx, claims.UserID, payload.ClientID)
		if err != nil {
			return nil, NewOAuthError(OAuthErrServerError, "读取授权记录失败")
		}
		if existing != nil {
			merged := mergeScopes(existing.Scopes, payload.Scopes)
			if _, err := uc.consentRepo.Update(ctx, &ent.OAuthConsent{
				ID:       existing.ID,
				Scopes:   merged,
				Remember: true,
			}); err != nil {
				return nil, NewOAuthError(OAuthErrServerError, "更新授权记录失败")
			}
		} else {
			if _, err := uc.consentRepo.Create(ctx, &ent.OAuthConsent{
				UserID:   claims.UserID,
				ClientID: payload.ClientID,
				Scopes:   payload.Scopes,
				Remember: true,
			}); err != nil {
				return nil, NewOAuthError(OAuthErrServerError, "保存授权记录失败")
			}
		}
	}

	client, err := uc.clientRepo.FindByClientID(ctx, payload.ClientID)
	if err != nil {
		return nil, err
	}
	if client.Status != 1 || !clientAcceptsTenant(client, payload.TenantID) || !validClientRedirect(client, payload.RedirectURI) {
		return nil, NewOAuthError(OAuthErrUnauthorizedClient, "客户端或 redirect_uri 无效")
	}
	code, err := uc.generateAuthorizationCode(ctx, payload, client)
	if err != nil {
		return nil, err
	}

	return &v1.AuthorizeResponse{
		Code:        code,
		State:       payload.State,
		RedirectUrl: buildAuthorizeRedirectURL(payload.RedirectURI, code, payload.State, "", ""),
	}, nil
}

// ListOwnAuthorizationsFromProto 列出当前用户已授权的应用。
func (uc *OAuthAuthUsecase) ListOwnAuthorizationsFromProto(ctx context.Context, _ *emptypb.Empty) (*v1.OAuthAuthorizationsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	consents, err := uc.consentRepo.ListByUserID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "查询已授权应用失败")
	}

	items := make([]*v1.OAuthAuthorization, 0, len(consents))
	for _, c := range consents {
		clientName := c.ClientID
		if client, err := uc.clientRepo.FindByClientID(ctx, c.ClientID); err == nil && client != nil {
			if !isFirstPartyClient(client) && clientTenantID(client) != claims.TenantID {
				continue
			}
			clientName = client.Name
		}
		item := &v1.OAuthAuthorization{
			UserId:     c.UserID,
			ClientId:   c.ClientID,
			ClientName: clientName,
			Scopes:     c.Scopes,
		}
		if !c.CreatedAt.IsZero() {
			item.CreatedAt = timestamppb.New(c.CreatedAt)
		}
		items = append(items, item)
	}

	return &v1.OAuthAuthorizationsResponse{Items: items}, nil
}

func (uc *OAuthAuthUsecase) revokeUserClientAuthorization(ctx context.Context, userID int64, clientID, reason string) error {
	if err := uc.consentRepo.DeleteByUserAndClient(ctx, userID, clientID); err != nil {
		return errors.InternalServer("OAUTH_SERVER_ERROR", "撤销应用授权记录失败")
	}
	// 按活跃令牌对应的独立 family 逐族吊销 Redis 状态，再标记数据库记录失效。
	if activeTokens, err := uc.tokenRepo.ListActiveByUserAndClient(ctx, userID, clientID); err != nil {
		uc.log.Warn("list_oauth_tokens_on_consent_revoke_failed",
			slog.Int64("user_id", userID),
			slog.String("client_id", clientID),
			slog.Any("error", err),
		)
	} else {
		for _, tok := range activeTokens {
			jtis := make(map[string]time.Time, 2)
			if tok.AccessTokenJTI != "" {
				jtis[tok.AccessTokenJTI] = tok.AccessExpiresAt
			}
			if tok.RefreshTokenJTI != nil && *tok.RefreshTokenJTI != "" {
				exp := tok.AccessExpiresAt
				if tok.RefreshExpiresAt != nil && tok.RefreshExpiresAt.After(exp) {
					exp = *tok.RefreshExpiresAt
				}
				jtis[*tok.RefreshTokenJTI] = exp
				familyID, _, ferr := uc.revocations.FamilyForRefresh(ctx, *tok.RefreshTokenJTI)
				if ferr == nil && familyID != "" {
					_ = uc.revocations.RevokeFamilyAndTokens(ctx, familyID, exp, jtis)
					continue
				}
			}
			for jti, exp := range jtis {
				_ = uc.revocations.Revoke(ctx, jti, exp)
			}
		}
	}
	if err := uc.tokenRepo.RevokeByUserAndClient(ctx, userID, clientID, reason); err != nil {
		uc.log.Warn("revoke_oauth_tokens_on_consent_revoke_failed",
			slog.Int64("user_id", userID),
			slog.String("client_id", clientID),
			slog.Any("error", err),
		)
	}
	return nil
}

// RevokeOwnAuthorizationFromProto 撤销当前用户对指定应用的授权。
func (uc *OAuthAuthUsecase) RevokeOwnAuthorizationFromProto(ctx context.Context, req *v1.RevokeOAuthAuthorizationRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	clientID := strings.TrimSpace(req.GetClientId())
	if clientID == "" {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "client_id 不能为空")
	}
	if err := uc.revokeUserClientAuthorization(ctx, claims.UserID, clientID, "user_revoke_consent"); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ListClientAuthorizationsFromProto 管理端列出指定 OAuth 客户端下的所有授权用户。
func (uc *OAuthAuthUsecase) ListClientAuthorizationsFromProto(ctx context.Context, req *v1.OAuthAuthorizationsRequest) (*v1.OAuthAuthorizationsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	clientID := strings.TrimSpace(req.GetClientId())
	if clientID == "" {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "client_id 不能为空")
	}
	client, err := uc.clientRepo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, ErrClientNotFound
	}
	if !claims.IsSuper && clientTenantID(client) != claims.TenantID {
		return nil, pkgAuthz.ErrForbidden
	}

	consents, err := uc.consentRepo.ListByClientID(ctx, clientID)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "查询客户端授权用户失败")
	}

	items := make([]*v1.OAuthAuthorization, 0, len(consents))
	for _, c := range consents {
		username := fmt.Sprintf("用户 #%d", c.UserID)
		if acc, err := uc.accountRepo.FindByID(ctx, c.UserID); err == nil && acc != nil {
			if acc.RealName != "" {
				username = fmt.Sprintf("%s (%s)", acc.RealName, acc.Username)
			} else if acc.Username != "" {
				username = acc.Username
			}
		}
		item := &v1.OAuthAuthorization{
			UserId:     c.UserID,
			ClientId:   c.ClientID,
			ClientName: client.Name,
			Scopes:     c.Scopes,
			Username:   username,
		}
		if !c.CreatedAt.IsZero() {
			item.CreatedAt = timestamppb.New(c.CreatedAt)
		}
		items = append(items, item)
	}

	return &v1.OAuthAuthorizationsResponse{Items: items}, nil
}

// RevokeClientAuthorizationFromProto 管理端撤销指定用户对指定客户端的授权。
func (uc *OAuthAuthUsecase) RevokeClientAuthorizationFromProto(ctx context.Context, req *v1.RevokeOAuthAuthorizationRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	clientID := strings.TrimSpace(req.GetClientId())
	if clientID == "" || req.GetUserId() <= 0 {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "client_id 和 user_id 不能为空")
	}
	client, err := uc.clientRepo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, ErrClientNotFound
	}
	if !claims.IsSuper && clientTenantID(client) != claims.TenantID {
		return nil, pkgAuthz.ErrForbidden
	}

	if err := uc.revokeUserClientAuthorization(ctx, req.GetUserId(), clientID, "admin_revoke_consent"); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// TokenFromProto Token 端点（Proto 入口）
func (uc *OAuthAuthUsecase) TokenFromProto(ctx context.Context, req *v1.TokenRequest) (*v1.TokenResponse, error) {
	clientID, clientSecret, err := resolveOAuthTokenCredentials(ctx, req.ClientId, req.ClientSecret)
	if err != nil {
		return nil, err
	}
	tokenReq := &TokenRequest{
		GrantType:    req.GrantType,
		Code:         req.Code,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  req.RedirectUri,
		CodeVerifier: req.CodeVerifier,
		RefreshToken: req.RefreshToken,
		Scope:        req.Scope,
	}

	response, err := uc.Token(ctx, tokenReq)
	if err != nil {
		return nil, err
	}

	return &v1.TokenResponse{
		AccessToken:  response.AccessToken,
		TokenType:    response.TokenType,
		ExpiresIn:    response.ExpiresIn,
		RefreshToken: response.RefreshToken,
		Scope:        response.Scope,
		IdToken:      response.IDToken,
	}, nil
}

// IntrospectFromProto Token 内省端点（Proto 入口）
func (uc *OAuthAuthUsecase) IntrospectFromProto(ctx context.Context, req *v1.IntrospectRequest) (*v1.IntrospectResponse, error) {
	clientID, clientSecret, err := requireOAuthBasicCredentials(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uc.validateConfidentialOAuthClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	introspectReq := &IntrospectRequest{
		Token:         req.Token,
		TokenTypeHint: req.TokenTypeHint,
		ClientID:      client.ClientID,
	}

	response, err := uc.Introspect(ctx, introspectReq)
	if err != nil {
		return nil, err
	}

	return &v1.IntrospectResponse{
		Active:    response.Active,
		ClientId:  response.ClientID,
		Username:  response.Username,
		Scope:     response.Scope,
		TokenType: response.TokenType,
		Exp:       response.ExpiresAt,
		Iat:       response.IssuedAt,
		Nbf:       response.NotBefore,
		Sub:       response.Subject,
		Aud:       response.Audience,
		Iss:       response.Issuer,
		Jti:       response.JTI,
		UserId:    response.UserID,
		TenantId:  response.TenantID,
		IsSuper:   response.IsSuper,
		Acr:       response.ACR,
		AuthTime:  response.AuthTime,
	}, nil
}

// RevokeFromProto Token 吊销端点（Proto 入口）
func (uc *OAuthAuthUsecase) RevokeFromProto(ctx context.Context, req *v1.RevokeRequest) (*emptypb.Empty, error) {
	clientID, clientSecret, err := requireOAuthBasicCredentials(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uc.validateConfidentialOAuthClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	revokeReq := &RevokeRequest{
		Token:         req.Token,
		TokenTypeHint: req.TokenTypeHint,
		ClientID:      client.ClientID,
	}

	if err := uc.Revoke(ctx, revokeReq); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// ==================== 第三方账号绑定 ====================

// OAuthBindingUsecase OAuth账号绑定业务逻辑
type OAuthBindingUsecase struct {
	accountRepo     AccountRepo
	oauthRepo       OAuthRepo
	sessionRepo     LoginSessionRepo
	tokens          *Tokens
	revocations     TokenRevocationRepo
	providerFactory ExternalOAuthClientFactory
	accountUc       *AccountUsecase
	eventPublisher  event.Publisher
	log             *slog.Logger
}

type ExternalOAuthToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	OpenID       string `json:"open_id"`
	UnionID      string `json:"union_id"`
	Scope        string `json:"scope"`
}

type ExternalOAuthUser struct {
	OpenID   string
	UnionID  string
	Nickname string
	Avatar   string
	Email    string
	Mobile   string
}

type ExternalOAuthClient interface {
	GetAuthURL(string) string
	ExchangeToken(context.Context, string) (*ExternalOAuthToken, error)
	GetUserInfo(context.Context, string) (*ExternalOAuthUser, error)
}

type ExternalOAuthClientFactory interface {
	New(providerType, clientID, clientSecret, redirectURI string, extra map[string]string) (ExternalOAuthClient, error)
}

// NewOAuthBindingUsecase 创建OAuth账号绑定业务逻辑
func NewOAuthBindingUsecase(
	accountRepo AccountRepo,
	oauthRepo OAuthRepo,
	sessionRepo LoginSessionRepo,
	tokens *Tokens,
	revocations TokenRevocationRepo,
	providerFactory ExternalOAuthClientFactory,
	accountUc *AccountUsecase,
	eventPublisher event.Publisher,
	logger *slog.Logger,
) *OAuthBindingUsecase {
	return &OAuthBindingUsecase{
		accountRepo:     accountRepo,
		oauthRepo:       oauthRepo,
		sessionRepo:     sessionRepo,
		tokens:          tokens,
		revocations:     revocations,
		providerFactory: providerFactory,
		accountUc:       accountUc,
		eventPublisher:  eventPublisher,
		log:             logger,
	}
}

// OAuthCallback OAuth回调信息
type OAuthCallback struct {
	Provider string                 // 提供商：dingtalk/wecom/feishu/wechat/qq
	OpenID   string                 // 开放ID
	UnionID  string                 // 统一ID（跨应用）
	Nickname string                 // 昵称
	Avatar   string                 // 头像
	Email    string                 // 邮箱（如果有）
	Mobile   string                 // 手机号（如果有）
	RawData  map[string]interface{} // 原始数据
}

// OAuthBindingResult OAuth绑定结果
type OAuthBindingResult struct {
	Action       string // bind/create/need_bind
	Account      *ent.Account
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	SessionID    int64
	Message      string
}

// HandleOAuthCallback 处理OAuth回调
func (uc *OAuthBindingUsecase) HandleOAuthCallback(ctx context.Context, callback *OAuthCallback) (*OAuthBindingResult, error) {
	// 1. 检查是否已绑定
	existing, err := uc.oauthRepo.FindByOAuth(ctx, callback.Provider, callback.OpenID)
	if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
		return nil, err
	}

	// 已绑定，直接登录
	if existing != nil {
		account, err := uc.accountRepo.FindByID(ctx, existing.AccountID)
		if err != nil {
			return nil, err
		}

		return &OAuthBindingResult{
			Action:  "bind",
			Account: account,
			Message: "登录成功",
		}, nil
	}

	// 2. 未绑定，检查是否有相同邮箱的账号
	if callback.Email != "" {
		accountByEmail, err := uc.accountRepo.FindByEmail(ctx, callback.Email)
		if err == nil && accountByEmail != nil {
			// 找到相同邮箱的账号，提示绑定
			return &OAuthBindingResult{
				Action:  "need_bind",
				Account: accountByEmail,
				Message: fmt.Sprintf("发现账号 %s，是否绑定到%s？", accountByEmail.Username, callback.Provider),
			}, nil
		}
	}

	// 3. 没有相同邮箱，创建新账号
	newAccount := &ent.Account{
		Username: callback.Nickname,
		Email:    callback.Email,
		Mobile:   callback.Mobile,
		Status:   1,
	}

	created, err := uc.accountRepo.CreateAccount(ctx, newAccount)
	if err != nil {
		return nil, err
	}

	// 4. 创建OAuth绑定
	err = uc.oauthRepo.Create(ctx, &ent.Oauth{
		AccountID:   created.ID,
		Unionid:     callback.UnionID,
		OauthClient: callback.Provider,
		OauthOpenid: callback.OpenID,
		Nickname:    callback.Nickname,
		Status:      1,
	})
	if err != nil {
		return nil, err
	}

	return &OAuthBindingResult{
		Action:  "create",
		Account: created,
		Message: "账号创建成功并已绑定",
	}, nil
}

// BindOAuthToAccount 绑定OAuth到已有账号
func (uc *OAuthBindingUsecase) BindOAuthToAccount(
	ctx context.Context,
	accountID int64,
	provider string,
	openID string,
	unionID string,
	nickname string,
) error {
	// 检查是否已被其他账号绑定
	existing, err := uc.oauthRepo.FindByOAuth(ctx, provider, openID)
	if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
		return err
	}
	if existing != nil {
		return errors.BadRequest("OAUTH_ALREADY_BOUND", "该第三方账号已被绑定")
	}

	// 创建绑定
	return uc.oauthRepo.Create(ctx, &ent.Oauth{
		AccountID:   accountID,
		Unionid:     unionID,
		OauthClient: provider,
		OauthOpenid: openID,
		Nickname:    nickname,
		Status:      1,
	})
}

// UnbindOAuth 解绑OAuth
func (uc *OAuthBindingUsecase) UnbindOAuth(ctx context.Context, accountID int64, provider string) error {
	return uc.oauthRepo.DeleteByAccountAndProvider(ctx, accountID, provider)
}

// ListOAuthBindings 获取账号的OAuth绑定列表
func (uc *OAuthBindingUsecase) ListOAuthBindings(ctx context.Context, accountID int64) ([]*ent.Oauth, error) {
	return uc.oauthRepo.ListByAccountID(ctx, accountID)
}

// ResolveOrCreateAccount 解析或创建 OAuth 账号
// 返回：账号对象、是否新创建、错误
func (uc *OAuthBindingUsecase) ResolveOrCreateAccount(ctx context.Context, tenantID int64, providerName string, openID, unionID, nickname, email, mobile, avatar string) (*ent.Account, bool, error) {
	if openID == "" {
		return nil, false, fmt.Errorf("缺少 openid")
	}
	if tenantID <= 0 {
		tenantID = middleware.GetTenantIDFromContext(ctx)
	}
	if tenantID <= 0 {
		tenantID = 1
	}

	// 1. 检查是否已绑定
	existingBinding, err := uc.oauthRepo.FindByOAuth(ctx, providerName, openID)
	if err != nil {
		return nil, false, err
	}
	if existingBinding != nil {
		account, err := uc.accountRepo.FindByID(ctx, existingBinding.AccountID)
		return account, false, err
	}

	// 2. 尝试通过邮箱或手机号查找已有账号
	var account *ent.Account
	if email != "" {
		account, err = uc.accountRepo.FindByEmail(ctx, email)
		if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
			return nil, false, err
		}
	}
	if account == nil && mobile != "" {
		account, err = uc.accountRepo.FindByMobile(ctx, mobile)
		if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
			return nil, false, err
		}
	}

	// 3. 邮箱或手机号已属于本地账号时不自动绑定（外部提供方返回的邮箱/手机未必经过验证，自动绑定会导致账号接管），
	// 也不创建重复联系方式的新账号；用户需先用原方式登录，再在账号设置中绑定。
	if account != nil {
		return nil, false, ErrOAuthAccountExists
	}

	// 4. 没有找到已有账号，在事务中创建新账号和绑定
	newAccount := uc.prepareOAuthAccount(tenantID, providerName, openID, nickname, email, mobile, avatar)
	newBinding := &ent.Oauth{
		Unionid:     unionID,
		OauthClient: providerName,
		OauthOpenid: openID,
		Nickname:    nickname,
		Status:      1,
	}

	account, _, err = uc.oauthRepo.CreateAccountWithBinding(ctx, newAccount, newBinding)
	if err != nil {
		return nil, false, err
	}

	return account, true, nil
}

// prepareOAuthAccount 准备 OAuth 账号数据（不执行创建）
func (uc *OAuthBindingUsecase) prepareOAuthAccount(tenantID int64, providerName, openID, nickname, email, mobile, avatar string) *ent.Account {
	// 生成随机密码
	passwordSeed, err := utils.GenerateRandomString(24)
	if err != nil {
		passwordSeed = "random_password"
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(passwordSeed), bcrypt.DefaultCost)
	if err != nil {
		passwordHash = []byte(passwordSeed)
	}

	// 使用 openID 作为用户名，保证唯一性
	username := sanitizeUsername(providerName + "_" + openID)

	return &ent.Account{
		TenantID:     tenantID,
		Username:     username,
		Name:         nickname,
		RealName:     nickname,
		Email:        email,
		Mobile:       mobile,
		Avatar:       avatar,
		Status:       1,
		PasswordHash: string(passwordHash),
	}
}

// IssueLocalLogin 发放本地登录凭证
func (uc *OAuthBindingUsecase) IssueLocalLogin(ctx context.Context, account *ent.Account) (*TokenPair, int64, error) {
	// 生成 JWT token
	tokenPair, err := uc.tokens.IssueUser(account.ID, account.TenantID, account.IsSuper)
	if err != nil {
		return nil, 0, err
	}

	// 生成会话 token
	sessionToken, err := utils.GenerateRandomString(32)
	if err != nil {
		return nil, 0, err
	}

	ipAddress, userAgent := extractTransportInfo(ctx)
	now := time.Now()
	sessionTTL := uc.tokens.RefreshTTL()
	session, err := uc.sessionRepo.Create(ctx, &ent.LoginSession{
		UserID:       account.ID,
		TenantID:     account.TenantID,
		SessionToken: sessionToken,
		DeviceInfo:   FormatDeviceFromUserAgent(userAgent),
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		AuthMethods:  []string{"oauth"},
		AuthTime:     &now,
		LastActiveAt: now,
		ExpiresAt:    now.Add(sessionTTL),
		Status:       SessionStatusActive,
	})
	if err != nil {
		return nil, 0, err
	}
	registered, registerErr := uc.revocations.RegisterTokenPair(ctx, TokenPairRegistration{
		UserID:           account.ID,
		SessionID:        session.ID,
		AccessJTI:        tokenPair.AccessJTI,
		RefreshJTI:       tokenPair.RefreshJTI,
		AccessExpiresAt:  tokenPair.ExpiresAt,
		RefreshExpiresAt: tokenPair.RefreshExpiresAt,
		GrantIssuedAt:    tokenPair.IssuedAt,
		TokenIssuedAt:    tokenPair.IssuedAt,
	})
	if registerErr != nil || !registered {
		if revokeErr := uc.sessionRepo.RevokeByID(ctx, session.ID); revokeErr != nil {
			if uc.log != nil {
				uc.log.Warn("revoke_oauth_session_rollback_failed",
					slog.Int64("session_id", session.ID),
					slog.Int64("user_id", account.ID),
					slog.Any("error", revokeErr),
				)
			} else {
				slog.Warn("revoke_oauth_session_rollback_failed",
					slog.Int64("session_id", session.ID),
					slog.Int64("user_id", account.ID),
					slog.Any("error", revokeErr),
				)
			}
		}
		if registerErr != nil {
			return nil, 0, registerErr
		}
		return nil, 0, ErrTokenRevoked
	}

	// 发布 OAuth 认证成功事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventOAuthAuthenticated, session.ID, account.ID, account.TenantID).
			WithAuthMethod(event.AuthMethodOAuth)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)

		// 发布 Token 签发事件
		tokenEvt := event.NewSessionEvent(event.EventTokenIssued, session.ID, account.ID, account.TenantID).
			WithMetadata("access_jti", tokenPair.AccessJTI).
			WithMetadata("refresh_jti", tokenPair.RefreshJTI)
		_ = uc.eventPublisher.PublishAsync(ctx, tokenEvt)

		// 发布登录成功事件
		loginEvt := event.NewSessionEvent(event.EventLoginSuccess, session.ID, account.ID, account.TenantID).
			WithIdentity(account.Username).
			WithAuthMethod(event.AuthMethodOAuth).
			WithTraceID(traceIDFromContext(ctx))
		_ = uc.eventPublisher.Publish(ctx, loginEvt)
	}

	SetIdPSessionCookie(ctx, sessionToken, sessionTTL)
	return tokenPair, session.ID, nil
}

// GetAccessExpireDuration 获取 access token 过期时间
func (uc *OAuthBindingUsecase) GetAccessExpireDuration() time.Duration {
	return uc.tokens.AccessTTL()
}

// StoreOAuthState 存储 OAuth state（防 CSRF）
// userID=0 表示登录场景，否则表示绑定场景
func (uc *OAuthBindingUsecase) StoreOAuthState(ctx context.Context, state string, userID int64, provider string) error {
	return uc.oauthRepo.StoreOAuthState(ctx, state, userID, provider)
}

// VerifyOAuthState 验证 OAuth state（防 CSRF）
// 登录场景传 userID=0，绑定场景传当前用户 ID
func (uc *OAuthBindingUsecase) VerifyOAuthState(ctx context.Context, state string, userID int64, provider string) (bool, error) {
	return uc.oauthRepo.VerifyOAuthState(ctx, state, userID, provider)
}

// sanitizeUsername 清理用户名
func sanitizeUsername(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	input = strings.ReplaceAll(input, " ", "_")
	if input == "" {
		return "oauth_user"
	}

	var builder strings.Builder
	for _, r := range input {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			builder.WriteRune(r)
		}
	}

	result := builder.String()
	if result == "" {
		return "oauth_user"
	}
	return result
}

// OAuthRepo OAuth仓库接口
type OAuthRepo interface {
	FindByOAuth(ctx context.Context, provider string, openID string) (*ent.Oauth, error)
	FindByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error)
	Create(ctx context.Context, oauth *ent.Oauth) error
	DeleteByAccountAndProvider(ctx context.Context, accountID int64, provider string) error
	ListByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error)
	// CreateAccountWithBinding 在事务中创建账户和OAuth绑定
	CreateAccountWithBinding(ctx context.Context, account *ent.Account, oauthBinding *ent.Oauth) (*ent.Account, *ent.Oauth, error)
	// StoreOAuthState 存储 OAuth state 到 Redis（10分钟过期）
	// userID=0 表示登录场景，否则表示绑定场景
	StoreOAuthState(ctx context.Context, state string, userID int64, provider string) error
	// VerifyOAuthState 验证并删除 state，返回是否有效
	VerifyOAuthState(ctx context.Context, state string, userID int64, provider string) (bool, error)
}

// GetAuthURLFromProto 获取第三方授权地址（Proto 入口）
func (uc *OAuthBindingUsecase) GetAuthURLFromProto(ctx context.Context, req *v1.GetAuthURLRequest, providerUsecase *OAuthProviderUsecase) (*v1.GetAuthURLResponse, error) {
	if req.Provider == "" || req.RedirectUri == "" {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "OAuth 提供方和 redirect_uri 不能为空")
	}

	provider, err := buildProvider(ctx, uc.providerFactory, providerUsecase, req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", err.Error())
	}

	state, err := generateOAuthState()
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "生成 state 参数失败")
	}

	claims, authenticated := authn.FromContext(ctx)
	var userID int64
	if authenticated {
		userID = claims.UserID
	}
	if err := uc.StoreOAuthState(ctx, state, userID, req.Provider); err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "保存 state 参数失败")
	}

	return &v1.GetAuthURLResponse{
		AuthUrl: provider.GetAuthURL(state),
		State:   state,
	}, nil
}

// OAuthLoginFromProto 第三方登录（Proto 入口）
func (uc *OAuthBindingUsecase) OAuthLoginFromProto(ctx context.Context, req *v1.OAuthLoginRequest, providerUsecase *OAuthProviderUsecase) (*v1.OAuthLoginResponse, error) {
	valid, err := uc.VerifyOAuthState(ctx, req.State, 0, req.Provider)
	if err != nil || !valid {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "state 参数无效或已过期")
	}

	provider, err := buildProvider(ctx, uc.providerFactory, providerUsecase, req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", err.Error())
	}

	tokenResp, err := provider.ExchangeToken(ctx, req.Code)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_GRANT", "第三方授权码交换失败")
	}

	var userInfo *ExternalOAuthUser
	if tokenResp.OpenID != "" {
		userInfo = &ExternalOAuthUser{
			OpenID:  tokenResp.OpenID,
			UnionID: tokenResp.UnionID,
		}
		if extra, err := provider.GetUserInfo(ctx, tokenResp.AccessToken); err == nil && extra != nil {
			userInfo.Nickname = extra.Nickname
			userInfo.Email = extra.Email
			userInfo.Mobile = extra.Mobile
			userInfo.Avatar = extra.Avatar
		}
	} else {
		userInfo, err = provider.GetUserInfo(ctx, tokenResp.AccessToken)
		if err != nil {
			return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "获取第三方用户信息失败")
		}
	}
	if userInfo.OpenID == "" {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "OAuth 提供方未返回 openid")
	}

	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		if providerCfg, pErr := providerUsecase.GetByName(ctx, req.Provider); pErr == nil && providerCfg != nil {
			tenantID = providerCfg.TenantID
		}
	}

	account, created, err := uc.ResolveOrCreateAccount(
		ctx,
		tenantID,
		req.Provider,
		userInfo.OpenID,
		userInfo.UnionID,
		userInfo.Nickname,
		userInfo.Email,
		userInfo.Mobile,
		userInfo.Avatar,
	)
	if err != nil {
		if stderrors.Is(err, ErrOAuthAccountExists) {
			return nil, err
		}
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "处理第三方登录账号失败")
	}
	if account.Status != 1 {
		return nil, errors.Forbidden("ACCOUNT_DISABLED", "账号已被禁用")
	}

	localToken, sessionID, err := uc.IssueLocalLogin(ctx, account)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "签发登录凭证失败")
	}

	return &v1.OAuthLoginResponse{
		Bound:        true,
		Created:      created,
		AccessToken:  localToken.AccessToken,
		RefreshToken: localToken.RefreshToken,
		ExpiresIn:    int64(uc.GetAccessExpireDuration().Seconds()),
		SessionId:    fmt.Sprintf("%d", sessionID),
	}, nil
}

// ListBindingsFromProto 获取当前用户已绑定的第三方账号（Proto 入口）
func (uc *OAuthBindingUsecase) ListBindingsFromProto(ctx context.Context, req *emptypb.Empty, providerUsecase *OAuthProviderUsecase) (*v1.ListBindingsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	bindings, err := uc.ListOAuthBindings(ctx, claims.UserID)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "查询第三方账号绑定失败")
	}

	bindingMap := make(map[string]*v1.OAuthBinding, len(bindings))
	for _, binding := range bindings {
		bindingMap[binding.OauthClient] = &v1.OAuthBinding{
			Provider:    binding.OauthClient,
			Nickname:    binding.Nickname,
			OauthOpenid: binding.OauthOpenid,
			CreatedAt:   timestamppb.New(binding.CreatedAt),
			UpdatedAt:   timestamppb.New(binding.UpdatedAt),
		}
	}

	providers, err := providerUsecase.ListAll(ctx, claims.TenantID)
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "查询 OAuth 提供方失败")
	}

	providerList := make([]*v1.OAuthProvider, 0, len(providers))
	for _, p := range providers {
		providerList = append(providerList, &v1.OAuthProvider{
			Id:           p.ID,
			Name:         p.Name,
			DisplayName:  p.DisplayName,
			Enabled:      p.Status == 1,
			ProviderType: p.ProviderType,
		})
	}

	return &v1.ListBindingsResponse{
		Providers: providerList,
		Bindings:  bindingMap,
	}, nil
}

// ListProvidersFromProto 获取所有 OAuth 提供商列表（Proto 入口）
func (uc *OAuthBindingUsecase) ListProvidersFromProto(ctx context.Context, req *emptypb.Empty, providerUsecase *OAuthProviderUsecase) (*v1.ListProvidersResponse, error) {
	providers, err := providerUsecase.ListAll(ctx, middleware.GetTenantIDFromContext(ctx))
	if err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "查询 OAuth 提供方失败")
	}

	providerList := make([]*v1.OAuthProvider, 0, len(providers))
	for _, p := range providers {
		providerList = append(providerList, &v1.OAuthProvider{
			Id:           p.ID,
			Name:         p.Name,
			DisplayName:  p.DisplayName,
			Enabled:      p.Status == 1,
			ProviderType: p.ProviderType,
		})
	}

	return &v1.ListProvidersResponse{
		Providers: providerList,
	}, nil
}

// BindOAuthFromProto 绑定当前登录账号到第三方账号（Proto 入口）
func (uc *OAuthBindingUsecase) BindOAuthFromProto(ctx context.Context, req *v1.BindOAuthRequest, providerUsecase *OAuthProviderUsecase) (*v1.BindOAuthResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	valid, err := uc.VerifyOAuthState(ctx, req.State, claims.UserID, req.Provider)
	if err != nil || !valid {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "state 参数无效或已过期")
	}

	provider, err := buildProvider(ctx, uc.providerFactory, providerUsecase, req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", err.Error())
	}

	tokenResp, err := provider.ExchangeToken(ctx, req.Code)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_GRANT", "第三方授权码交换失败")
	}

	var userInfo *ExternalOAuthUser
	if tokenResp.OpenID != "" {
		userInfo = &ExternalOAuthUser{
			OpenID:  tokenResp.OpenID,
			UnionID: tokenResp.UnionID,
		}
		if extra, err := provider.GetUserInfo(ctx, tokenResp.AccessToken); err == nil && extra != nil {
			userInfo.Nickname = extra.Nickname
			userInfo.Email = extra.Email
			userInfo.Mobile = extra.Mobile
			userInfo.Avatar = extra.Avatar
		}
	} else {
		userInfo, err = provider.GetUserInfo(ctx, tokenResp.AccessToken)
		if err != nil {
			return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "获取第三方用户信息失败")
		}
	}
	if userInfo.OpenID == "" {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "OAuth 提供方未返回 openid")
	}

	if err := uc.BindOAuthToAccount(
		ctx,
		claims.UserID,
		req.Provider,
		userInfo.OpenID,
		userInfo.UnionID,
		userInfo.Nickname,
	); err != nil {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "绑定第三方账号失败")
	}

	RecordUserSecurityEvent(ctx, event.EventOAuthBound, claims.UserID, claims.TenantID, req.Provider, map[string]any{
		"provider": req.Provider,
	})

	return &v1.BindOAuthResponse{
		Bound:   true,
		Message: "绑定成功",
	}, nil
}

// UnbindOAuthFromProto 解绑当前账号的第三方绑定（Proto 入口）
func (uc *OAuthBindingUsecase) UnbindOAuthFromProto(ctx context.Context, req *v1.UnbindOAuthRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	if req.Provider == "" {
		return nil, errors.BadRequest("OAUTH_INVALID_REQUEST", "OAuth 提供方不能为空")
	}

	if err := uc.UnbindOAuth(ctx, claims.UserID, req.Provider); err != nil {
		return nil, errors.InternalServer("OAUTH_SERVER_ERROR", "解绑第三方账号失败")
	}

	RecordUserSecurityEvent(ctx, event.EventOAuthUnbound, claims.UserID, claims.TenantID, req.Provider, map[string]any{
		"provider": req.Provider,
	})

	return &emptypb.Empty{}, nil
}

// buildProvider 构建 OAuth Provider 实例
func buildProvider(ctx context.Context, factory ExternalOAuthClientFactory, providerUsecase *OAuthProviderUsecase, providerName, redirectURI string) (ExternalOAuthClient, error) {
	redirectWithProvider, err := appendProviderToRedirectURI(redirectURI, providerName)
	if err != nil {
		return nil, err
	}

	provider, err := providerUsecase.GetByName(ctx, providerName)
	if err != nil {
		return nil, fmt.Errorf("OAuth 提供方 %s 未配置", providerName)
	}

	if provider.Status != 1 {
		return nil, fmt.Errorf("OAuth 提供方 %s 已禁用", providerName)
	}

	extra, err := ParseExtraConfig(provider.ExtraConfig)
	if err != nil {
		return nil, fmt.Errorf("OAuth 提供方扩展配置无效")
	}

	return factory.New(provider.ProviderType, provider.ClientID, provider.ClientSecret, redirectWithProvider, extra)
}

// appendProviderToRedirectURI 追加 provider 到 redirect_uri
func appendProviderToRedirectURI(redirectURI, provider string) (string, error) {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return "", fmt.Errorf("redirect_uri 无效")
	}
	query := parsed.Query()
	query.Set("provider", provider)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// generateOAuthState 生成 OAuth state
func generateOAuthState() (string, error) {
	return utils.GenerateRandomString(16)
}

// ==================== OIDC 协议 ====================

// OIDCUsecase OIDC 协议与 Discovery 业务逻辑
type OIDCUsecase struct {
	certRepo    CertificateRepo
	accountRepo AccountRepo
	clientRepo  OAuthClientRepo
	groupRepo   GroupRepo
	sessionRepo LoginSessionRepo
	revocations TokenRevocationRepo
	tokenRepo   OAuthTokenRepo
	issuer      string
}

func NewOIDCUsecase(
	certRepo CertificateRepo,
	accountRepo AccountRepo,
	clientRepo OAuthClientRepo,
	groupRepo GroupRepo,
	sessionRepo LoginSessionRepo,
	revocations TokenRevocationRepo,
	tokenRepo OAuthTokenRepo,
	issuer string,
) *OIDCUsecase {
	return &OIDCUsecase{
		certRepo:    certRepo,
		accountRepo: accountRepo,
		clientRepo:  clientRepo,
		groupRepo:   groupRepo,
		sessionRepo: sessionRepo,
		revocations: revocations,
		tokenRepo:   tokenRepo,
		issuer:      issuer,
	}
}

type UserInfo struct {
	UserID              string
	Name                string
	PreferredUsername   string
	Email               string
	EmailVerified       bool
	PhoneNumber         string
	PhoneNumberVerified bool
	Picture             string
	Groups              []string
}

func (uc *OIDCUsecase) GetUserInfo(ctx context.Context, claims authn.Claims) (*UserInfo, error) {
	if claims.SubjectType != authn.SubjectUser || claims.UserID <= 0 {
		return nil, ErrOIDCUnauthorized
	}

	account, err := uc.accountRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败")
	}

	userInfo := &UserInfo{
		UserID:            strconv.FormatInt(account.ID, 10),
		Name:              account.RealName,
		PreferredUsername: account.Username,
	}

	if account.Email != "" {
		userInfo.Email = account.Email
		userInfo.EmailVerified = account.EmailVerified
	}

	if account.Mobile != "" {
		userInfo.PhoneNumber = account.Mobile
		userInfo.PhoneNumberVerified = account.PhoneVerified
	}

	if account.Avatar != "" {
		userInfo.Picture = account.Avatar
	}

	if uc.groupRepo != nil {
		if groups, gErr := uc.groupRepo.GetAccountGroupCodes(ctx, account.ID); gErr == nil {
			userInfo.Groups = groups
		}
	}

	return userInfo, nil
}

func (uc *OIDCUsecase) GenerateIDToken(
	ctx context.Context,
	tenantID int64,
	client *ent.OAuthClient,
	userID int64,
	scopes []string,
	nonce string,
) (string, string, error) {
	key, err := uc.certRepo.GetOrCreateActiveKey(middleware.SkipTenantScope(ctx), 0, KeyTypeOIDC)
	if err != nil {
		return "", "", fmt.Errorf("获取签名密钥失败：%w", err)
	}

	rsaKey, ok := key.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return "", "", fmt.Errorf("签名密钥不是 RSA 类型")
	}

	account, err := uc.accountRepo.FindByID(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("获取用户信息失败：%w", err)
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(client.IDTokenLifetime) * time.Second)

	claims := IDTokenClaims{
		TenantID: strconv.FormatInt(tenantID, 10),
		Nonce:    nonce,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        fmt.Sprintf("%d", now.UnixNano()),
			Issuer:    uc.issuer,
			Subject:   strconv.FormatInt(userID, 10),
			Audience:  []string{client.ClientID},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	if containsScope(scopes, "profile") {
		claims.PreferredUsername = account.Username
		claims.Name = account.RealName
		claims.Picture = account.Avatar
	}
	if containsScope(scopes, "email") {
		claims.Email = account.Email
		claims.EmailVerified = account.Email != "" && account.EmailVerified
	}
	if containsScope(scopes, "phone") {
		claims.PhoneNumber = account.Mobile
		claims.PhoneNumberVerified = account.Mobile != "" && account.PhoneVerified
	}
	if containsScope(scopes, "groups") && uc.groupRepo != nil {
		if groups, gErr := uc.groupRepo.GetAccountGroupCodes(ctx, account.ID); gErr == nil {
			claims.Groups = groups
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = key.KeyID

	tokenString, err := token.SignedString(rsaKey)
	if err != nil {
		return "", "", fmt.Errorf("签发令牌失败：%w", err)
	}

	return tokenString, key.KeyID, nil
}

// ==================== OIDC 协议端点业务逻辑 ====================

// DiscoveryDocument OIDC Discovery 文档
type DiscoveryDocument struct {
	Issuer                             string
	AuthorizationEndpoint              string
	TokenEndpoint                      string
	UserInfoEndpoint                   string
	EndSessionEndpoint                 string
	RevocationEndpoint                 string
	IntrospectionEndpoint              string
	JWKSURI                            string
	ResponseTypesSupported             []string
	GrantTypesSupported                []string
	SubjectTypesSupported              []string
	IDTokenSigningAlgValuesSupported   []string
	ScopesSupported                    []string
	TokenEndpointAuthMethodsSupported  []string
	CodeChallengeMethodsSupported      []string
	ClaimsSupported                    []string
	BackchannelLogoutSupported         bool
	BackchannelLogoutSessionSupported  bool
	PushedAuthorizationRequestEndpoint string
	DeviceAuthorizationEndpoint        string
	DPoPSigningAlgValuesSupported      []string
}

// GetDiscoveryDocument 获取 OIDC Discovery 文档
func (uc *OIDCUsecase) GetDiscoveryDocument() (*DiscoveryDocument, error) {
	if uc.issuer == "" {
		return nil, fmt.Errorf("issuer 未配置")
	}
	issuer := strings.TrimRight(uc.issuer, "/")
	return &DiscoveryDocument{
		Issuer:                            issuer,
		AuthorizationEndpoint:             issuer + "/oauth/authorize",
		TokenEndpoint:                     issuer + "/oauth/token",
		UserInfoEndpoint:                  issuer + "/oauth/userinfo",
		EndSessionEndpoint:                issuer + "/oauth/logout",
		RevocationEndpoint:                issuer + "/oauth/revoke",
		IntrospectionEndpoint:             issuer + "/oauth/introspect",
		JWKSURI:                           issuer + "/.well-known/jwks.json",
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token", "client_credentials", GrantTypeTokenExchange, GrantTypeDeviceCode},
		SubjectTypesSupported:             []string{"public"},
		IDTokenSigningAlgValuesSupported:  []string{"RS256"},
		ScopesSupported:                   []string{"openid", "profile", "email", "phone", "groups"},
		TokenEndpointAuthMethodsSupported: []string{"client_secret_basic", "client_secret_post", "none"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		ClaimsSupported: []string{
			"sub", "iss", "aud", "exp", "iat",
			"name", "preferred_username", "picture",
			"email", "email_verified",
			"phone_number", "phone_number_verified",
			"groups",
		},
		BackchannelLogoutSupported:         true,
		BackchannelLogoutSessionSupported:  true,
		PushedAuthorizationRequestEndpoint: issuer + "/oauth/par",
		DeviceAuthorizationEndpoint:        issuer + "/oauth/device_authorization",
		DPoPSigningAlgValuesSupported:      []string{"RS256", "ES256"},
	}, nil
}

// GetJWKS 获取 JWKS 公钥集合
func (uc *OIDCUsecase) GetJWKS(ctx context.Context) (*JWKS, error) {
	ctx = middleware.SkipTenantScope(ctx)
	access, err := uc.certRepo.GetJWKS(ctx, 0, KeyTypeJWT)
	if err != nil {
		return nil, err
	}
	oidc, err := uc.certRepo.GetJWKS(ctx, 0, KeyTypeOIDC)
	if err != nil {
		return nil, err
	}
	return &JWKS{Keys: append(access.Keys, oidc.Keys...)}, nil
}

// UserInfoResponse OIDC UserInfo 端点响应数据
type UserInfoResponse struct {
	Sub                 string
	Name                string
	PreferredUsername   string
	Email               string
	EmailVerified       bool
	HasEmail            bool
	PhoneNumber         string
	PhoneNumberVerified bool
	HasPhone            bool
	Picture             string
	HasPicture          bool
	Groups              []string
}

// GetUserInfoResponse 获取 UserInfo 响应（构建 OIDC 标准格式）
func (uc *OIDCUsecase) GetUserInfoResponse(ctx context.Context, claims authn.Claims) (*UserInfoResponse, error) {
	userInfo, err := uc.GetUserInfo(ctx, claims)
	if err != nil {
		return nil, err
	}

	resp := &UserInfoResponse{
		Sub:               userInfo.UserID,
		Name:              userInfo.Name,
		PreferredUsername: userInfo.PreferredUsername,
	}

	if userInfo.Email != "" {
		resp.HasEmail = true
		resp.Email = userInfo.Email
		resp.EmailVerified = userInfo.EmailVerified
	}

	if userInfo.PhoneNumber != "" {
		resp.HasPhone = true
		resp.PhoneNumber = userInfo.PhoneNumber
		resp.PhoneNumberVerified = userInfo.PhoneNumberVerified
	}

	if userInfo.Picture != "" {
		resp.HasPicture = true
		resp.Picture = userInfo.Picture
	}
	resp.Groups = userInfo.Groups

	return resp, nil
}

// EndSessionRequest RP-Initiated Logout 请求
type EndSessionRequest struct {
	IDTokenHint           string
	PostLogoutRedirectURI string
	State                 string
	ClientID              string
	SessionCookieToken    string
}

// EndSessionResponse RP-Initiated Logout 响应
type EndSessionResponse struct {
	RedirectURL string // 非空时需要 302 重定向
	UserID      int64
	LoggedOut   bool // RedirectURL 为空时返回登出状态
}

// EndSession 处理 RP-Initiated Logout：吊销 IdP 浏览器会话及目标客户端活跃令牌，清除 Cookie，并校验登出回调白名单。
func (uc *OIDCUsecase) EndSession(ctx context.Context, req *EndSessionRequest) (*EndSessionResponse, error) {
	resp := &EndSessionResponse{}
	var (
		client          *ent.OAuthClient
		targetSessionID int64
		notifyClientIDs []string
	)

	if strings.TrimSpace(req.SessionCookieToken) != "" && uc.sessionRepo != nil {
		if sess, err := uc.sessionRepo.Get(middleware.SkipTenantScope(ctx), req.SessionCookieToken); err == nil && sess != nil {
			targetSessionID = sess.ID
			resp.UserID = sess.UserID
		}
	}

	// 在吊销前先快照当前用户的活跃客户端，避免吊销后查不到需要通知的 Back-Channel Logout 目标。
	if resp.UserID > 0 && uc.tokenRepo != nil {
		if ids, err := uc.tokenRepo.ListActiveClientIDsByUser(middleware.SkipTenantScope(ctx), resp.UserID); err == nil {
			notifyClientIDs = append(notifyClientIDs, ids...)
		}
	}

	if targetSessionID > 0 && uc.sessionRepo != nil {
		if sess, err := uc.sessionRepo.Get(middleware.SkipTenantScope(ctx), req.SessionCookieToken); err == nil && sess != nil {
			_ = uc.sessionRepo.RevokeByID(middleware.SkipTenantScope(ctx), sess.ID)
			if uc.revocations != nil {
				if familyID, found, ferr := uc.revocations.FamilyForSession(ctx, sess.ID); ferr == nil && found && familyID != "" {
					_ = uc.revocations.RevokeFamily(ctx, familyID, sess.ExpiresAt)
				}
			}
		}
	}

	if req.IDTokenHint != "" {
		claims, tokenClient, err := uc.verifyEndSessionIDToken(ctx, req.IDTokenHint)
		if err != nil {
			return nil, err
		}
		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			return nil, errors.BadRequest("OIDC_INVALID_ID_TOKEN", "id_token_hint 主体无效")
		}
		resp.UserID = userID
		client = tokenClient
		if uc.tokenRepo != nil {
			if activeTokens, terr := uc.tokenRepo.ListActiveByUserAndClient(middleware.SkipTenantScope(ctx), userID, client.ClientID); terr == nil && uc.revocations != nil {
				for _, tok := range activeTokens {
					jtis := make(map[string]time.Time, 2)
					if tok.AccessTokenJTI != "" {
						jtis[tok.AccessTokenJTI] = tok.AccessExpiresAt
					}
					if tok.RefreshTokenJTI != nil && *tok.RefreshTokenJTI != "" {
						exp := tok.AccessExpiresAt
						if tok.RefreshExpiresAt != nil && tok.RefreshExpiresAt.After(exp) {
							exp = *tok.RefreshExpiresAt
						}
						jtis[*tok.RefreshTokenJTI] = exp
						if familyID, found, ferr := uc.revocations.FamilyForRefresh(ctx, *tok.RefreshTokenJTI); ferr == nil && found && familyID != "" {
							_ = uc.revocations.RevokeFamilyAndTokens(ctx, familyID, exp, jtis)
							continue
						}
					}
					for jti, exp := range jtis {
						_ = uc.revocations.Revoke(ctx, jti, exp)
					}
				}
			}
			_ = uc.tokenRepo.RevokeByUserAndClient(middleware.SkipTenantScope(ctx), userID, client.ClientID, "oidc_end_session")
		}
	} else if clientID := strings.TrimSpace(req.ClientID); clientID != "" && uc.clientRepo != nil {
		if foundClient, err := uc.clientRepo.FindByClientID(middleware.SkipTenantScope(ctx), clientID); err == nil && foundClient != nil && foundClient.Status == 1 {
			client = foundClient
		}
	}

	if req.PostLogoutRedirectURI != "" {
		if client == nil || !utils.ValidateRedirectURI(req.PostLogoutRedirectURI, client.PostLogoutRedirectUris) {
			return nil, errors.BadRequest("OIDC_INVALID_REDIRECT_URI", "post_logout_redirect_uri 未登记")
		}
		redirectURL, err := url.Parse(req.PostLogoutRedirectURI)
		if err != nil {
			return nil, errors.BadRequest("OIDC_INVALID_REDIRECT_URI", "post_logout_redirect_uri 无效")
		}
		if req.State != "" {
			query := redirectURL.Query()
			query.Set("state", req.State)
			redirectURL.RawQuery = query.Encode()
		}
		resp.RedirectURL = redirectURL.String()
	} else {
		resp.LoggedOut = true
	}

	ClearIdPSessionCookie(ctx)

	// 异步触发 OIDC Back-Channel Logout 1.0 通知（使用吊销前快照 + 发起登出的客户端）
	if resp.UserID > 0 {
		if client != nil && client.ClientID != "" {
			notifyClientIDs = append(notifyClientIDs, client.ClientID)
		}
		if len(notifyClientIDs) == 0 && uc.tokenRepo != nil {
			if ids, err := uc.tokenRepo.ListActiveClientIDsByUser(middleware.SkipTenantScope(ctx), resp.UserID); err == nil {
				notifyClientIDs = append(notifyClientIDs, ids...)
			}
		}
		go uc.notifyBackChannelLogoutClients(context.Background(), resp.UserID, targetSessionID, cleanStringSlice(notifyClientIDs))
	}

	return resp, nil
}

// BackChannelLogoutClaims 符合 OIDC Back-Channel Logout 1.0 §2.4 规范的 logout_token 载荷。
type BackChannelLogoutClaims struct {
	Events map[string]struct{} `json:"events"`
	SID    string              `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

const backChannelLogoutEventURI = "http://schemas.openid.net/event/backchannel-logout"

// NotifyBackChannelLogout 向指定用户所有拥有活跃令牌且配置了 backchannel_logout_uri 的客户端异步推送 logout_token。
func (uc *OIDCUsecase) NotifyBackChannelLogout(ctx context.Context, userID int64, sessionID int64) {
	if uc == nil || uc.tokenRepo == nil || userID <= 0 {
		return
	}
	clientIDs, err := uc.tokenRepo.ListActiveClientIDsByUser(middleware.SkipTenantScope(ctx), userID)
	if err != nil || len(clientIDs) == 0 {
		return
	}
	uc.notifyBackChannelLogoutClients(ctx, userID, sessionID, clientIDs)
}

func (uc *OIDCUsecase) notifyBackChannelLogoutClients(ctx context.Context, userID int64, sessionID int64, clientIDs []string) {
	if uc == nil || uc.clientRepo == nil || uc.certRepo == nil || userID <= 0 || len(clientIDs) == 0 {
		return
	}
	baseCtx := middleware.SkipTenantScope(ctx)

	signingKey, err := uc.certRepo.GetOrCreateActiveKey(baseCtx, 0, KeyTypeOIDC)
	if err != nil {
		slog.Warn("Back-Channel Logout 获取签名密钥失败", "user_id", userID, "error", err)
		return
	}
	rsaPriv, ok := signingKey.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return
	}

	httpClient := newSafeHTTPClient(5 * time.Second)
	now := time.Now()
	issuer := strings.TrimRight(uc.issuer, "/")

	for _, cid := range clientIDs {
		cli, err := uc.clientRepo.FindByClientID(baseCtx, cid)
		if err != nil || cli == nil || cli.Status != 1 || strings.TrimSpace(cli.BackchannelLogoutURI) == "" {
			continue
		}
		claims := BackChannelLogoutClaims{
			Events: map[string]struct{}{backChannelLogoutEventURI: {}},
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    issuer,
				Subject:   strconv.FormatInt(userID, 10),
				Audience:  jwt.ClaimStrings{cli.ClientID},
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Minute)),
				ID:        uuid.NewString(),
			},
		}
		if sessionID > 0 {
			claims.SID = strconv.FormatInt(sessionID, 10)
		} else if cli.BackchannelLogoutSessionRequired {
			claims.SID = fmt.Sprintf("u:%d", userID)
		}

		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = signingKey.KeyID
		tok.Header["typ"] = "logout+jwt"
		signed, err := tok.SignedString(rsaPriv)
		if err != nil {
			continue
		}

		form := url.Values{}
		form.Set("logout_token", signed)
		req, err := http.NewRequestWithContext(baseCtx, http.MethodPost, cli.BackchannelLogoutURI, strings.NewReader(form.Encode()))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := httpClient.Do(req)
		if err != nil {
			slog.Warn("Back-Channel Logout 投递失败", "client_id", cli.ClientID, "uri", cli.BackchannelLogoutURI, "error", err)
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			slog.Warn("Back-Channel Logout 对端返回非 2xx", "client_id", cli.ClientID, "status", resp.StatusCode)
		}
	}
}

func (uc *OIDCUsecase) verifyEndSessionIDToken(ctx context.Context, raw string) (*IDTokenClaims, *ent.OAuthClient, error) {
	unverified := new(IDTokenClaims)
	parsed, _, err := jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()})).ParseUnverified(raw, unverified)
	if err != nil || parsed == nil || parsed.Method != jwt.SigningMethodRS256 || len(unverified.Audience) != 1 {
		return nil, nil, errors.BadRequest("OIDC_INVALID_ID_TOKEN", "id_token_hint 无效")
	}
	clientID := unverified.Audience[0]
	client, err := uc.clientRepo.FindByClientID(ctx, clientID)
	if err != nil || client.Status != 1 {
		return nil, nil, errors.BadRequest("OIDC_INVALID_ID_TOKEN", "id_token_hint 客户端无效")
	}
	keys, err := uc.certRepo.GetAllActiveKeys(middleware.SkipTenantScope(ctx), 0, KeyTypeOIDC)
	if err != nil {
		return nil, nil, errors.InternalServer("OIDC_KEY_UNAVAILABLE", "OIDC 验证密钥不可用")
	}
	publicKeys := make(map[string]*rsa.PublicKey, len(keys))
	for _, key := range keys {
		if key.Type != KeyTypeOIDC {
			continue
		}
		publicKey, keyErr := validateJWTVerificationKey(key)
		if keyErr != nil {
			return nil, nil, errors.InternalServer("OIDC_KEY_INVALID", "OIDC 验证密钥无效")
		}
		publicKeys[key.KeyID] = publicKey
	}
	claims := new(IDTokenClaims)
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodRS256 {
			return nil, ErrInvalidToken
		}
		kid, ok := token.Header["kid"].(string)
		if !ok || kid == "" {
			return nil, ErrInvalidToken
		}
		key, ok := publicKeys[kid]
		if !ok {
			return nil, ErrInvalidToken
		}
		return key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}), jwt.WithIssuer(uc.issuer), jwt.WithAudience(clientID), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	tenantID, tenantErr := strconv.ParseInt(claims.TenantID, 10, 64)
	if err != nil || !token.Valid || claims.IssuedAt == nil || claims.ExpiresAt == nil || claims.Subject == "" || tenantErr != nil || !clientAcceptsTenant(client, tenantID) {
		return nil, nil, errors.BadRequest("OIDC_INVALID_ID_TOKEN", "id_token_hint 无效")
	}
	return claims, client, nil
}

// DiscoveryFromProto Discovery 端点（Proto 入口）
func (uc *OIDCUsecase) DiscoveryFromProto(ctx context.Context) (*v1.DiscoveryResponse, error) {
	doc, err := uc.GetDiscoveryDocument()
	if err != nil {
		return nil, ErrOIDCNotConfigured
	}
	return &v1.DiscoveryResponse{
		Issuer:                             doc.Issuer,
		AuthorizationEndpoint:              doc.AuthorizationEndpoint,
		TokenEndpoint:                      doc.TokenEndpoint,
		UserinfoEndpoint:                   doc.UserInfoEndpoint,
		JwksUri:                            doc.JWKSURI,
		ResponseTypesSupported:             doc.ResponseTypesSupported,
		SubjectTypesSupported:              doc.SubjectTypesSupported,
		IdTokenSigningAlgValuesSupported:   doc.IDTokenSigningAlgValuesSupported,
		ScopesSupported:                    doc.ScopesSupported,
		TokenEndpointAuthMethodsSupported:  doc.TokenEndpointAuthMethodsSupported,
		ClaimsSupported:                    doc.ClaimsSupported,
		EndSessionEndpoint:                 doc.EndSessionEndpoint,
		RevocationEndpoint:                 doc.RevocationEndpoint,
		IntrospectionEndpoint:              doc.IntrospectionEndpoint,
		GrantTypesSupported:                doc.GrantTypesSupported,
		CodeChallengeMethodsSupported:      doc.CodeChallengeMethodsSupported,
		BackchannelLogoutSupported:         doc.BackchannelLogoutSupported,
		BackchannelLogoutSessionSupported:  doc.BackchannelLogoutSessionSupported,
		PushedAuthorizationRequestEndpoint: doc.PushedAuthorizationRequestEndpoint,
		DeviceAuthorizationEndpoint:        doc.DeviceAuthorizationEndpoint,
		DpopSigningAlgValuesSupported:      doc.DPoPSigningAlgValuesSupported,
	}, nil
}

// JWKSFromProto JWKS 端点（Proto 入口）
func (uc *OIDCUsecase) JWKSFromProto(ctx context.Context) (*v1.JWKSResponse, error) {
	jwks, err := uc.GetJWKS(ctx)
	if err != nil {
		return nil, err
	}

	keys := make([]*v1.JSONWebKey, 0, len(jwks.Keys))
	for _, k := range jwks.Keys {
		keys = append(keys, &v1.JSONWebKey{
			Kty: k.KeyType,
			Kid: k.KeyID,
			Alg: k.Algorithm,
			Use: k.Use,
			N:   k.N,
			E:   k.E,
			X:   k.X,
			Y:   k.Y,
			Crv: k.Crv,
		})
	}
	return &v1.JWKSResponse{Keys: keys}, nil
}

// UserInfoFromProto 使用 Gateway 写入的可信身份获取用户信息。
func (uc *OIDCUsecase) UserInfoFromProto(ctx context.Context) (*v1.UserInfoResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, ErrOIDCUnauthorized
	}

	resp, err := uc.GetUserInfoResponse(ctx, claims)
	if err != nil {
		return nil, err
	}

	return &v1.UserInfoResponse{
		Sub:                 resp.Sub,
		Name:                resp.Name,
		PreferredUsername:   resp.PreferredUsername,
		Email:               resp.Email,
		EmailVerified:       resp.EmailVerified,
		PhoneNumber:         resp.PhoneNumber,
		PhoneNumberVerified: resp.PhoneNumberVerified,
		Picture:             resp.Picture,
		Groups:              resp.Groups,
	}, nil
}

// EndSessionFromProto EndSession 端点（Proto 入口）
func (uc *OIDCUsecase) EndSessionFromProto(ctx context.Context, req *v1.EndSessionRequest) (*v1.EndSessionResponse, error) {
	resp, err := uc.EndSession(ctx, &EndSessionRequest{
		IDTokenHint:           req.IdTokenHint,
		PostLogoutRedirectURI: req.PostLogoutRedirectUri,
		State:                 req.State,
		ClientID:              req.ClientId,
	})
	if err != nil {
		return nil, err
	}

	return &v1.EndSessionResponse{
		RedirectUrl: resp.RedirectURL,
		UserId:      resp.UserID,
		LoggedOut:   resp.LoggedOut,
	}, nil
}

type IDTokenClaims struct {
	TenantID            string   `json:"tid,omitempty"`
	Name                string   `json:"name,omitempty"`
	PreferredUsername   string   `json:"preferred_username,omitempty"`
	Picture             string   `json:"picture,omitempty"`
	Email               string   `json:"email,omitempty"`
	EmailVerified       bool     `json:"email_verified,omitempty"`
	PhoneNumber         string   `json:"phone_number,omitempty"`
	PhoneNumberVerified bool     `json:"phone_number_verified,omitempty"`
	Groups              []string `json:"groups,omitempty"`
	AuthTime            int64    `json:"auth_time,omitempty"`
	Nonce               string   `json:"nonce,omitempty"`
	jwt.RegisteredClaims
}

func containsScope(scopes []string, target string) bool {
	for _, scope := range scopes {
		if scope == target {
			return true
		}
	}
	return false
}
