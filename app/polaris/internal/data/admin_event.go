package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/adminevent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	adminEventBufferSize           = 1024
	adminEventBatchSize            = 64
	adminEventFlushInterval        = 500 * time.Millisecond
	defaultAdminEventRetentionDays = 90
	adminEventCleanupInterval      = 24 * time.Hour
	actorNameCacheTTL              = 5 * time.Minute
)

type actorNameCacheEntry struct {
	name      string
	expiresAt time.Time
}

// adminEventStore 使用 PostgreSQL 持久化 IAM 管理变更事件（admin_events），
// 并通过异步批量写入队列避免阻塞业务写请求热路径。
type adminEventStore struct {
	db            *ent.Client
	logger        *slog.Logger
	retentionDays int
	ch            chan *biz.AdminEventRecord
	done          chan struct{}
	once          sync.Once

	actorMu    sync.RWMutex
	actorCache map[int64]actorNameCacheEntry
}

func resolveAdminEventRetentionDays() int {
	raw := strings.TrimSpace(os.Getenv("ADMIN_EVENT_RETENTION_DAYS"))
	if raw == "" {
		return defaultAdminEventRetentionDays
	}
	days, err := strconv.Atoi(raw)
	if err != nil || days < 0 {
		return defaultAdminEventRetentionDays
	}
	return days
}

func newAdminEventStore(db *ent.Client, logger *slog.Logger) *adminEventStore {
	s := &adminEventStore{
		db:            db,
		logger:        logger,
		retentionDays: resolveAdminEventRetentionDays(),
		ch:            make(chan *biz.AdminEventRecord, adminEventBufferSize),
		done:          make(chan struct{}),
		actorCache:    make(map[int64]actorNameCacheEntry),
	}
	go s.run()
	return s
}

func (s *adminEventStore) Close() {
	s.once.Do(func() {
		close(s.ch)
		<-s.done
	})
}

func (s *adminEventStore) RecordAsync(record *biz.AdminEventRecord) {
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
		// 队列满时丢弃，绝不反向拖慢业务接口。
	}
}

func (s *adminEventStore) run() {
	defer close(s.done)
	ticker := time.NewTicker(adminEventFlushInterval)
	defer ticker.Stop()

	var cleanupTicker *time.Ticker
	var cleanupCh <-chan time.Time
	if s.retentionDays > 0 {
		cleanupTicker = time.NewTicker(adminEventCleanupInterval)
		defer cleanupTicker.Stop()
		cleanupCh = cleanupTicker.C
	}

	batch := make([]*biz.AdminEventRecord, 0, adminEventBatchSize)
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
			if len(batch) >= adminEventBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-cleanupCh:
			s.cleanupExpired()
		}
	}
}

func (s *adminEventStore) resolveActorName(ctx context.Context, rec *biz.AdminEventRecord) string {
	if strings.TrimSpace(rec.ActorName) != "" {
		return rec.ActorName
	}
	if rec.ActorID <= 0 {
		return "系统"
	}

	now := time.Now()
	s.actorMu.RLock()
	cached, ok := s.actorCache[rec.ActorID]
	s.actorMu.RUnlock()
	if ok && now.Before(cached.expiresAt) {
		return cached.name
	}

	resolved := fmt.Sprintf("账号#%d", rec.ActorID)
	if s.db != nil {
		queryCtx, cancel := context.WithTimeout(middleware.SkipTenantScope(ctx), 2*time.Second)
		acc, err := s.db.Account.Query().
			Where(account.IDEQ(rec.ActorID)).
			Select(account.FieldUsername, account.FieldRealName).
			Only(queryCtx)
		cancel()
		if err == nil && acc != nil {
			if acc.RealName != "" && acc.RealName != acc.Username {
				resolved = fmt.Sprintf("%s (%s)", acc.RealName, acc.Username)
			} else if acc.Username != "" {
				resolved = acc.Username
			}
		}
	}

	s.actorMu.Lock()
	if len(s.actorCache) >= 4096 {
		s.actorCache = make(map[int64]actorNameCacheEntry)
	}
	s.actorCache[rec.ActorID] = actorNameCacheEntry{
		name:      resolved,
		expiresAt: now.Add(actorNameCacheTTL),
	}
	s.actorMu.Unlock()
	return resolved
}

