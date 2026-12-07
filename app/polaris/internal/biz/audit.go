package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"

	"google.golang.org/protobuf/types/known/structpb"
)

// LoginAuditFilter 定义 PostgreSQL 用户安全事件查询条件。
type LoginAuditFilter struct {
	Page      int
	PageSize  int
	EventType string
	Keyword   string
	TraceID   string
	Identity  string
	IPAddress string
	StartTime time.Time
	EndTime   time.Time
}

// LoginAuditEntry 是 session_events 面向登录日志查询的稳定投影。
type LoginAuditEntry struct {
	ID         int64
	SessionID  int64
	EventType  string
	UserID     int64
	TenantID   int64
	Identity   string
	IPAddress  string
	UserAgent  string
	GeoCity    string
	GeoCountry string
	AuthMethod string
	TraceID    string
	Reason     string
	CreatedAt  time.Time
}

// LoginAuditRepo 由 session_events 实现，用户安全事件直接存储在 PostgreSQL。
type LoginAuditRepo interface {
	ListLoginAudits(ctx context.Context, filter LoginAuditFilter) ([]*LoginAuditEntry, int, error)
	GetLoginAudit(ctx context.Context, id int64) (*LoginAuditEntry, error)
	DeleteLoginAudits(ctx context.Context, start, end time.Time) error
}

// AuditUsecase 统一编排 PostgreSQL IAM 双流审计事件（admin_event 与 login_log）。
type AuditUsecase struct {
	loginAuditRepo  LoginAuditRepo
	adminEventStore AdminEventStore
	logger          *slog.Logger
}

// NewAuditUsecase 创建审计日志 usecase
func NewAuditUsecase(loginAuditRepo LoginAuditRepo, logger *slog.Logger) *AuditUsecase {
	uc := &AuditUsecase{
		loginAuditRepo: loginAuditRepo,
		logger:         logger,
	}
	if store, ok := loginAuditRepo.(AdminEventStore); ok {
		uc.adminEventStore = store
	}
	return uc
}

// 日志类型常量
const (
	LogTypeAdminEvent = "admin_event"
	LogTypeLoginLog   = "login_log"
)

var allowedLogTypes = map[string]struct{}{
	LogTypeAdminEvent: {},
	LogTypeLoginLog:   {},
}

func validateLogType(logType string) error {
	if _, ok := allowedLogTypes[logType]; !ok {
		return errors.BadRequest("INVALID_LOG_TYPE", "不支持的日志类型，仅支持 admin_event 或 login_log")
	}
	return nil
}

// ListAuditLogs 查询 IAM 审计事件列表（admin_event 与 login_log 均从 PostgreSQL 查询）。
func (uc *AuditUsecase) ListAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := validateLogType(req.LogType); err != nil {
		return nil, err
	}
	if !claims.IsSuper {
		ctx = middleware.WithTenantID(ctx, claims.TenantID)
	}
	switch req.LogType {
	case LogTypeAdminEvent:
		return uc.listAdminEvents(ctx, req)
	case LogTypeLoginLog:
		return uc.listLoginAuditLogs(ctx, req)
	default:
		return nil, errors.BadRequest("INVALID_LOG_TYPE", "不支持的日志类型，仅支持 admin_event 或 login_log")
	}
}

func (uc *AuditUsecase) listLoginAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	if uc.loginAuditRepo == nil {
		return nil, fmt.Errorf("login audit repository not configured")
	}

	now := time.Now()
	startTime := now.Add(-24 * time.Hour)
	endTime := now
	if req.StartTime > 0 {
		startTime = time.Unix(0, req.StartTime)
	}
	if req.EndTime > 0 {
		endTime = time.Unix(0, req.EndTime)
	}

	entries, total, err := uc.loginAuditRepo.ListLoginAudits(ctx, LoginAuditFilter{
		Page:      int(req.Page),
		PageSize:  int(req.PageSize),
		EventType: req.EventType,
		Keyword:   req.Keyword,
		TraceID:   req.TraceId,
		Identity:  req.Username,
		IPAddress: req.Ip,
		StartTime: startTime,
		EndTime:   endTime,
	})
	if err != nil {
		return nil, fmt.Errorf("query login audits: %w", err)
	}

	items := make([]*structpb.Struct, 0, len(entries))
	for _, entry := range entries {
		item, err := loginAuditStruct(entry)
		if err != nil {
			return nil, fmt.Errorf("encode login audit: %w", err)
		}
		items = append(items, item)
	}

	return &v1.ListAuditLogsResponse{Items: items, Total: int32(total)}, nil
}

