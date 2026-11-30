package data

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/auditlog"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	auditLogBufferSize           = 1024
	auditLogBatchSize            = 64
	auditLogFlushInterval        = 500 * time.Millisecond
	defaultAuditLogRetentionDays = 30
	auditLogCleanupInterval      = 24 * time.Hour
)

// auditLogStore 使用 PostgreSQL 持久化 access_log / serve_log，
// 并通过异步批量写入队列避免阻塞业务请求热路径。
type auditLogStore struct {
	db            *ent.Client
	logger        *slog.Logger
	retentionDays int
	ch            chan *biz.AuditLogRecord
	done          chan struct{}
	once          sync.Once
}

func resolveAuditLogRetentionDays() int {
	raw := strings.TrimSpace(os.Getenv("AUDIT_LOG_RETENTION_DAYS"))
	if raw == "" {
		return defaultAuditLogRetentionDays
	}
	days, err := strconv.Atoi(raw)
	if err != nil || days < 0 {
		return defaultAuditLogRetentionDays
	}
	return days
}

func newAuditLogStore(db *ent.Client, logger *slog.Logger) *auditLogStore {
	s := &auditLogStore{
		db:            db,
		logger:        logger,
		retentionDays: resolveAuditLogRetentionDays(),
		ch:            make(chan *biz.AuditLogRecord, auditLogBufferSize),
		done:          make(chan struct{}),
	}
	go s.run()
	return s
}

func (s *auditLogStore) Close() {
	s.once.Do(func() {
		close(s.ch)
		<-s.done
	})
}

func (s *auditLogStore) RecordAsync(record *biz.AuditLogRecord) {
	if s == nil || record == nil {
		return
	}
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}
	if record.ID == 0 {
		record.ID = idgen.NextId()
	}
	select {
	case s.ch <- record:
	default:
		// 缓冲队列满时丢弃，绝不反向拖慢业务接口。
	}
}

func (s *auditLogStore) run() {
	defer close(s.done)
	ticker := time.NewTicker(auditLogFlushInterval)
	defer ticker.Stop()

	var cleanupTicker *time.Ticker
	var cleanupCh <-chan time.Time
	if s.retentionDays > 0 {
		cleanupTicker = time.NewTicker(auditLogCleanupInterval)
		defer cleanupTicker.Stop()
		cleanupCh = cleanupTicker.C
	}

	batch := make([]*biz.AuditLogRecord, 0, auditLogBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		s.writeBatch(batch)
		batch = batch[:0]
	}

	for {
		select {
		case rec, ok := <-s.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, rec)
			if len(batch) >= auditLogBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-cleanupCh:
			s.cleanupExpired()
		}
	}
}

func (s *auditLogStore) cleanupExpired() {
	if s.db == nil || s.retentionDays <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cutoff := time.Now().AddDate(0, 0, -s.retentionDays)
	deleted, err := s.db.AuditLog.Delete().Where(auditlog.CreatedAtLT(cutoff)).Exec(ctx)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("failed to cleanup expired audit logs", "retention_days", s.retentionDays, "err", err)
		}
		return
	}
	if deleted > 0 && s.logger != nil {
		s.logger.Info("cleaned up expired audit logs", "deleted", deleted, "retention_days", s.retentionDays)
	}
}

func (s *auditLogStore) writeBatch(records []*biz.AuditLogRecord) {
	if s.db == nil || len(records) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	bulk := make([]*ent.AuditLogCreate, 0, len(records))
	for _, rec := range records {
		create := s.db.AuditLog.Create().
			SetID(rec.ID).
			SetTenantID(rec.TenantID).
			SetUserID(rec.UserID).
			SetUsername(truncateString(rec.Username, 128)).
			SetLogType(rec.LogType).
			SetLevel(defaultString(rec.Level, "INFO")).
			SetService(defaultString(rec.Service, "core")).
			SetMethod(rec.Method).
			SetURL(truncateString(rec.URL, 512)).
			SetIP(truncateString(rec.IP, 64)).
			SetStatusCode(rec.StatusCode).
			SetTakeUpTime(rec.TakeUpTime).
			SetUserAgent(truncateString(rec.UserAgent, 512)).
			SetTraceID(truncateString(rec.TraceID, 64)).
			SetMessage(rec.Message).
			SetCreatedAt(rec.CreatedAt)
		if len(rec.Metadata) > 0 {
			create.SetMetadata(rec.Metadata)
		}
		bulk = append(bulk, create)
	}
	if _, err := s.db.AuditLog.CreateBulk(bulk...).Save(ctx); err != nil && s.logger != nil {
		s.logger.Warn("failed to flush audit logs batch", "count", len(records), "err", err)
	}
}

