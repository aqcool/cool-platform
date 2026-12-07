package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
)

// ImpersonateAccountFromProto 允许管理员临时模拟同租户普通成员（不可模拟自己或平台超管），签发带 act Claim 的短期受限 Token 并写入高危审计。
func (uc *AuthUsecase) ImpersonateAccountFromProto(ctx context.Context, req *v1.ImpersonateAccountRequest) (*v1.ImpersonateAccountResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	targetID := req.GetTargetAccountId()
	if targetID <= 0 {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "目标账号 ID 不能为空")
	}
	if targetID == claims.UserID {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "不能模拟当前登录账号自身")
	}

	target, err := uc.accountRepo.FindByID(middleware.SkipTenantScope(ctx), targetID)
	if err != nil || target == nil {
		return nil, errors.NotFound("ACCOUNT_NOT_FOUND", "目标账号不存在")
	}
	if target.IsSuper {
		return nil, errors.Forbidden("IMPERSONATION_FORBIDDEN", "安全策略禁止模拟平台超级管理员账号")
	}
	if target.Status != 1 {
		return nil, errors.BadRequest("ACCOUNT_DISABLED", "目标账号未处于正常启用状态，无法模拟")
	}
	if !claims.IsSuper {
		tenantID := middleware.GetTenantIDFromContext(ctx)
		if tenantID <= 0 {
			tenantID = claims.TenantID
		}
		if target.TenantID != tenantID {
			return nil, errors.Forbidden("CROSS_TENANT_OPERATION", "禁止跨租户模拟其他租户账号")
		}
	}

	ttlMinutes := int(req.GetTtlMinutes())
	if ttlMinutes <= 0 {
		ttlMinutes = 15
	}
	if ttlMinutes > 30 {
		ttlMinutes = 30
	}
	ttl := time.Duration(ttlMinutes) * time.Minute

	pair, err := uc.tokens.IssueImpersonation(claims.UserID, target.ID, target.TenantID, ttl)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "auth.impersonate",
		OperationType: "CREATE",
		ResourceType:  "account",
		TargetType:    "account",
		TargetID:      strconv.FormatInt(target.ID, 10),
		TargetName:    target.Username,
		Summary:       "管理员发起身份模拟",
		Representation: map[string]any{
			"actor_id":    claims.UserID,
			"target_id":   target.ID,
			"ttl_minutes": ttlMinutes,
			"reason":      strings.TrimSpace(req.GetReason()),
		},
	})
	if uc.webhookUC != nil {
		uc.webhookUC.DispatchEvent(ctx, target.TenantID, "auth.impersonate", map[string]any{
			"actor_id":        claims.UserID,
			"target_id":       target.ID,
			"target_username": target.Username,
			"ttl_minutes":     ttlMinutes,
		})
	}

	return &v1.ImpersonateAccountResponse{
		AccessToken:     pair.AccessToken,
		ExpiresIn:       int64(ttl.Seconds()),
		TargetAccountId: target.ID,
		TargetUsername:  target.Username,
		ActorAccountId:  claims.UserID,
	}, nil
}

const magicLinkTTL = 15 * time.Minute

func magicLinkFlowKey(rawToken string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(rawToken)))
	return "magic_link:" + hex.EncodeToString(sum[:])
}

