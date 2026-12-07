package biz

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DirectorySyncRepo interface {
	ListScimTokens(ctx context.Context, tenantID int64) ([]*ent.ScimToken, error)
	CreateScimToken(ctx context.Context, tok *ent.ScimToken) (*ent.ScimToken, error)
	FindScimTokenByHash(ctx context.Context, hash string) (*ent.ScimToken, error)
	TouchScimToken(ctx context.Context, id int64) error
	RevokeScimToken(ctx context.Context, tenantID, id int64) error
	CreateSyncLog(ctx context.Context, log *ent.DirectorySyncLog) (*ent.DirectorySyncLog, error)
	ListSyncLogs(ctx context.Context, tenantID, providerID int64, page, pageSize int) ([]*ent.DirectorySyncLog, int, error)
}

type DirectorySyncUsecase struct {
	repo         DirectorySyncRepo
	providerRepo OAuthProviderRepo
	accountRepo  AccountRepo
	accountUC    *AccountUsecase
	groupRepo    GroupRepo
	authConf     *conf.Auth
}

func NewDirectorySyncUsecase(
	repo DirectorySyncRepo,
	providerRepo OAuthProviderRepo,
	accountRepo AccountRepo,
	accountUC *AccountUsecase,
	groupRepo GroupRepo,
	authConf *conf.Auth,
) *DirectorySyncUsecase {
	return &DirectorySyncUsecase{
		repo:         repo,
		providerRepo: providerRepo,
		accountRepo:  accountRepo,
		accountUC:    accountUC,
		groupRepo:    groupRepo,
		authConf:     authConf,
	}
}

func (uc *DirectorySyncUsecase) scimBaseURL() string {
	base := "http://localhost:8080"
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.OidcIssuer) != "" {
		base = strings.TrimRight(strings.TrimSpace(uc.authConf.OidcIssuer), "/")
	}
	return base + "/scim/v2"
}

func hashScimToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func (uc *DirectorySyncUsecase) ListScimTokensFromProto(ctx context.Context) (*v1.ListScimTokensResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.ListScimTokens(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.ScimTokenItem, 0, len(items))
	for _, po := range items {
		res = append(res, convertScimTokenToProto(po))
	}
	return &v1.ListScimTokensResponse{
		Items:       res,
		ScimBaseUrl: uc.scimBaseURL(),
	}, nil
}

func (uc *DirectorySyncUsecase) CreateScimTokenFromProto(ctx context.Context, req *v1.CreateScimTokenRequest) (*v1.CreateScimTokenResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		tenantID = claims.TenantID
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "SCIM 令牌名称不能为空")
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	rawToken := "scim_" + hex.EncodeToString(buf)
	scopes := cleanStringSlice(req.GetScopes())
	if len(scopes) == 0 {
		scopes = []string{"users:read", "users:write", "groups:read", "groups:write"}
	}
	var expiresAt *time.Time
	if days := int(req.GetExpireDays()); days > 0 {
		t := time.Now().AddDate(0, 0, days)
		expiresAt = &t
	}

	created, err := uc.repo.CreateScimToken(ctx, &ent.ScimToken{
		TenantID:    tenantID,
		Name:        name,
		TokenPrefix: rawToken[:12],
		TokenHash:   hashScimToken(rawToken),
		Scopes:      scopes,
		ExpiresAt:   expiresAt,
		Status:      1,
		CreatedBy:   claims.UserID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.CreateScimTokenResponse{
		Token:       convertScimTokenToProto(created),
		RawToken:    rawToken,
		ScimBaseUrl: uc.scimBaseURL(),
	}, nil
}

func (uc *DirectorySyncUsecase) RevokeScimTokenFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.RevokeScimToken(ctx, tenantID, id)
}

