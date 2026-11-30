package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/observability"
	"github.com/go-kratos/kratos/v2/transport/http"
)

const externalLogNotConfigured = "外部日志未配置"

// ObservabilityService 可观测性服务
type ObservabilityService struct {
	loki *observability.LokiClient
}

// NewObservabilityService 创建可观测性服务
func NewObservabilityService() *ObservabilityService {
	enabled := strings.EqualFold(os.Getenv("CORE_LOGGING_ENABLED"), "true")
	baseURL := strings.TrimRight(os.Getenv("CORE_LOGGING_BASE_URL"), "/")
	provider := os.Getenv("CORE_LOGGING_PROVIDER")
	if provider == "" {
		provider = "loki"
	}

	var loki *observability.LokiClient
	if enabled && baseURL != "" && strings.ToLower(provider) == "loki" {
		loki = observability.NewLokiClient(
			baseURL,
			os.Getenv("CORE_LOGGING_TENANT_ID"),
			os.Getenv("CORE_LOGGING_TOKEN"),
		)
	}
	return &ObservabilityService{loki: loki}
}

// IsEnabled 是否启用外部日志
func (s *ObservabilityService) IsEnabled() bool {
	return s.loki != nil
}

// GetLabelConfig 获取日志标签配置
func (s *ObservabilityService) GetLabelConfig(kind string) string {
	labels := map[string]string{
		"audit": getenvDefault("CORE_LOGGING_LABEL_AUDIT", `job="core",type="audit"`),
		"login": getenvDefault("CORE_LOGGING_LABEL_LOGIN", `job="core",type="login"`),
		"serve": getenvDefault("CORE_LOGGING_LABEL_SERVE", `job="core"`),
	}
	return labels[kind]
}

// ListLogs 查询日志列表
func (s *ObservabilityService) ListLogs(kind string, params url.Values, pageSize int) ([]map[string]any, error) {
	if !s.IsEnabled() {
		return []map[string]any{}, nil
	}

	opts := observability.QueryOptions{
		Query:     s.GetLabelConfig(kind),
		Limit:     pageSize,
		Direction: "backward",
		StartTime: queryTime(params, "start_time", -1*time.Hour),
		EndTime:   queryTime(params, "end_time", 0),
		Filters:   params,
	}

	entries, err := s.loki.QueryRange(context.Background(), opts)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		items = append(items, normalizeLogLine(kind, entry.Timestamp, entry.Line, entry.Labels))
	}
	return items, nil
}

// LogListHandler 日志列表处理器
func (s *ObservabilityService) LogListHandler(kind string) http.HandlerFunc {
	return func(ctx http.Context) error {
		r := ctx.Request()
		w := ctx.Response()

		page := queryInt(r, "page", 1)
		pageSize := queryInt(r, "page_size", queryInt(r, "pageSize", 10))

		items, err := s.ListLogs(kind, r.URL.Query(), pageSize)
		if err != nil {
			writeJSON(w, 502, map[string]string{"message": err.Error()})
			return nil
		}

		writeJSON(w, 200, externalLogListResponse{
			List:       items,
			Total:      len(items),
			TotalCount: len(items),
			Page:       page,
		})
		return nil
	}
}

// LogDetailHandler 日志详情处理器
func (s *ObservabilityService) LogDetailHandler(kind string) http.HandlerFunc {
	return func(ctx http.Context) error {
		r := ctx.Request()
		w := ctx.Response()

		id := r.URL.Query().Get("id")

		if !s.IsEnabled() {
			writeJSON(w, 200, map[string]any{
				"id":      id,
				"message": externalLogNotConfigured,
			})
			return nil
		}

		items, err := s.ListLogs(kind, r.URL.Query(), 1)
		if err != nil {
			writeJSON(w, 502, map[string]string{"message": err.Error()})
			return nil
		}
		if len(items) == 0 {
			writeJSON(w, 200, map[string]any{"id": id})
			return nil
		}
		writeJSON(w, 200, items[0])
		return nil
	}
}

