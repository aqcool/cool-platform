package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/sessionevent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

var (
	// ErrEventNotFound 事件不存在
	ErrEventNotFound = errors.NotFound("EVENT_NOT_FOUND", "事件不存在")
)

// sessionEventRepo 会话事件仓库实现
type sessionEventRepo struct {
	data *Data
}

// NewSessionEventRepo 创建会话事件仓库
func NewSessionEventRepo(data *Data) event.EventStore {
	return &sessionEventRepo{data: data}
}

type combinedAuditRepo struct {
	*sessionEventRepo
	*adminEventStore
}

// NewLoginAuditRepo 将会话事件投影为登录/安全审计查询仓库，同时暴露 IAM 管理事件存储。
func NewLoginAuditRepo(data *Data) biz.LoginAuditRepo {
	return &combinedAuditRepo{
		sessionEventRepo: &sessionEventRepo{data: data},
		adminEventStore:  data.adminEvents,
	}
}

// Create 创建事件记录
func (r *sessionEventRepo) Create(ctx context.Context, e *event.SessionEvent) (*event.SessionEvent, error) {
	// 生成 ID
	if e.ID == 0 {
		e.ID = idgen.NextId()
	}

	// 构建创建查询
	create := r.data.db.SessionEvent.Create().
		SetID(e.ID).
		SetSessionID(e.SessionID).
		SetEventType(string(e.EventType)).
		SetUserID(e.UserID).
		SetTenantID(e.TenantID).
		SetIdentity(e.Identity).
		SetIPAddress(e.IPAddress).
		SetUserAgent(e.UserAgent).
		SetDeviceFingerprint(e.DeviceFingerprint).
		SetGeoCity(e.GeoCity).
		SetGeoCountry(e.GeoCountry).
		SetGeoLatitude(e.GeoLatitude).
		SetGeoLongitude(e.GeoLongitude).
		SetAuthMethod(string(e.AuthMethod)).
		SetRiskScore(e.RiskScore).
		SetRiskLevel(string(e.RiskLevel)).
		SetTraceID(e.TraceID).
		SetCreatedAt(time.Now())

	// 设置元数据
	if e.Metadata != nil && len(e.Metadata) > 0 {
		create.SetMetadata(e.Metadata)
	}

	// 执行创建
	po, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	// 返回创建的事件
	return convertEntToSessionEvent(po), nil
}

// CreateBatch 批量创建事件记录
func (r *sessionEventRepo) CreateBatch(ctx context.Context, events []*event.SessionEvent) error {
	if len(events) == 0 {
		return nil
	}

	// 构建批量创建
	bulk := make([]*ent.SessionEventCreate, len(events))
	for i, e := range events {
		if e.ID == 0 {
			e.ID = idgen.NextId()
		}
		bulk[i] = r.data.db.SessionEvent.Create().
			SetID(e.ID).
			SetSessionID(e.SessionID).
			SetEventType(string(e.EventType)).
			SetUserID(e.UserID).
			SetTenantID(e.TenantID).
			SetIdentity(e.Identity).
			SetIPAddress(e.IPAddress).
			SetUserAgent(e.UserAgent).
			SetDeviceFingerprint(e.DeviceFingerprint).
			SetGeoCity(e.GeoCity).
			SetGeoCountry(e.GeoCountry).
			SetGeoLatitude(e.GeoLatitude).
			SetGeoLongitude(e.GeoLongitude).
			SetAuthMethod(string(e.AuthMethod)).
			SetRiskScore(e.RiskScore).
			SetRiskLevel(string(e.RiskLevel)).
			SetTraceID(e.TraceID).
			SetCreatedAt(time.Now())
		if e.Metadata != nil && len(e.Metadata) > 0 {
			bulk[i].SetMetadata(e.Metadata)
		}
	}

	_, err := r.data.db.SessionEvent.CreateBulk(bulk...).Save(ctx)
	return err
}

var userSecurityAuditEventTypes = []string{
	string(event.EventLoginSuccess),
	string(event.EventLoginFailed),
	string(event.EventLogout),
	string(event.EventPasswordResetCodeSent),
	string(event.EventPasswordReset),
	string(event.EventPasswordChanged),
	string(event.EventContactsUpdated),
	string(event.EventOAuthBound),
	string(event.EventOAuthUnbound),
	string(event.EventMFAEnabled),
	string(event.EventMFADisabled),
	string(event.EventBackupCodesGenerated),
	string(event.EventAccountLocked),
	string(event.EventAccountUnlocked),
	string(event.EventInviteAccepted),
}