func (s *adminEventStore) writeBatch(records []*biz.AdminEventRecord) {
	if s.db == nil || len(records) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(middleware.SkipTenantScope(context.Background()), 5*time.Second)
	defer cancel()

	bulk := make([]*ent.AdminEventCreate, 0, len(records))
	for _, rec := range records {
		actorName := s.resolveActorName(ctx, rec)
		targets := make([]map[string]string, 0, len(rec.Targets))
		for _, t := range rec.Targets {
			targets = append(targets, map[string]string{
				"type": t.Type,
				"id":   t.ID,
				"name": t.Name,
			})
		}

		create := s.db.AdminEvent.Create().
			SetID(rec.ID).
			SetTenantID(rec.TenantID).
			SetEventType(truncateStr(rec.EventType, 64)).
			SetOperationType(truncateStr(rec.OperationType, 16)).
			SetResourceType(truncateStr(rec.ResourceType, 32)).
			SetActorID(rec.ActorID).
			SetActorType(truncateStr(rec.ActorType, 24)).
			SetActorName(truncateStr(actorName, 128)).
			SetTargetType(truncateStr(rec.TargetType, 32)).
			SetTargetID(truncateStr(rec.TargetID, 64)).
			SetTargetName(truncateStr(rec.TargetName, 256)).
			SetTargetRefs(rec.TargetRefs).
			SetOutcome(truncateStr(rec.Outcome, 16)).
			SetSummary(truncateStr(rec.Summary, 512)).
			SetIPAddress(truncateStr(rec.IPAddress, 64)).
			SetUserAgent(truncateStr(rec.UserAgent, 512)).
			SetTraceID(truncateStr(rec.TraceID, 64)).
			SetCreatedAt(rec.CreatedAt)
		if len(targets) > 0 {
			create.SetTargets(targets)
		}
		if len(rec.Representation) > 0 {
			create.SetRepresentation(rec.Representation)
		}
		bulk = append(bulk, create)
	}

	if _, err := s.db.AdminEvent.CreateBulk(bulk...).Save(ctx); err != nil && s.logger != nil {
		s.logger.Warn("failed to persist admin events batch", "count", len(bulk), "err", err)
	}
}

func (s *adminEventStore) cleanupExpired() {
	if s.db == nil || s.retentionDays <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(middleware.SkipTenantScope(context.Background()), 30*time.Second)
	defer cancel()

	cutoff := time.Now().AddDate(0, 0, -s.retentionDays)
	deleted, err := s.db.AdminEvent.Delete().Where(adminevent.CreatedAtLT(cutoff)).Exec(ctx)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("failed to cleanup expired admin events", "retention_days", s.retentionDays, "err", err)
		}
		return
	}
	if deleted > 0 && s.logger != nil {
		s.logger.Info("cleaned up expired admin events", "deleted", deleted, "retention_days", s.retentionDays)
	}
}

