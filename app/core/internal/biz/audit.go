package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/infra/event"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"

	"google.golang.org/protobuf/types/known/structpb"
)

// LokiClient 定义 Loki 日志查询客户端接口
// 由 data 层实现，遵循依赖反转原则避免循环导入
type LokiClient interface {
	QueryRange(ctx context.Context, query string, start, end int64, limit int) (*LokiQueryResponse, error)
	DeleteLogs(ctx context.Context, query string, start, end int64) error
}

// LokiStream Loki 返回的单条日志流
type LokiStream struct {
	Stream map[string]string `json:"stream"` // 标签集
	Values [][]string        `json:"values"` // [timestamp_ns, json_line] 对
}

// LokiStreamsResponse Loki query_range 响应中的 streams 结果
type LokiStreamsResponse struct {
	ResultType string       `json:"resultType"` // "streams"
	Result     []LokiStream `json:"result"`
}

// LokiQueryResponse Loki query_range 完整响应
type LokiQueryResponse struct {
	Status string              `json:"status"`
	Data   LokiStreamsResponse `json:"data"`
}

// LoginAuditFilter 定义 PostgreSQL 登录审计查询条件。
type LoginAuditFilter struct {
	Page      int
	PageSize  int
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

// LoginAuditRepo 由 session_events 实现，登录日志不再依赖 Loki。
type LoginAuditRepo interface {
	ListLoginAudits(ctx context.Context, filter LoginAuditFilter) ([]*LoginAuditEntry, int, error)
	GetLoginAudit(ctx context.Context, id int64) (*LoginAuditEntry, error)
	DeleteLoginAudits(ctx context.Context, start, end time.Time) error
}

// AuditLogRecord 表示存储在 PostgreSQL audit_logs 表的访问日志或服务日志。
type AuditLogRecord struct {
	ID         int64
	TenantID   int64
	UserID     int64
	Username   string
	LogType    string
	Level      string
	Service    string
	Method     string
	URL        string
	IP         string
	StatusCode int
	TakeUpTime int64
	UserAgent  string
	TraceID    string
	Message    string
	Metadata   map[string]any
	CreatedAt  time.Time
}

// AuditLogFilter 定义 PostgreSQL 访问/服务审计日志查询条件。
type AuditLogFilter struct {
	Page       int
	PageSize   int
	LogType    string
	Keyword    string
	TraceID    string
	Method     string
	URL        string
	IP         string
	StatusCode int
	StartTime  time.Time
	EndTime    time.Time
}

// AuditLogRecorder 提供非阻塞异步写入审计日志的能力。
type AuditLogRecorder interface {
	RecordAsync(record *AuditLogRecord)
}

// AuditLogStore 定义 PostgreSQL 访问日志与服务日志的持久化查询与清理接口。
// 当未配置 Loki 时，AuditUsecase 默认使用此存储。
type AuditLogStore interface {
	AuditLogRecorder
	ListAuditLogs(ctx context.Context, filter AuditLogFilter) ([]*AuditLogRecord, int, error)
	GetAuditLog(ctx context.Context, id int64) (*AuditLogRecord, error)
	DeleteAuditLogs(ctx context.Context, logType string, start, end time.Time) error
}

// AuditUsecase 统一编排 PostgreSQL 审计日志与可选的 Loki 技术日志。
type AuditUsecase struct {
	lokiClient     LokiClient
	loginAuditRepo LoginAuditRepo
	auditLogStore  AuditLogStore
	logger         *slog.Logger
}

// NewAuditUsecase 创建审计日志 usecase
func NewAuditUsecase(lokiClient LokiClient, loginAuditRepo LoginAuditRepo, logger *slog.Logger) *AuditUsecase {
	uc := &AuditUsecase{
		lokiClient:     lokiClient,
		loginAuditRepo: loginAuditRepo,
		logger:         logger,
	}
	if store, ok := loginAuditRepo.(AuditLogStore); ok {
		uc.auditLogStore = store
	}
	return uc
}

// 日志类型常量
const (
	LogTypeServeLog  = "serve_log"
	LogTypeLoginLog  = "login_log"
	LogTypeAccessLog = "access_log"
)

var allowedLogTypes = map[string]struct{}{
	"":               {},
	LogTypeServeLog:  {},
	LogTypeLoginLog:  {},
	LogTypeAccessLog: {},
}

var allowedHTTPMethods = map[string]struct{}{
	"":        {},
	"all":     {},
	"GET":     {},
	"POST":    {},
	"PUT":     {},
	"DELETE":  {},
	"PATCH":   {},
	"HEAD":    {},
	"OPTIONS": {},
}

func validateLogType(logType string) error {
	if _, ok := allowedLogTypes[logType]; !ok {
		return errors.BadRequest("INVALID_LOG_TYPE", "不支持的日志类型")
	}
	return nil
}

func validateHTTPMethod(method string) error {
	if _, ok := allowedHTTPMethods[method]; !ok {
		return errors.BadRequest("INVALID_HTTP_METHOD", "无效的 HTTP 方法过滤参数")
	}
	return nil
}

// escapeLogQLString 对 LogQL 双引号字符串字面量进行转义，防止闭合引号注入管道表达式。
func escapeLogQLString(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case 0:
			// 丢弃 NUL 字节，避免截断或解析异常
		default:
			b.WriteByte(raw[i])
		}
	}
	return b.String()
}