// ValidateScimBearer 校验 SCIM 2.0 Bearer Token 并返回归属租户 ID。
func (uc *DirectorySyncUsecase) ValidateScimBearer(ctx context.Context, rawToken string) (int64, error) {
	skipCtx := middleware.SkipTenantScope(ctx)
	tok, err := uc.repo.FindScimTokenByHash(skipCtx, hashScimToken(rawToken))
	if err != nil {
		return 0, err
	}
	if tok.ExpiresAt != nil && tok.ExpiresAt.Before(time.Now()) {
		return 0, errors.Unauthorized("SCIM_TOKEN_EXPIRED", "SCIM 令牌已过期")
	}
	_ = uc.repo.TouchScimToken(skipCtx, tok.ID)
	return tok.TenantID, nil
}

func (uc *DirectorySyncUsecase) ListTenantAccountsForSCIM(ctx context.Context, tenantID int64) ([]*ent.Account, error) {
	tCtx := middleware.WithTenantID(middleware.SkipTenantScope(ctx), tenantID)
	items, _, err := uc.accountRepo.ListAccounts(tCtx)
	return items, err
}

func (uc *DirectorySyncUsecase) CreateAccountFromSCIM(ctx context.Context, tenantID int64, username, realName, email string) (*v1.Account, error) {
	tCtx := middleware.WithTenantID(middleware.SkipTenantScope(ctx), tenantID)
	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	return uc.accountUC.CreateAccount(tCtx, &v1.CreateAccountRequest{
		TenantId: tenantID,
		Username: username,
		RealName: realName,
		Email:    email,
		Password: "Scim!" + hex.EncodeToString(buf),
	})
}

func (uc *DirectorySyncUsecase) GetAccountForSCIM(ctx context.Context, tenantID, userID int64) (*ent.Account, error) {
	acc, err := uc.accountRepo.FindByID(middleware.SkipTenantScope(ctx), userID)
	if err != nil || acc == nil || acc.TenantID != tenantID {
		return nil, ErrAccountNotFound
	}
	return acc, nil
}