func (s *auditLogStore) ListAuditLogs(ctx context.Context, filter biz.AuditLogFilter) ([]*biz.AuditLogRecord, int, error) {
	q := s.db.AuditLog.Query()
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(auditlog.TenantIDEQ(tenantID))
	}
	if filter.LogType != "" {
		q = q.Where(auditlog.LogTypeEQ(filter.LogType))
	}
	if !filter.StartTime.IsZero() {
		q = q.Where(auditlog.CreatedAtGTE(filter.StartTime))
	}
	if !filter.EndTime.IsZero() {
		q = q.Where(auditlog.CreatedAtLTE(filter.EndTime))
	}
	if filter.TraceID != "" {
		q = q.Where(auditlog.TraceIDEQ(filter.TraceID))
	}
	if filter.Method != "" && !strings.EqualFold(filter.Method, "all") {
		q = q.Where(auditlog.MethodEQ(strings.ToUpper(filter.Method)))
	}
	if filter.URL != "" {
		q = q.Where(auditlog.URLContains(filter.URL))
	}
	if filter.IP != "" {
		q = q.Where(auditlog.IPContains(filter.IP))
	}
	if filter.StatusCode > 0 {
		q = q.Where(auditlog.StatusCodeEQ(filter.StatusCode))
	}
	if filter.Keyword != "" {
		q = q.Where(
			auditlog.Or(
				auditlog.MessageContains(filter.Keyword),
				auditlog.URLContains(filter.Keyword),
				auditlog.UsernameContains(filter.Keyword),
				auditlog.IPContains(filter.Keyword),
				auditlog.TraceIDContains(filter.Keyword),
			),
		)
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}

	rows, err := q.Order(ent.Desc(auditlog.FieldCreatedAt), ent.Desc(auditlog.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	records := make([]*biz.AuditLogRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, convertEntToAuditLogRecord(row))
	}
	return records, total, nil
}

func (s *auditLogStore) GetAuditLog(ctx context.Context, id int64) (*biz.AuditLogRecord, error) {
	q := s.db.AuditLog.Query().Where(auditlog.IDEQ(id))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(auditlog.TenantIDEQ(tenantID))
	}
	row, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("AUDIT_LOG_NOT_FOUND", "审计日志不存在")
		}
		return nil, err
	}
	return convertEntToAuditLogRecord(row), nil
}

func (s *auditLogStore) DeleteAuditLogs(ctx context.Context, logType string, start, end time.Time) error {
	q := s.db.AuditLog.Delete()
	if logType != "" {
		q = q.Where(auditlog.LogTypeEQ(logType))
	}
	if !start.IsZero() {
		q = q.Where(auditlog.CreatedAtGTE(start))
	}
	if !end.IsZero() {
		q = q.Where(auditlog.CreatedAtLTE(end))
	}
	_, err := q.Exec(ctx)
	return err
}

func convertEntToAuditLogRecord(row *ent.AuditLog) *biz.AuditLogRecord {
	return &biz.AuditLogRecord{
		ID:         row.ID,
		TenantID:   row.TenantID,
		UserID:     row.UserID,
		Username:   row.Username,
		LogType:    row.LogType,
		Level:      row.Level,
		Service:    row.Service,
		Method:     row.Method,
		URL:        row.URL,
		IP:         row.IP,
		StatusCode: row.StatusCode,
		TakeUpTime: row.TakeUpTime,
		UserAgent:  row.UserAgent,
		TraceID:    row.TraceID,
		Message:    row.Message,
		Metadata:   row.Metadata,
		CreatedAt:  row.CreatedAt,
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func defaultString(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// NewAuditLogRecorder 提供异步审计日志写入器供 HTTP 中间件记录 access_log / serve_log。
func NewAuditLogRecorder(data *Data) biz.AuditLogRecorder {
	return data.auditLog
}

// combinedAuditRepo 聚合 PostgreSQL 登录审计（session_events）与通用审计日志（audit_logs），
// 保持 NewAuditUsecase 构造签名兼容。
type combinedAuditRepo struct {
	*sessionEventRepo
	*auditLogStore
}
