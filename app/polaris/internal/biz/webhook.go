package biz

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type WebhookRepo interface {
	List(ctx context.Context, tenantID int64) ([]*ent.Webhook, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.Webhook, error)
	Create(ctx context.Context, w *ent.Webhook) (*ent.Webhook, error)
	Update(ctx context.Context, w *ent.Webhook) (*ent.Webhook, error)
	Delete(ctx context.Context, tenantID, id int64) error
	CreateDelivery(ctx context.Context, d *ent.WebhookDelivery) (*ent.WebhookDelivery, error)
	UpdateDelivery(ctx context.Context, d *ent.WebhookDelivery) (*ent.WebhookDelivery, error)
	FindDeliveryByID(ctx context.Context, tenantID, id int64) (*ent.WebhookDelivery, error)
	ListDeliveries(ctx context.Context, tenantID, webhookID int64, page, pageSize int) ([]*ent.WebhookDelivery, int, error)
}

type WebhookUsecase struct {
	repo WebhookRepo
}

func NewWebhookUsecase(repo WebhookRepo) *WebhookUsecase {
	return &WebhookUsecase{repo: repo}
}

func generateWebhookSecret() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "whsec_" + hex.EncodeToString(b), nil
}

func signWebhookPayload(secret, timestamp, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func validateWebhookURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	parsed, err := url.Parse(u)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "", errors.BadRequest("INVALID_ARGUMENT", "Webhook URL 必须是有效的 http/https 地址")
	}
	return u, nil
}

func (uc *WebhookUsecase) ListFromProto(ctx context.Context) (*v1.ListWebhooksResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.WebhookConfig, 0, len(items))
	for _, item := range items {
		res = append(res, convertWebhookToProto(item))
	}
	return &v1.ListWebhooksResponse{Items: res}, nil
}

func (uc *WebhookUsecase) CreateFromProto(ctx context.Context, req *v1.CreateWebhookRequest) (*v1.CreateWebhookResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "名称不能为空")
	}
	targetURL, err := validateWebhookURL(req.GetUrl())
	if err != nil {
		return nil, err
	}
	secret, err := generateWebhookSecret()
	if err != nil {
		return nil, err
	}
	retryMax := int(req.GetRetryMax())
	if retryMax <= 0 || retryMax > 10 {
		retryMax = 3
	}
	timeoutMs := int(req.GetTimeoutMs())
	if timeoutMs <= 0 || timeoutMs > 30000 {
		timeoutMs = 5000
	}

	created, err := uc.repo.Create(ctx, &ent.Webhook{
		TenantID:  tenantID,
		Name:      name,
		URL:       targetURL,
		Secret:    secret,
		Events:    cleanStringSlice(req.GetEvents()),
		Headers:   req.GetHeaders(),
		Status:    1,
		RetryMax:  retryMax,
		TimeoutMs: timeoutMs,
	})
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "webhook.create",
		OperationType: "CREATE",
		ResourceType:  "webhook",
		TargetType:    "webhook",
		TargetID:      strconv.FormatInt(created.ID, 10),
		TargetName:    created.Name,
	})

	return &v1.CreateWebhookResponse{
		Webhook:       convertWebhookToProto(created),
		SigningSecret: secret,
	}, nil
}

func (uc *WebhookUsecase) UpdateFromProto(ctx context.Context, req *v1.UpdateWebhookRequest) (*v1.WebhookConfig, error) {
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
	if req.GetUpdateEvents() || len(req.GetEvents()) > 0 {
		merged.Events = cleanStringSlice(req.GetEvents())
	}
	if req.GetUpdateHeaders() || len(req.GetHeaders()) > 0 {
		merged.Headers = req.GetHeaders()
	}
	if req.Status != nil && (*req.Status == 1 || *req.Status == 2) {
		merged.Status = int(*req.Status)
	}
	if req.RetryMax != nil && *req.RetryMax >= 0 && *req.RetryMax <= 10 {
		merged.RetryMax = int(*req.RetryMax)
	}
	if req.TimeoutMs != nil && *req.TimeoutMs >= 500 && *req.TimeoutMs <= 30000 {
		merged.TimeoutMs = int(*req.TimeoutMs)
	}
	updated, err := uc.repo.Update(ctx, &merged)
	if err != nil {
		return nil, err
	}
	return convertWebhookToProto(updated), nil
}

func (uc *WebhookUsecase) DeleteFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.Delete(ctx, tenantID, id)
}

func (uc *WebhookUsecase) ListDeliveriesFromProto(ctx context.Context, req *v1.ListWebhookDeliveriesRequest) (*v1.ListWebhookDeliveriesResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, total, err := uc.repo.ListDeliveries(ctx, tenantID, req.GetWebhookId(), int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}
	res := make([]*v1.WebhookDeliveryRecord, 0, len(items))
	for _, item := range items {
		res = append(res, convertWebhookDeliveryToProto(item))
	}
	return &v1.ListWebhookDeliveriesResponse{Items: res, Total: int32(total)}, nil
}