var userSecurityEventLabels = map[string]string{
	string(event.EventLoginSuccess):          "用户登录",
	string(event.EventLoginFailed):           "登录失败",
	string(event.EventLogout):                "退出登录",
	string(event.EventPasswordResetCodeSent): "发送重置密码验证码",
	string(event.EventPasswordReset):         "重置密码",
	string(event.EventPasswordChanged):       "修改密码",
	string(event.EventContactsUpdated):       "修改绑定手机/邮箱",
	string(event.EventOAuthBound):            "绑定第三方账号",
	string(event.EventOAuthUnbound):          "解绑第三方账号",
	string(event.EventMFAEnabled):            "启用多因素认证",
	string(event.EventMFADisabled):           "停用多因素认证",
	string(event.EventBackupCodesGenerated):  "生成 MFA 备用码",
	string(event.EventAccountLocked):         "账号触发锁定",
	string(event.EventAccountUnlocked):       "账号解除锁定",
	string(event.EventInviteAccepted):        "接受邀请激活账号",
}

func loginAuditStruct(entry *LoginAuditEntry) (*structpb.Struct, error) {
	status := "success"
	if entry.EventType == string(event.EventLoginFailed) || entry.EventType == string(event.EventAccountLocked) {
		status = "failed"
	}
	label := userSecurityEventLabels[entry.EventType]
	if label == "" {
		label = entry.EventType
	}
	return structpb.NewStruct(map[string]interface{}{
		"id":          strconv.FormatInt(entry.ID, 10),
		"log_type":    LogTypeLoginLog,
		"event_type":  entry.EventType,
		"event_label": label,
		"username":    entry.Identity,
		"login_ip":    entry.IPAddress,
		"user_agent":  entry.UserAgent,
		"geo_city":    entry.GeoCity,
		"geo_country": entry.GeoCountry,
		"status":      status,
		"reason":      entry.Reason,
		"user_id":     strconv.FormatInt(entry.UserID, 10),
		"tenant_id":   strconv.FormatInt(entry.TenantID, 10),
		"session_id":  strconv.FormatInt(entry.SessionID, 10),
		"auth_method": entry.AuthMethod,
		"trace_id":    entry.TraceID,
		"trigger_ns":  strconv.FormatInt(entry.CreatedAt.UnixNano(), 10),
		"created_at":  entry.CreatedAt.Format("2006-01-02 15:04:05"),
	})
}

// DeleteAuditLogs 删除审计日志
func (uc *AuditUsecase) DeleteAuditLogs(ctx context.Context, req *v1.DeleteAuditLogsRequest) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if !claims.IsSuper {
		return errors.Forbidden("AUDIT_DELETE_FORBIDDEN", "仅平台超级用户可删除审计日志")
	}
	if err := validateLogType(req.LogType); err != nil {
		return err
	}
	switch req.LogType {
	case LogTypeAdminEvent:
		if uc.adminEventStore == nil {
			return fmt.Errorf("admin event repository not configured")
		}
		if err := uc.adminEventStore.DeleteAdminEvents(ctx, time.Unix(0, req.StartTime), time.Unix(0, req.EndTime)); err != nil {
			return fmt.Errorf("delete admin events: %w", err)
		}
		return nil
	case LogTypeLoginLog:
		if uc.loginAuditRepo == nil {
			return fmt.Errorf("login audit repository not configured")
		}
		if err := uc.loginAuditRepo.DeleteLoginAudits(ctx, time.Unix(0, req.StartTime), time.Unix(0, req.EndTime)); err != nil {
			return fmt.Errorf("delete login audits: %w", err)
		}
		return nil
	default:
		return errors.BadRequest("INVALID_LOG_TYPE", "不支持的日志类型，仅支持 admin_event 或 login_log")
	}
}