// SendMagicLinkFromProto 生成 15 分钟一次性邮箱免密登录链接。
func (uc *AuthUsecase) SendMagicLinkFromProto(ctx context.Context, req *v1.SendMagicLinkRequest) (*v1.SendMagicLinkResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	if email == "" || !strings.Contains(email, "@") {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "请输入有效的邮箱地址")
	}
	acc, err := uc.accountRepo.FindByEmail(middleware.SkipTenantScope(ctx), email)
	if err != nil || acc == nil || acc.Status != 1 {
		// 防止账号枚举：始终返回已发送提示
		return &v1.SendMagicLinkResponse{Sent: true, ExpireMinutes: int32(magicLinkTTL / time.Minute)}, nil
	}
	if acc.IsSuper {
		// 安全策略：平台超级管理员禁止使用免密链接直接登录
		return &v1.SendMagicLinkResponse{Sent: true, ExpireMinutes: int32(magicLinkTTL / time.Minute)}, nil
	}
	if uc.loginFlowStore != nil {
		if cnt, cerr := uc.loginFlowStore.GetCodeHourlyCount(ctx, acc.ID, "magic_link"); cerr == nil && cnt >= 5 {
			return nil, errors.New(429, "TOO_MANY_REQUESTS", "发送过于频繁，请稍后再试")
		}
		_ = uc.loginFlowStore.IncrCodeHourlyCount(ctx, acc.ID, "magic_link", time.Hour)
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	rawToken := base64.RawURLEncoding.EncodeToString(b)
	if uc.loginFlowStore != nil {
		if err := uc.loginFlowStore.SaveFlowState(ctx, magicLinkFlowKey(rawToken), []byte(fmt.Sprintf("%d:%d", acc.ID, acc.TenantID)), magicLinkTTL); err != nil {
			return nil, err
		}
	}
	base := strings.TrimRight(strings.TrimSpace(uc.consoleURL), "/")
	if base == "" {
		base = "http://localhost:8002"
	}
	magicURL := fmt.Sprintf("%s/auth/magic-link?token=%s", base, url.QueryEscape(rawToken))
	if uc.messageSender == nil {
		return nil, errors.InternalServer("EMAIL_SERVICE_UNAVAILABLE", "邮件服务未配置，无法发送免密登录链接")
	}
	body := fmt.Sprintf("您好，请点击以下一次性链接完成免密登录（15 分钟内有效）：\n\n%s\n\n如非本人操作，请忽略此邮件。", magicURL)
	if err := uc.messageSender.SendEmail(middleware.SkipTenantScope(ctx), acc.TenantID, acc.Email, "一次性免密登录链接", body); err != nil {
		return nil, errors.InternalServer("MAGIC_LINK_SEND_FAILED", "免密登录邮件发送失败，请稍后重试")
	}
	return &v1.SendMagicLinkResponse{
		Sent:          true,
		ExpireMinutes: int32(magicLinkTTL / time.Minute),
	}, nil
}

// VerifyMagicLinkFromProto 校验一次性免密登录链接并签发认证会话。
func (uc *AuthUsecase) VerifyMagicLinkFromProto(ctx context.Context, req *v1.VerifyMagicLinkRequest) (*v1.AuthLoginResponse, error) {
	rawToken := strings.TrimSpace(req.GetToken())
	if rawToken == "" || uc.loginFlowStore == nil {
		return nil, errors.BadRequest("INVALID_MAGIC_LINK", "免密登录链接无效或已过期")
	}
	key := magicLinkFlowKey(rawToken)
	rawBytes, found, err := uc.loginFlowStore.GetFlowState(ctx, key)
	if err != nil || !found || len(rawBytes) == 0 {
		return nil, errors.BadRequest("INVALID_MAGIC_LINK", "免密登录链接无效或已过期")
	}
	_ = uc.loginFlowStore.DeleteFlowState(ctx, key)

	parts := strings.SplitN(string(rawBytes), ":", 2)
	if len(parts) != 2 {
		return nil, errors.BadRequest("INVALID_MAGIC_LINK", "免密登录令牌已损坏")
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || userID <= 0 {
		return nil, errors.BadRequest("INVALID_MAGIC_LINK", "免密登录令牌无效")
	}

	acc, err := uc.accountRepo.FindByID(middleware.SkipTenantScope(ctx), userID)
	if err != nil || acc == nil || acc.Status != 1 {
		return nil, errors.Forbidden("ACCOUNT_DISABLED", "账号不存在或已禁用")
	}

	pair, err := uc.tokens.IssueUser(acc.ID, acc.TenantID, acc.IsSuper)
	if err != nil {
		return nil, err
	}
	return &v1.AuthLoginResponse{
		Status:       "success",
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		Message:      "免密登录成功",
	}, nil
}