func (uc *WebhookUsecase) TestWebhookFromProto(ctx context.Context, id int64) (*v1.WebhookDeliveryRecord, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	wh, err := uc.repo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	payloadBytes, _ := json.Marshal(map[string]any{
		"event_id":   uuid.NewString(),
		"event_type": "webhook.test",
		"tenant_id":  tenantID,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"data":       map[string]any{"message": "Polaris IAM Webhook 连通性测试"},
	})
	delivery, err := uc.deliverOnce(ctx, wh, uuid.NewString(), "webhook.test", string(payloadBytes), nil)
	if err != nil {
		return nil, err
	}
	return convertWebhookDeliveryToProto(delivery), nil
}

func (uc *WebhookUsecase) ReplayDeliveryFromProto(ctx context.Context, deliveryID int64) (*v1.WebhookDeliveryRecord, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	existing, err := uc.repo.FindDeliveryByID(ctx, tenantID, deliveryID)
	if err != nil {
		return nil, err
	}
	wh, err := uc.repo.FindByID(ctx, tenantID, existing.WebhookID)
	if err != nil {
		return nil, err
	}
	updated, err := uc.deliverOnce(ctx, wh, existing.EventID, existing.EventType, existing.Payload, existing)
	if err != nil {
		return nil, err
	}
	return convertWebhookDeliveryToProto(updated), nil
}

// DispatchEvent 异步向租户下所有订阅该事件的启用 Webhook 投递事件。
func (uc *WebhookUsecase) DispatchEvent(ctx context.Context, tenantID int64, eventType string, data map[string]any) {
	if uc == nil || uc.repo == nil || tenantID <= 0 || eventType == "" {
		return
	}
	go func() {
		bgCtx := middleware.SkipTenantScope(context.Background())
		hooks, err := uc.repo.List(bgCtx, tenantID)
		if err != nil {
			return
		}
		eventID := uuid.NewString()
		payloadBytes, _ := json.Marshal(map[string]any{
			"event_id":   eventID,
			"event_type": eventType,
			"tenant_id":  tenantID,
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
			"data":       data,
		})
		for _, wh := range hooks {
			if wh.Status != 1 {
				continue
			}
			if len(wh.Events) > 0 && !slices.Contains(wh.Events, "*") && !slices.Contains(wh.Events, eventType) {
				continue
			}
			_, _ = uc.deliverOnce(bgCtx, wh, eventID, eventType, string(payloadBytes), nil)
		}
	}()
}

func (uc *WebhookUsecase) deliverOnce(ctx context.Context, wh *ent.Webhook, eventID, eventType, payload string, existing *ent.WebhookDelivery) (*ent.WebhookDelivery, error) {
	timeout := time.Duration(wh.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	client := newSafeHTTPClient(timeout)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := signWebhookPayload(wh.Secret, ts, payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, wh.URL, bytes.NewBufferString(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Polaris-Event", eventType)
	req.Header.Set("X-Polaris-Delivery", eventID)
	req.Header.Set("X-Polaris-Timestamp", ts)
	req.Header.Set("X-Polaris-Signature-256", sig)
	for k, v := range wh.Headers {
		if strings.TrimSpace(k) != "" {
			req.Header.Set(k, v)
		}
	}

	httpStatus := 0
	respBody := ""
	status := "failed"
	resp, err := client.Do(req)
	if err != nil {
		respBody = fmt.Sprintf("request error: %v", err)
	} else {
		httpStatus = resp.StatusCode
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		_ = resp.Body.Close()
		respBody = string(raw)
		if httpStatus >= 200 && httpStatus < 300 {
			status = "success"
		}
	}

	if existing != nil {
		existing.Status = status
		existing.HTTPStatus = httpStatus
		existing.ResponseBody = respBody
		existing.AttemptCount++
		return uc.repo.UpdateDelivery(ctx, existing)
	}

	return uc.repo.CreateDelivery(ctx, &ent.WebhookDelivery{
		TenantID:     wh.TenantID,
		WebhookID:    wh.ID,
		EventID:      eventID,
		EventType:    eventType,
		Payload:      payload,
		Status:       status,
		HTTPStatus:   httpStatus,
		ResponseBody: respBody,
		AttemptCount: 1,
	})
}

func convertWebhookToProto(po *ent.Webhook) *v1.WebhookConfig {
	return &v1.WebhookConfig{
		Id:        po.ID,
		TenantId:  po.TenantID,
		Name:      po.Name,
		Url:       po.URL,
		Events:    po.Events,
		Headers:   po.Headers,
		Status:    int32(po.Status),
		RetryMax:  int32(po.RetryMax),
		TimeoutMs: int32(po.TimeoutMs),
		HasSecret: po.Secret != "",
		CreatedAt: timestamppb.New(po.CreatedAt),
		UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
}

func convertWebhookDeliveryToProto(po *ent.WebhookDelivery) *v1.WebhookDeliveryRecord {
	return &v1.WebhookDeliveryRecord{
		Id:           po.ID,
		WebhookId:    po.WebhookID,
		EventId:      po.EventID,
		EventType:    po.EventType,
		Payload:      po.Payload,
		Status:       po.Status,
		HttpStatus:   int32(po.HTTPStatus),
		ResponseBody: po.ResponseBody,
		AttemptCount: int32(po.AttemptCount),
		CreatedAt:    timestamppb.New(po.CreatedAt),
		UpdatedAt:    timestamppb.New(po.UpdatedAt),
	}
}