// LogExportHandler 日志导出处理器
func (s *ObservabilityService) LogExportHandler(kind string) http.HandlerFunc {
	return func(ctx http.Context) error {
		r := ctx.Request()
		w := ctx.Response()

		items := []map[string]any{}
		if s.IsEnabled() {
			result, err := s.ListLogs(kind, r.URL.Query(), 1000)
			if err != nil {
				writeJSON(w, 502, map[string]string{"message": err.Error()})
				return nil
			}
			items = result
		}

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-log.csv"`, kind))
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"id", "time", "level", "trace_id", "content"})
		for _, item := range items {
			_ = writer.Write([]string{
				fmt.Sprint(item["id"]),
				fmt.Sprint(item["createdAt"]),
				fmt.Sprint(item["levelFormat"]),
				fmt.Sprint(item["traceId"]),
				fmt.Sprint(item["content"]),
			})
		}
		writer.Flush()
		return nil
	}
}

// ConsoleStatHandler 控制台统计处理器
func (s *ObservabilityService) ConsoleStatHandler() http.HandlerFunc {
	return func(ctx http.Context) error {
		w := ctx.Response()

		message := ""
		if !s.IsEnabled() {
			message = "观测指标未配置"
		}
		writeJSON(w, 200, map[string]any{
			"userCount": 0,
			"deptCount": 0,
			"roleCount": 0,
			"menuCount": 0,
			"message":   message,
		})
		return nil
	}
}

// 辅助类型
type externalLogListResponse struct {
	List       []map[string]any `json:"list"`
	Total      int              `json:"total"`
	TotalCount int              `json:"totalCount"`
	Page       int              `json:"page"`
	Message    string           `json:"message,omitempty"`
}

// 辅助函数
func normalizeLogLine(kind string, ts int64, line string, stream map[string]string) map[string]any {
	createdAt := time.Now().Format("2006-01-02 15:04:05")
	if ts > 0 {
		createdAt = time.Unix(0, ts).Format("2006-01-02 15:04:05")
	}

	item := map[string]any{
		"id":          ts,
		"createdAt":   createdAt,
		"traceId":     stream["trace_id"],
		"levelFormat": levelToValue(stream["level"]),
		"content":     line,
		"stack":       "{}",
		"sysLogId":    int64(0),
	}

	var body map[string]any
	if json.Unmarshal([]byte(line), &body) == nil {
		for key, value := range body {
			item[snakeToLowerCamel(key)] = value
			item[key] = value
		}
	}

	switch kind {
	case "audit":
		item["reqId"] = firstString(item, "reqId", "requestId", "traceId")
		item["memberName"] = firstString(item, "memberName", "username", "user")
		item["method"] = firstString(item, "method")
		item["url"] = firstString(item, "url", "path")
		item["ip"] = firstString(item, "ip", "clientIp")
		item["errorMsg"] = firstString(item, "errorMsg", "message")
	case "login":
		item["username"] = firstString(item, "username", "user", "memberName")
		item["loginIp"] = firstString(item, "loginIp", "ip", "clientIp")
		item["loginAt"] = createdAt
		item["status"] = itemNumber(item, "status")
	case "serve":
		item["triggerNs"] = ts
		item["traceId"] = firstString(item, "traceId", "trace_id")
		item["content"] = firstString(item, "content", "message", "msg")
	}
	return item
}

func queryInt(r *http.Request, key string, fallback int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func queryTime(params url.Values, key string, offset time.Duration) time.Time {
	value := params.Get(key)
	if value != "" {
		if parsed, err := time.Parse(time.RFC3339, value); err == nil {
			return parsed
		}
		if unix, err := strconv.ParseInt(value, 10, 64); err == nil {
			return time.Unix(unix, 0)
		}
	}
	if offset == 0 {
		return time.Now()
	}
	return time.Now().Add(offset)
}

func firstString(item map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := item[key]; ok && fmt.Sprint(value) != "" {
			return fmt.Sprint(value)
		}
	}
	return ""
}

func itemNumber(item map[string]any, key string) int {
	value, ok := item[key]
	if !ok {
		return 0
	}
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		parsed, _ := strconv.Atoi(v)
		return parsed
	default:
		return 0
	}
}

func levelToValue(level string) int {
	switch strings.ToLower(level) {
	case "error", "err":
		return 4
	case "warn", "warning":
		return 3
	case "info":
		return 2
	case "debug":
		return 1
	default:
		return 0
	}
}

func snakeToLowerCamel(value string) string {
	parts := strings.Split(value, "_")
	if len(parts) == 1 {
		return value
	}
	for i := 1; i < len(parts); i++ {
		if parts[i] == "" {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

func getenvDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func writeJSON(w nethttp.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