// GetAuditLog 获取单条审计日志详情（按 PostgreSQL 记录 ID 查询）。
func (uc *AuditUsecase) GetAuditLog(ctx context.Context, req *v1.GetAuditLogRequest) (*v1.AuditLogEntry, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := validateLogType(req.LogType); err != nil {
		return nil, err
	}
	if !claims.IsSuper {
		ctx = middleware.WithTenantID(ctx, claims.TenantID)
	}
	switch req.LogType {
	case LogTypeAdminEvent:
		if uc.adminEventStore == nil {
			return nil, fmt.Errorf("admin event repository not configured")
		}
		id, err := strconv.ParseInt(req.LogId, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid admin event id: %w", err)
		}
		record, err := uc.adminEventStore.GetAdminEvent(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("get admin event: %w", err)
		}
		if !claims.IsSuper && record.TenantID != claims.TenantID {
			return nil, errors.Forbidden("AUDIT_FORBIDDEN", "无权查看其他租户的审计日志")
		}
		detail, err := adminEventStruct(record)
		if err != nil {
			return nil, fmt.Errorf("encode admin event: %w", err)
		}
		return &v1.AuditLogEntry{Detail: detail}, nil
	case LogTypeLoginLog:
		if uc.loginAuditRepo == nil {
			return nil, fmt.Errorf("login audit repository not configured")
		}
		id, err := strconv.ParseInt(req.LogId, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid login audit id: %w", err)
		}
		entry, err := uc.loginAuditRepo.GetLoginAudit(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("get login audit: %w", err)
		}
		if !claims.IsSuper && entry.TenantID != claims.TenantID {
			return nil, errors.Forbidden("AUDIT_FORBIDDEN", "无权查看其他租户的审计日志")
		}
		detail, err := loginAuditStruct(entry)
		if err != nil {
			return nil, fmt.Errorf("encode login audit: %w", err)
		}
		return &v1.AuditLogEntry{Detail: detail}, nil
	default:
		return nil, errors.BadRequest("INVALID_LOG_TYPE", "不支持的日志类型，仅支持 admin_event 或 login_log")
	}
}

func (uc *AuditUsecase) listAdminEvents(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	if uc.adminEventStore == nil {
		return nil, fmt.Errorf("admin event repository not configured")
	}

	var startTime, endTime time.Time
	if req.StartTime > 0 {
		startTime = time.Unix(0, req.StartTime)
	}
	if req.EndTime > 0 {
		endTime = time.Unix(0, req.EndTime)
	}

	records, total, err := uc.adminEventStore.ListAdminEvents(ctx, AdminEventFilter{
		Page:          int(req.Page),
		PageSize:      int(req.PageSize),
		ActorID:       req.UserId,
		ResourceType:  req.ResourceType,
		OperationType: req.OperationType,
		EventType:     req.EventType,
		TargetType:    req.TargetType,
		TargetID:      req.TargetId,
		Outcome:       req.Outcome,
		IPAddress:     req.Ip,
		TraceID:       req.TraceId,
		Keyword:       req.Keyword,
		StartTime:     startTime,
		EndTime:       endTime,
	})
	if err != nil {
		return nil, fmt.Errorf("query admin events: %w", err)
	}

	items := make([]*structpb.Struct, 0, len(records))
	for _, rec := range records {
		st, err := adminEventStruct(rec)
		if err != nil {
			return nil, fmt.Errorf("encode admin event: %w", err)
		}
		items = append(items, st)
	}
	return &v1.ListAuditLogsResponse{Items: items, Total: int32(total)}, nil
}

func adminEventStruct(rec *AdminEventRecord) (*structpb.Struct, error) {
	targets := make([]any, 0, len(rec.Targets))
	for _, t := range rec.Targets {
		targets = append(targets, map[string]any{
			"type": t.Type,
			"id":   t.ID,
			"name": t.Name,
		})
	}
	fields := map[string]any{
		"id":             strconv.FormatInt(rec.ID, 10),
		"log_type":       LogTypeAdminEvent,
		"tenant_id":      strconv.FormatInt(rec.TenantID, 10),
		"event_type":     rec.EventType,
		"operation_type": rec.OperationType,
		"resource_type":  rec.ResourceType,
		"actor_id":       strconv.FormatInt(rec.ActorID, 10),
		"actor_type":     rec.ActorType,
		"actor_name":     rec.ActorName,
		"target_type":    rec.TargetType,
		"target_id":      rec.TargetID,
		"target_name":    rec.TargetName,
		"targets":        targets,
		"outcome":        rec.Outcome,
		"summary":        rec.Summary,
		"ip":             rec.IPAddress,
		"user_agent":     rec.UserAgent,
		"trace_id":       rec.TraceID,
		"trigger_ns":     strconv.FormatInt(rec.CreatedAt.UnixNano(), 10),
		"created_at":     rec.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if len(rec.Representation) > 0 {
		if rawBytes, mErr := json.Marshal(rec.Representation); mErr == nil {
			var normalized map[string]any
			if uErr := json.Unmarshal(rawBytes, &normalized); uErr == nil {
				fields["representation"] = normalized
			} else {
				fields["representation"] = rec.Representation
			}
		} else {
			fields["representation"] = rec.Representation
		}
	}
	return structpb.NewStruct(fields)
}
