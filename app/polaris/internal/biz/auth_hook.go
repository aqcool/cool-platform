package biz

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHookRepo interface {
	List(ctx context.Context, tenantID int64) ([]*ent.AuthHook, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.AuthHook, error)
	Create(ctx context.Context, h *ent.AuthHook) (*ent.AuthHook, error)
	Update(ctx context.Context, h *ent.AuthHook) (*ent.AuthHook, error)
	Delete(ctx context.Context, tenantID, id int64) error
}

type AuthHookUsecase struct {
	repo AuthHookRepo
}

func NewAuthHookUsecase(repo AuthHookRepo) *AuthHookUsecase {
	return &AuthHookUsecase{repo: repo}
}

func validHookTrigger(t string) bool {
	switch t {
	case "pre_register", "pre_login", "pre_token_issue":
		return true
	default:
		return false
	}
}

func (uc *AuthHookUsecase) ListFromProto(ctx context.Context) (*v1.ListAuthHooksResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.AuthHookConfig, 0, len(items))
	for _, it := range items {
		res = append(res, convertAuthHookToProto(it))
	}
	return &v1.ListAuthHooksResponse{Items: res}, nil
}

func (uc *AuthHookUsecase) CreateFromProto(ctx context.Context, req *v1.CreateAuthHookRequest) (*v1.CreateAuthHookResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	trigger := strings.TrimSpace(req.GetTrigger())
	if !validHookTrigger(trigger) {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "trigger 必须为 pre_register / pre_login / pre_token_issue")
	}
	u, err := validateWebhookURL(req.GetUrl())
	if err != nil {
		return nil, err
	}
	secret, err := generateWebhookSecret()
	if err != nil {
		return nil, err
	}
	timeoutMs := int(req.GetTimeoutMs())
	if timeoutMs <= 0 || timeoutMs > 10000 {
		timeoutMs = 2000
	}
	failPolicy := strings.TrimSpace(req.GetFailPolicy())
	if failPolicy != "closed" {
		failPolicy = "open"
	}
	priority := int(req.GetPriority())
	if priority <= 0 {
		priority = 100
	}

	created, err := uc.repo.Create(ctx, &ent.AuthHook{
		TenantID:   tenantID,
		Name:       strings.TrimSpace(req.GetName()),
		Trigger:    trigger,
		URL:        u,
		Secret:     secret,
		TimeoutMs:  timeoutMs,
		FailPolicy: failPolicy,
		Priority:   priority,
		Status:     1,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateAuthHookResponse{
		Hook:          convertAuthHookToProto(created),
		SigningSecret: secret,
	}, nil
}

func (uc *AuthHookUsecase) UpdateFromProto(ctx context.Context, req *v1.UpdateAuthHookRequest) (*v1.AuthHookConfig, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	existing, err := uc.repo.FindByID(ctx, tenantID, req.GetId())
	if err != nil {
		return nil, err
	}
	merged := *existing
	if name := strings.TrimSpace(req.GetName()); name != "" {
		merged.Name = name
	}
	if rawURL := strings.TrimSpace(req.GetUrl()); rawURL != "" {
		u, err := validateWebhookURL(rawURL)
		if err != nil {
			return nil, err
		}
		merged.URL = u
	}
	if req.TimeoutMs != nil && *req.TimeoutMs >= 200 && *req.TimeoutMs <= 10000 {
		merged.TimeoutMs = int(*req.TimeoutMs)
	}
	if req.FailPolicy != nil && (*req.FailPolicy == "open" || *req.FailPolicy == "closed") {
		merged.FailPolicy = *req.FailPolicy
	}
	if req.Priority != nil {
		merged.Priority = int(*req.Priority)
	}
	if req.Status != nil && (*req.Status == 1 || *req.Status == 2) {
		merged.Status = int(*req.Status)
	}
	updated, err := uc.repo.Update(ctx, &merged)
	if err != nil {
		return nil, err
	}
	return convertAuthHookToProto(updated), nil
}

func (uc *AuthHookUsecase) DeleteFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.Delete(ctx, tenantID, id)
}