func (s *adminEventStore) ListAdminEvents(ctx context.Context, filter biz.AdminEventFilter) ([]*biz.AdminEventRecord, int, error) {
	if s == nil || s.db == nil {
		return []*biz.AdminEventRecord{}, 0, nil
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

	query := s.db.AdminEvent.Query()
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query = query.Where(adminevent.TenantIDEQ(tenantID))
	}
	if filter.ActorID > 0 {
		query = query.Where(adminevent.ActorIDEQ(filter.ActorID))
	}
	if filter.ResourceType != "" && filter.ResourceType != "all" {
		query = query.Where(adminevent.ResourceTypeEqualFold(strings.TrimSpace(filter.ResourceType)))
	}
	if filter.OperationType != "" && filter.OperationType != "all" {
		query = query.Where(adminevent.OperationTypeEqualFold(strings.TrimSpace(filter.OperationType)))
	}
	if filter.EventType != "" && filter.EventType != "all" {
		query = query.Where(adminevent.EventTypeEQ(strings.TrimSpace(filter.EventType)))
	}
	if filter.Outcome != "" && filter.Outcome != "all" {
		query = query.Where(adminevent.OutcomeEQ(strings.TrimSpace(filter.Outcome)))
	}
	if filter.TargetType != "" && filter.TargetID != "" {
		ref := "|" + strings.ToLower(strings.TrimSpace(filter.TargetType)) + ":" + strings.TrimSpace(filter.TargetID) + "|"
		query = query.Where(adminevent.TargetRefsContains(ref))
	} else if filter.TargetType != "" {
		query = query.Where(adminevent.TargetTypeEqualFold(strings.TrimSpace(filter.TargetType)))
	}
	if filter.IPAddress != "" {
		query = query.Where(adminevent.IPAddressContains(filter.IPAddress))
	}
	if filter.TraceID != "" {
		query = query.Where(adminevent.TraceIDEQ(filter.TraceID))
	}
	if !filter.StartTime.IsZero() {
		query = query.Where(adminevent.CreatedAtGTE(filter.StartTime))
	}
	if !filter.EndTime.IsZero() {
		query = query.Where(adminevent.CreatedAtLTE(filter.EndTime))
	}
	if kw := strings.TrimSpace(filter.Keyword); kw != "" {
		query = query.Where(adminevent.Or(
			adminevent.SummaryContainsFold(kw),
			adminevent.ActorNameContainsFold(kw),
			adminevent.TargetNameContainsFold(kw),
			adminevent.EventTypeContainsFold(kw),
			adminevent.IPAddressContains(kw),
			adminevent.TraceIDContainsFold(kw),
		))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := query.
		Order(ent.Desc(adminevent.FieldCreatedAt), ent.Desc(adminevent.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	records := make([]*biz.AdminEventRecord, len(rows))
	for i, row := range rows {
		records[i] = convertEntToAdminEvent(row)
	}
	return records, total, nil
}

func (s *adminEventStore) GetAdminEvent(ctx context.Context, id int64) (*biz.AdminEventRecord, error) {
	if s == nil || s.db == nil {
		return nil, errors.NotFound("ADMIN_EVENT_NOT_FOUND", "审计事件不存在")
	}
	query := s.db.AdminEvent.Query().Where(adminevent.IDEQ(id))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query = query.Where(adminevent.TenantIDEQ(tenantID))
	}
	row, err := query.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, errors.NotFound("ADMIN_EVENT_NOT_FOUND", "审计事件不存在")
	}
	if err != nil {
		return nil, err
	}
	return convertEntToAdminEvent(row), nil
}

func (s *adminEventStore) DeleteAdminEvents(ctx context.Context, start, end time.Time) error {
	if s == nil || s.db == nil {
		return nil
	}
	deleteQuery := s.db.AdminEvent.Delete().Where(
		adminevent.CreatedAtGTE(start),
		adminevent.CreatedAtLTE(end),
	)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		deleteQuery = deleteQuery.Where(adminevent.TenantIDEQ(tenantID))
	}
	_, err := deleteQuery.Exec(ctx)
	return err
}

func convertEntToAdminEvent(po *ent.AdminEvent) *biz.AdminEventRecord {
	targets := make([]biz.AuditTarget, 0, len(po.Targets))
	for _, raw := range po.Targets {
		targets = append(targets, biz.AuditTarget{
			Type: raw["type"],
			ID:   raw["id"],
			Name: raw["name"],
		})
	}
	return &biz.AdminEventRecord{
		ID:             po.ID,
		TenantID:       po.TenantID,
		EventType:      po.EventType,
		OperationType:  po.OperationType,
		ResourceType:   po.ResourceType,
		ActorID:        po.ActorID,
		ActorType:      po.ActorType,
		ActorName:      po.ActorName,
		TargetType:     po.TargetType,
		TargetID:       po.TargetID,
		TargetName:     po.TargetName,
		Targets:        targets,
		TargetRefs:     po.TargetRefs,
		Outcome:        po.Outcome,
		Summary:        po.Summary,
		Representation: po.Representation,
		IPAddress:      po.IPAddress,
		UserAgent:      po.UserAgent,
		TraceID:        po.TraceID,
		CreatedAt:      po.CreatedAt,
	}
}

func truncateStr(val string, maxLen int) string {
	if maxLen <= 0 || len(val) <= maxLen {
		return val
	}
	runes := []rune(val)
	if len(runes) <= maxLen {
		return val
	}
	return string(runes[:maxLen])
}