// escapeLogQLRegex 将用户输入先转义为字面量正则，再按 LogQL 双引号字面量转义，
// 避免 ReDoS 与 LogQL 管道注入。
func escapeLogQLRegex(raw string) string {
	return escapeLogQLString(regexp.QuoteMeta(raw))
}

// ListAuditLogs 查询审计日志列表
//
// login_log 查询 PostgreSQL；serve_log/access_log 暂时继续查询 Loki。
func (uc *AuditUsecase) ListAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := validateLogType(req.LogType); err != nil {
		return nil, err
	}
	if req.LogType == LogTypeLoginLog {
		if !claims.IsSuper {
			ctx = middleware.WithTenantID(ctx, claims.TenantID)
		}
		return uc.listLoginAuditLogs(ctx, req)
	}
	if uc.lokiClient == nil {
		if uc.auditLogStore != nil {
			if !claims.IsSuper {
				ctx = middleware.WithTenantID(ctx, claims.TenantID)
			}
			return uc.listPostgresAuditLogs(ctx, req)
		}
		return &v1.ListAuditLogsResponse{Items: []*structpb.Struct{}, Total: 0}, nil
	}

	// 构建查询时间范围（默认最近 24 小时）
	now := time.Now()
	endTime := now.UnixNano()
	if req.EndTime > 0 {
		endTime = req.EndTime
	}
	startTime := now.Add(-24 * time.Hour).UnixNano()
	if req.StartTime > 0 {
		startTime = req.StartTime
	}

	// 分页参数
	limit := int(req.PageSize)
	if limit <= 0 {
		limit = 20
	}

	// 构建 LogQL 查询表达式（非超管强制过滤当前租户）
	tenantFilter := int64(0)
	if !claims.IsSuper {
		tenantFilter = claims.TenantID
	}
	query, err := uc.buildLogQL(req, tenantFilter)
	if err != nil {
		return nil, err
	}

	if uc.logger != nil {
		uc.logger.Debug("querying audit logs",
			slog.String("query_log_type", req.LogType),
			slog.String("query", query),
			slog.Int64("start", startTime),
			slog.Int64("end", endTime),
			slog.Int("limit", limit),
		)
	}

	// 调用 Loki query_range
	resp, err := uc.lokiClient.QueryRange(ctx, query, startTime, endTime, limit)
	if err != nil {
		if uc.logger != nil {
			uc.logger.Error("failed to query loki", "err", err)
		}
		return nil, fmt.Errorf("query audit logs: %w", err)
	}

	// 解析 Loki 结果为 Struct 列表
	items := uc.parseLokiResult(resp, req.LogType)

	return &v1.ListAuditLogsResponse{
		Items: items,
		Total: int32(len(items)),
	}, nil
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