func (uc *AuthHookUsecase) TestFromProto(ctx context.Context, id int64) (*v1.TestAuthHookResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	h, err := uc.repo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	body, _ := json.Marshal(map[string]any{
		"trigger":   h.Trigger,
		"tenant_id": tenantID,
		"test":      true,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
	client := newSafeHTTPClient(time.Duration(h.TimeoutMs) * time.Millisecond)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Polaris-Hook-Trigger", h.Trigger)
	req.Header.Set("X-Polaris-Timestamp", ts)
	req.Header.Set("X-Polaris-Signature-256", signWebhookPayload(h.Secret, ts, string(body)))

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return &v1.TestAuthHookResponse{
			Allowed:   h.FailPolicy == "open",
			Message:   err.Error(),
			LatencyMs: latency,
		}, nil
	}
	defer resp.Body.Close()

	var hookReply struct {
		Allow   *bool  `json:"allow"`
		Message string `json:"message"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&hookReply)
	allowed := resp.StatusCode >= 200 && resp.StatusCode < 300
	if hookReply.Allow != nil {
		allowed = *hookReply.Allow
	}
	return &v1.TestAuthHookResponse{
		Allowed:    allowed,
		HttpStatus: int32(resp.StatusCode),
		Message:    hookReply.Message,
		LatencyMs:  latency,
	}, nil
}

// ExecuteTrigger 在主认证链路（pre_login / pre_register / pre_token_issue）同步执行已启用的 Hook。
func (uc *AuthHookUsecase) ExecuteTrigger(ctx context.Context, tenantID int64, trigger string, payload map[string]any) error {
	if tenantID <= 0 || !validHookTrigger(trigger) {
		return nil
	}
	hooks, err := uc.repo.List(middleware.SkipTenantScope(ctx), tenantID)
	if err != nil || len(hooks) == 0 {
		return nil
	}
	body, _ := json.Marshal(map[string]any{
		"trigger":   trigger,
		"tenant_id": tenantID,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"payload":   payload,
	})
	for _, h := range hooks {
		if h.Status != 1 || h.Trigger != trigger {
			continue
		}
		client := newSafeHTTPClient(time.Duration(h.TimeoutMs) * time.Millisecond)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
		if err != nil {
			if h.FailPolicy == "closed" {
				return errors.Forbidden("AUTH_HOOK_BLOCKED", "认证策略校验未通过")
			}
			continue
		}
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Polaris-Hook-Trigger", h.Trigger)
		req.Header.Set("X-Polaris-Timestamp", ts)
		req.Header.Set("X-Polaris-Signature-256", signWebhookPayload(h.Secret, ts, string(body)))

		resp, err := client.Do(req)
		if err != nil {
			if h.FailPolicy == "closed" {
				return errors.Forbidden("AUTH_HOOK_UNAVAILABLE", "外部安全风控校验超时，已拒绝访问")
			}
			continue
		}
		var reply struct {
			Allow   *bool  `json:"allow"`
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&reply)
		_ = resp.Body.Close()

		allowed := resp.StatusCode >= 200 && resp.StatusCode < 300
		if reply.Allow != nil {
			allowed = *reply.Allow
		}
		if !allowed {
			msg := strings.TrimSpace(reply.Message)
			if msg == "" {
				msg = "安全策略已拒绝本次认证请求"
			}
			return errors.Forbidden("AUTH_HOOK_DENIED", msg)
		}
	}
	return nil
}

func convertAuthHookToProto(po *ent.AuthHook) *v1.AuthHookConfig {
	return &v1.AuthHookConfig{
		Id:         po.ID,
		TenantId:   po.TenantID,
		Name:       po.Name,
		Trigger:    po.Trigger,
		Url:        po.URL,
		TimeoutMs:  int32(po.TimeoutMs),
		FailPolicy: po.FailPolicy,
		Priority:   int32(po.Priority),
		Status:     int32(po.Status),
		HasSecret:  po.Secret != "",
		CreatedAt:  timestamppb.New(po.CreatedAt),
		UpdatedAt:  timestamppb.New(po.UpdatedAt),
	}
}