// ListLoginAudits 查询用户安全与认证事件，并应用租户隔离。
func (r *sessionEventRepo) ListLoginAudits(ctx context.Context, filter biz.LoginAuditFilter) ([]*biz.LoginAuditEntry, int, error) {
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

	query := r.data.db.SessionEvent.Query().Where(
		sessionevent.EventTypeIn(userSecurityAuditEventTypes...),
	)
	if filter.EventType != "" && filter.EventType != "all" {
		query.Where(sessionevent.EventTypeEQ(strings.TrimSpace(filter.EventType)))
	}
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(sessionevent.TenantIDEQ(tenantID))
	}
	if !filter.StartTime.IsZero() {
		query.Where(sessionevent.CreatedAtGTE(filter.StartTime))
	}
	if !filter.EndTime.IsZero() {
		query.Where(sessionevent.CreatedAtLTE(filter.EndTime))
	}
	if filter.Identity != "" {
		query.Where(sessionevent.IdentityContainsFold(filter.Identity))
	}
	if filter.IPAddress != "" {
		query.Where(sessionevent.IPAddressContains(filter.IPAddress))
	}
	if filter.TraceID != "" {
		query.Where(sessionevent.TraceIDEQ(filter.TraceID))
	}
	if filter.Keyword != "" {
		query.Where(sessionevent.Or(
			sessionevent.IdentityContainsFold(filter.Keyword),
			sessionevent.IPAddressContains(filter.Keyword),
			sessionevent.TraceIDContainsFold(filter.Keyword),
		))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := query.
		Order(ent.Desc(sessionevent.FieldCreatedAt)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	entries := make([]*biz.LoginAuditEntry, len(rows))
	for i, row := range rows {
		entries[i] = convertEntToLoginAudit(row)
	}
	return entries, total, nil
}

func (r *sessionEventRepo) GetLoginAudit(ctx context.Context, id int64) (*biz.LoginAuditEntry, error) {
	query := r.data.db.SessionEvent.Query().Where(
		sessionevent.IDEQ(id),
		sessionevent.EventTypeIn(userSecurityAuditEventTypes...),
	)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(sessionevent.TenantIDEQ(tenantID))
	}
	row, err := query.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}
	return convertEntToLoginAudit(row), nil
}

func (r *sessionEventRepo) DeleteLoginAudits(ctx context.Context, start, end time.Time) error {
	deleteQuery := r.data.db.SessionEvent.Delete().Where(
		sessionevent.EventTypeIn(userSecurityAuditEventTypes...),
		sessionevent.CreatedAtGTE(start),
		sessionevent.CreatedAtLTE(end),
	)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		deleteQuery.Where(sessionevent.TenantIDEQ(tenantID))
	}
	_, err := deleteQuery.Exec(ctx)
	return err
}

// ListBySession 根据会话ID查询事件
func (r *sessionEventRepo) ListBySession(ctx context.Context, sessionID int64, limit int) ([]*event.SessionEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	pos, err := r.data.db.SessionEvent.Query().
		Where(sessionevent.SessionIDEQ(sessionID)).
		Order(ent.Desc(sessionevent.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*event.SessionEvent, len(pos))
	for i, po := range pos {
		events[i] = convertEntToSessionEvent(po)
	}
	return events, nil
}

// ListByUser 根据用户ID查询事件
func (r *sessionEventRepo) ListByUser(ctx context.Context, userID int64, limit int, offset int) ([]*event.SessionEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	pos, err := r.data.db.SessionEvent.Query().
		Where(sessionevent.UserIDEQ(userID)).
		Order(ent.Desc(sessionevent.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*event.SessionEvent, len(pos))
	for i, po := range pos {
		events[i] = convertEntToSessionEvent(po)
	}
	return events, nil
}

// ListByTenant 根据租户ID查询事件
func (r *sessionEventRepo) ListByTenant(ctx context.Context, tenantID int64, limit int, offset int) ([]*event.SessionEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	pos, err := r.data.db.SessionEvent.Query().
		Where(sessionevent.TenantIDEQ(tenantID)).
		Order(ent.Desc(sessionevent.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*event.SessionEvent, len(pos))
	for i, po := range pos {
		events[i] = convertEntToSessionEvent(po)
	}
	return events, nil
}

// convertEntToSessionEvent 转换 ent.SessionEvent 到 event.SessionEvent
func convertEntToSessionEvent(po *ent.SessionEvent) *event.SessionEvent {
	e := &event.SessionEvent{
		ID:                po.ID,
		SessionID:         po.SessionID,
		EventType:         event.EventType(po.EventType),
		UserID:            po.UserID,
		TenantID:          po.TenantID,
		Identity:          po.Identity,
		IPAddress:         po.IPAddress,
		UserAgent:         po.UserAgent,
		DeviceFingerprint: po.DeviceFingerprint,
		GeoCity:           po.GeoCity,
		GeoCountry:        po.GeoCountry,
		GeoLatitude:       po.GeoLatitude,
		GeoLongitude:      po.GeoLongitude,
		AuthMethod:        event.AuthMethod(po.AuthMethod),
		RiskScore:         po.RiskScore,
		RiskLevel:         event.RiskLevel(po.RiskLevel),
		TraceID:           po.TraceID,
		CreatedAt:         po.CreatedAt,
	}

	// 处理元数据
	if po.Metadata != nil {
		e.Metadata = po.Metadata
	}

	return e
}

func convertEntToLoginAudit(po *ent.SessionEvent) *biz.LoginAuditEntry {
	reason := ""
	if po.Metadata != nil {
		reason, _ = po.Metadata["reason"].(string)
	}
	return &biz.LoginAuditEntry{
		ID:         po.ID,
		SessionID:  po.SessionID,
		EventType:  po.EventType,
		UserID:     po.UserID,
		TenantID:   po.TenantID,
		Identity:   po.Identity,
		IPAddress:  po.IPAddress,
		UserAgent:  po.UserAgent,
		GeoCity:    po.GeoCity,
		GeoCountry: po.GeoCountry,
		AuthMethod: po.AuthMethod,
		TraceID:    po.TraceID,
		Reason:     reason,
		CreatedAt:  po.CreatedAt,
	}
}