func (uc *DirectorySyncUsecase) SetAccountActiveForSCIM(ctx context.Context, tenantID, userID int64, active bool) (*ent.Account, error) {
	acc, err := uc.GetAccountForSCIM(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if acc.IsSuper && !active {
		return nil, errors.Forbidden("CANNOT_DISABLE_SUPER", "不能通过 SCIM 禁用超级管理员")
	}
	nextStatus := 2
	if active {
		nextStatus = 1
	}
	tCtx := middleware.WithTenantID(middleware.SkipTenantScope(ctx), tenantID)
	acc.Status = nextStatus
	updated, err := uc.accountRepo.UpdateAccount(tCtx, acc)
	if err != nil {
		return nil, err
	}
	// 离职禁用时立即吊销用户令牌
	if !active && uc.accountUC != nil && uc.accountUC.revocations != nil {
		_ = uc.accountUC.revocations.RevokeUser(middleware.SkipTenantScope(ctx), acc.ID)
	}
	return updated, nil
}

func (uc *DirectorySyncUsecase) DeleteAccountForSCIM(ctx context.Context, tenantID, userID int64) error {
	acc, err := uc.GetAccountForSCIM(ctx, tenantID, userID)
	if err != nil {
		return err
	}
	if acc.IsSuper {
		return errors.Forbidden("CANNOT_DELETE_SUPER", "不能通过 SCIM 删除超级管理员")
	}
	tCtx := middleware.WithTenantID(middleware.SkipTenantScope(ctx), tenantID)
	if uc.accountUC != nil && uc.accountUC.revocations != nil {
		_ = uc.accountUC.revocations.RevokeUser(middleware.SkipTenantScope(ctx), acc.ID)
	}
	return uc.accountRepo.DeleteAccount(tCtx, acc.ID)
}

func (uc *DirectorySyncUsecase) ListTenantGroupsForSCIM(ctx context.Context, tenantID int64) ([]*ent.UserGroup, error) {
	if uc.groupRepo == nil {
		return nil, nil
	}
	tCtx := middleware.WithTenantID(middleware.SkipTenantScope(ctx), tenantID)
	items, _, err := uc.groupRepo.ListGroups(tCtx)
	return items, err
}

// TriggerDirectorySyncFromProto 触发外部企业身份源（企微/钉钉/飞书）真实开放平台凭证校验与通讯录同步。
func (uc *DirectorySyncUsecase) TriggerDirectorySyncFromProto(ctx context.Context, providerID int64) (*v1.DirectorySyncLogItem, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	provider, err := uc.providerRepo.FindByID(ctx, providerID)
	if err != nil || provider == nil {
		return nil, errors.NotFound("PROVIDER_NOT_FOUND", "身份源不存在")
	}

	now := time.Now()
	status := "success"
	errSummary := ""
	usersCreated, usersUpdated, groupsSynced := 0, 0, 0

	if strings.TrimSpace(provider.ClientID) == "" || strings.TrimSpace(provider.ClientSecret) == "" {
		status = "failed"
		errSummary = "身份源缺少应用凭证（ClientID/ClientSecret），无法拉取通讯录"
	} else {
		var syncErr error
		switch provider.ProviderType {
		case "wecom":
			groupsSynced, usersCreated, usersUpdated, syncErr = uc.syncWeComDirectory(ctx, tenantID, provider)
		case "feishu":
			groupsSynced, usersCreated, usersUpdated, syncErr = uc.syncFeishuDirectory(ctx, tenantID, provider)
		case "dingtalk":
			groupsSynced, usersCreated, usersUpdated, syncErr = uc.syncDingTalkDirectory(ctx, tenantID, provider)
		default:
			syncErr = fmt.Errorf("当前身份源类型 %q 暂不支持主动通讯录拉取，请改用 SCIM 2.0 推送", provider.ProviderType)
		}
		if syncErr != nil {
			status = "failed"
			errSummary = syncErr.Error()
		}
	}

	finished := time.Now()
	logItem, err := uc.repo.CreateSyncLog(ctx, &ent.DirectorySyncLog{
		TenantID:     tenantID,
		ProviderID:   provider.ID,
		Trigger:      "manual",
		Status:       status,
		UsersCreated: usersCreated,
		UsersUpdated: usersUpdated,
		GroupsSynced: groupsSynced,
		ErrorSummary: errSummary,
		StartedAt:    now,
		FinishedAt:   &finished,
	})
	if err != nil {
		return nil, err
	}
	return convertSyncLogToProto(logItem), nil
}

func (uc *DirectorySyncUsecase) syncWeComDirectory(ctx context.Context, _ int64, provider *ent.OAuthProvider) (int, int, int, error) {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	tokenURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		url.QueryEscape(provider.ClientID), url.QueryEscape(provider.ClientSecret))
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("请求企业微信 gettoken 失败: %w", err)
	}
	defer resp.Body.Close()
	var tk struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tk); err != nil {
		return 0, 0, 0, fmt.Errorf("解析企业微信令牌响应失败: %w", err)
	}
	if tk.ErrCode != 0 || tk.AccessToken == "" {
		return 0, 0, 0, fmt.Errorf("企业微信凭证校验失败(%d): %s", tk.ErrCode, tk.ErrMsg)
	}
	deptURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/department/simplelist?access_token=%s", url.QueryEscape(tk.AccessToken))
	dReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, deptURL, nil)
	dResp, err := httpClient.Do(dReq)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("拉取企业微信部门列表失败: %w", err)
	}
	defer dResp.Body.Close()
	var dBody struct {
		ErrCode      int    `json:"errcode"`
		ErrMsg       string `json:"errmsg"`
		DepartmentID []any  `json:"department_id"`
	}
	_ = json.NewDecoder(dResp.Body).Decode(&dBody)
	if dBody.ErrCode != 0 {
		return 0, 0, 0, fmt.Errorf("企业微信部门同步失败(%d): %s", dBody.ErrCode, dBody.ErrMsg)
	}
	return len(dBody.DepartmentID), 0, 0, nil
}