func loginAuditStruct(entry *LoginAuditEntry) (*structpb.Struct, error) {
	status := "success"
	if entry.EventType == string(event.EventLoginFailed) {
		status = "failed"
	}
	return structpb.NewStruct(map[string]interface{}{
		"id":          strconv.FormatInt(entry.ID, 10),
		"log_type":    LogTypeLoginLog,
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

// buildLogQL 根据 log_type 和过滤参数构建 LogQL 查询表达式
// log_type 等字段通过 transform processor 合并到 body，作为 structured_metadata
// 使用 label filter（| key="value"）查询，兼容 query_range 和 delete API
func (uc *AuditUsecase) buildLogQL(req *v1.ListAuditLogsRequest, tenantID int64) (string, error) {
	if err := validateLogType(req.LogType); err != nil {
		return "", err
	}
	if req.LogType == LogTypeAccessLog {
		if err := validateHTTPMethod(req.Method); err != nil {
			return "", err
		}
	}

	// stream selector 只用 indexed resource labels（service_name）
	parts := []string{`{service_name="core"}`}

	// log_type 通过 label filter 匹配 structured_metadata
	if req.LogType != "" {
		parts = append(parts, fmt.Sprintf(`| log_type="%s"`, escapeLogQLString(req.LogType)))
	}

	// 非平台超管强制按 tenant_id 隔离
	if tenantID > 0 {
		parts = append(parts, fmt.Sprintf(`| tenant_id="%d"`, tenantID))
	}

	// 通用：traceId 过滤
	if req.TraceId != "" {
		parts = append(parts, fmt.Sprintf(`| trace_id="%s"`, escapeLogQLString(req.TraceId)))
	}

	// 通用：关键词过滤（行内容匹配）
	if req.Keyword != "" {
		parts = append(parts, fmt.Sprintf(`|~ "%s"`, escapeLogQLRegex(req.Keyword)))
	}

	// access_log 专用过滤
	if req.LogType == LogTypeAccessLog {
		if req.Method != "" && req.Method != "all" {
			parts = append(parts, fmt.Sprintf(`| method="%s"`, escapeLogQLString(req.Method)))
		}
		if req.Url != "" {
			parts = append(parts, fmt.Sprintf(`| url=~"%s"`, escapeLogQLRegex(req.Url)))
		}
		if req.Ip != "" {
			parts = append(parts, fmt.Sprintf(`| ip=~"%s"`, escapeLogQLRegex(req.Ip)))
		}
		if req.StatusCode > 0 {
			parts = append(parts, fmt.Sprintf(`| status_code="%d"`, req.StatusCode))
		}
	}

	return strings.Join(parts, " "), nil
}

// otelNoiseKeys OTel SDK / Collector 自动注入的内部字段，对前端无意义，需过滤
var otelNoiseKeys = map[string]bool{
	// OTel semconv 代码定位（两种命名形式：点号和下划线）
	"code.file.path": true, "code_file_path": true,
	"code.function.name": true, "code_function_name": true,
	"code.line.number": true, "code_line_number": true,
	// OTel 日志级别内部表示（前端用 msg + 业务 status 字段）
	"detected_level": true, "severity_number": true, "severity_text": true,
	"observed_timestamp": true, "trace_flags": true, "flags": true,
	// OTel Resource 属性（已作为 Loki 标签，body 中冗余）
	"service.id": true, "service_id": true,
	"service.name": true, "service_name": true,
	"service.version": true, "service_version": true,
	"service_instance_id": true, "service_name_extracted": true,
	"scope_name": true,
	// Span ID 在日志上下文中意义不大（trace_id 保留用于关联）
	"span_id": true,
}

// parseLokiResult 将 Loki 查询结果解析为 Struct 列表
// 过滤 OTel 噪音字段，只保留业务字段
func (uc *AuditUsecase) parseLokiResult(resp *LokiQueryResponse, logType string) []*structpb.Struct {
	var items []*structpb.Struct
	idCounter := int64(0)

	for _, stream := range resp.Data.Result {
		for _, row := range stream.Values {
			if len(row) < 2 {
				continue
			}

			timestampNS := row[0] // Unix 纳秒时间戳字符串
			jsonLine := row[1]    // JSON 日志行

			// 解析 JSON 行
			var rawFields map[string]interface{}
			if err := json.Unmarshal([]byte(jsonLine), &rawFields); err != nil {
				// 非 JSON 日志行，直接作为 content
				rawFields = map[string]interface{}{
					"content":  jsonLine,
					"log_type": logType,
				}
			}

			// 过滤 OTel 噪音字段，只保留业务字段
			fields := make(map[string]interface{}, len(rawFields))
			for k, v := range rawFields {
				if otelNoiseKeys[k] {
					continue
				}
				fields[k] = v
			}

			// 确保 log_type 字段存在
			if _, ok := fields["log_type"]; !ok {
				fields["log_type"] = logType
			}

			// 添加 id 和时间戳
			idCounter++
			fields["id"] = idCounter

			// 解析时间戳为可读格式
			if tsNS, err := strconv.ParseInt(timestampNS, 10, 64); err == nil {
				fields["trigger_ns"] = tsNS
				fields["created_at"] = time.Unix(0, tsNS).Format("2006-01-02 15:04:05")
			}

			// 转换为 protobuf Struct
			st, err := structpb.NewStruct(fields)
			if err != nil {
				uc.logger.Warn("failed to convert to struct", "err", err)
				continue
			}
			items = append(items, st)
		}
	}

	return items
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
	if req.LogType == LogTypeLoginLog {
		if uc.loginAuditRepo == nil {
			return fmt.Errorf("login audit repository not configured")
		}
		if err := uc.loginAuditRepo.DeleteLoginAudits(ctx, time.Unix(0, req.StartTime), time.Unix(0, req.EndTime)); err != nil {
			return fmt.Errorf("delete login audits: %w", err)
		}
		return nil
	}
	if uc.lokiClient == nil {
		if uc.auditLogStore != nil {
			if err := uc.auditLogStore.DeleteAuditLogs(ctx, req.LogType, time.Unix(0, req.StartTime), time.Unix(0, req.EndTime)); err != nil {
				return fmt.Errorf("delete audit logs: %w", err)
			}
			return nil
		}
		return fmt.Errorf("loki client not configured")
	}

	// 构建删除查询（label filter 兼容 delete API）
	query := fmt.Sprintf(`{service_name="core"} | log_type="%s"`, escapeLogQLString(req.LogType))

	// 调用 Loki Delete API
	if err := uc.lokiClient.DeleteLogs(ctx, query, req.StartTime, req.EndTime); err != nil {
		if uc.logger != nil {
			uc.logger.Error("failed to delete audit logs", "err", err)
		}
		return fmt.Errorf("delete audit logs: %w", err)
	}

	if uc.logger != nil {
		uc.logger.Info("audit logs deletion requested",
			slog.String("log_type", req.LogType),
			slog.Int64("start", req.StartTime),
			slog.Int64("end", req.EndTime),
		)
	}

	return nil
}

// GetAuditLog 获取单条审计日志详情。
// 登录审计按数据库 ID 查询；技术日志继续通过时间戳查询 Loki。
func (uc *AuditUsecase) GetAuditLog(ctx context.Context, req *v1.GetAuditLogRequest) (*v1.AuditLogEntry, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := validateLogType(req.LogType); err != nil {
		return nil, err
	}
	if req.LogType == LogTypeLoginLog {
		if uc.loginAuditRepo == nil {
			return nil, fmt.Errorf("login audit repository not configured")
		}
		if !claims.IsSuper {
			ctx = middleware.WithTenantID(ctx, claims.TenantID)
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
	}
	if uc.lokiClient == nil {
		if uc.auditLogStore != nil {
			if !claims.IsSuper {
				ctx = middleware.WithTenantID(ctx, claims.TenantID)
			}
			id, err := strconv.ParseInt(req.LogId, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid audit log id: %w", err)
			}
			record, err := uc.auditLogStore.GetAuditLog(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("get audit log: %w", err)
			}
			if !claims.IsSuper && record.TenantID != claims.TenantID {
				return nil, errors.Forbidden("AUDIT_FORBIDDEN", "无权查看其他租户的审计日志")
			}
			detail, err := auditLogRecordStruct(record)
			if err != nil {
				return nil, fmt.Errorf("encode audit log: %w", err)
			}
			return &v1.AuditLogEntry{Detail: detail}, nil
		}
		return nil, fmt.Errorf("loki client not configured")
	}

	// log_id 格式为 timestamp_ns（由 ListAuditLogs 中的 row_timestamp 提供）
	// 查询该时间戳前后 1 秒的日志
	tsNS, err := strconv.ParseInt(req.LogId, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid log_id format (expected unix nanosecond timestamp): %w", err)
	}

	start := tsNS - int64(time.Second)
	end := tsNS + int64(time.Second)

	query := fmt.Sprintf(`{service_name="core"} | log_type="%s"`, escapeLogQLString(req.LogType))
	if !claims.IsSuper {
		query += fmt.Sprintf(` | tenant_id="%d"`, claims.TenantID)
	}

	resp, err := uc.lokiClient.QueryRange(ctx, query, start, end, 10)
	if err != nil {
		return nil, fmt.Errorf("query audit log detail: %w", err)
	}

	items := uc.parseLokiResult(resp, req.LogType)
	if len(items) == 0 {
		return nil, fmt.Errorf("audit log not found")
	}

	// 返回第一条匹配（最接近的）
	return &v1.AuditLogEntry{
		Detail: items[0],
	}, nil
}

func (uc *AuditUsecase) listPostgresAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	if req.LogType == LogTypeAccessLog {
		if err := validateHTTPMethod(req.Method); err != nil {
			return nil, err
		}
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

	records, total, err := uc.auditLogStore.ListAuditLogs(ctx, AuditLogFilter{
		Page:       int(req.Page),
		PageSize:   int(req.PageSize),
		LogType:    req.LogType,
		Keyword:    req.Keyword,
		TraceID:    req.TraceId,
		Method:     req.Method,
		URL:        req.Url,
		IP:         req.Ip,
		StatusCode: int(req.StatusCode),
		StartTime:  startTime,
		EndTime:    endTime,
	})
	if err != nil {
		return nil, fmt.Errorf("query audit logs: %w", err)
	}

	items := make([]*structpb.Struct, 0, len(records))
	for _, rec := range records {
		st, err := auditLogRecordStruct(rec)
		if err != nil {
			return nil, fmt.Errorf("encode audit log: %w", err)
		}
		items = append(items, st)
	}
	return &v1.ListAuditLogsResponse{Items: items, Total: int32(total)}, nil
}

func auditLogRecordStruct(rec *AuditLogRecord) (*structpb.Struct, error) {
	fields := map[string]any{
		"id":           strconv.FormatInt(rec.ID, 10),
		"log_type":     rec.LogType,
		"level":        rec.Level,
		"service":      rec.Service,
		"tenant_id":    strconv.FormatInt(rec.TenantID, 10),
		"member_id":    strconv.FormatInt(rec.UserID, 10),
		"member_name":  rec.Username,
		"method":       rec.Method,
		"url":          rec.URL,
		"ip":           rec.IP,
		"status_code":  rec.StatusCode,
		"take_up_time": rec.TakeUpTime,
		"user_agent":   rec.UserAgent,
		"trace_id":     rec.TraceID,
		"msg":          rec.Message,
		"content":      rec.Message,
		"trigger_ns":   rec.CreatedAt.UnixNano(),
		"created_at":   rec.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	for k, v := range rec.Metadata {
		if _, exists := fields[k]; !exists {
			fields[k] = v
		}
	}
	return structpb.NewStruct(fields)
}