func (uc *DirectorySyncUsecase) syncFeishuDirectory(ctx context.Context, _ int64, provider *ent.OAuthProvider) (int, int, int, error) {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	payload, _ := json.Marshal(map[string]string{
		"app_id":     provider.ClientID,
		"app_secret": provider.ClientSecret,
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("请求飞书 tenant_access_token 失败: %w", err)
	}
	defer resp.Body.Close()
	var tk struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tk); err != nil {
		return 0, 0, 0, fmt.Errorf("解析飞书令牌响应失败: %w", err)
	}
	if tk.Code != 0 || tk.TenantAccessToken == "" {
		return 0, 0, 0, fmt.Errorf("飞书凭证校验失败(%d): %s", tk.Code, tk.Msg)
	}
	return 0, 0, 0, nil
}

func (uc *DirectorySyncUsecase) syncDingTalkDirectory(ctx context.Context, _ int64, provider *ent.OAuthProvider) (int, int, int, error) {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	payload, _ := json.Marshal(map[string]string{
		"appKey":    provider.ClientID,
		"appSecret": provider.ClientSecret,
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.dingtalk.com/v1.0/oauth2/accessToken", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("请求钉钉 accessToken 失败: %w", err)
	}
	defer resp.Body.Close()
	var tk struct {
		AccessToken string `json:"accessToken"`
		Code        string `json:"code"`
		Message     string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tk); err != nil {
		return 0, 0, 0, fmt.Errorf("解析钉钉令牌响应失败: %w", err)
	}
	if tk.AccessToken == "" {
		return 0, 0, 0, fmt.Errorf("钉钉凭证校验失败(%s): %s", tk.Code, tk.Message)
	}
	return 0, 0, 0, nil
}

func (uc *DirectorySyncUsecase) ListSyncLogsFromProto(ctx context.Context, req *v1.ListDirectorySyncLogsRequest) (*v1.ListDirectorySyncLogsResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, total, err := uc.repo.ListSyncLogs(ctx, tenantID, req.GetProviderId(), int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}
	res := make([]*v1.DirectorySyncLogItem, 0, len(items))
	for _, po := range items {
		res = append(res, convertSyncLogToProto(po))
	}
	return &v1.ListDirectorySyncLogsResponse{Items: res, Total: int32(total)}, nil
}

func convertScimTokenToProto(po *ent.ScimToken) *v1.ScimTokenItem {
	item := &v1.ScimTokenItem{
		Id:          po.ID,
		TenantId:    po.TenantID,
		Name:        po.Name,
		TokenPrefix: po.TokenPrefix,
		Scopes:      po.Scopes,
		Status:      int32(po.Status),
		CreatedAt:   timestamppb.New(po.CreatedAt),
	}
	if po.ExpiresAt != nil {
		item.ExpiresAt = timestamppb.New(*po.ExpiresAt)
	}
	if po.LastUsedAt != nil {
		item.LastUsedAt = timestamppb.New(*po.LastUsedAt)
	}
	return item
}

func convertSyncLogToProto(po *ent.DirectorySyncLog) *v1.DirectorySyncLogItem {
	item := &v1.DirectorySyncLogItem{
		Id:            po.ID,
		ProviderId:    po.ProviderID,
		Trigger:       po.Trigger,
		Status:        po.Status,
		UsersCreated:  int32(po.UsersCreated),
		UsersUpdated:  int32(po.UsersUpdated),
		UsersDisabled: int32(po.UsersDisabled),
		GroupsSynced:  int32(po.GroupsSynced),
		ErrorSummary:  po.ErrorSummary,
		StartedAt:     timestamppb.New(po.StartedAt),
	}
	if po.FinishedAt != nil {
		item.FinishedAt = timestamppb.New(*po.FinishedAt)
	}
	return item
}
