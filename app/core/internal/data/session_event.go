package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/sessionevent"
	"github.com/aqcool/cool-platform/pkg/event"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

var (
	// ErrEventNotFound 事件不存在
	ErrEventNotFound = errors.NotFound("EVENT_NOT_FOUND", "event not found")
)

// sessionEventRepo 会话事件仓库实现
type sessionEventRepo struct {
	data *Data
}

// NewSessionEventRepo 创建会话事件仓库
func NewSessionEventRepo(data *Data) event.EventStore {
	return &sessionEventRepo{data: data}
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
			SetCreatedAt(time.Now())
		if e.Metadata != nil && len(e.Metadata) > 0 {
			bulk[i].SetMetadata(e.Metadata)
		}
	}

	_, err := r.data.db.SessionEvent.CreateBulk(bulk...).Save(ctx)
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
		ID:               po.ID,
		SessionID:        po.SessionID,
		EventType:        event.EventType(po.EventType),
		UserID:           po.UserID,
		TenantID:         po.TenantID,
		IPAddress:        po.IPAddress,
		UserAgent:        po.UserAgent,
		DeviceFingerprint: po.DeviceFingerprint,
		GeoCity:          po.GeoCity,
		GeoCountry:       po.GeoCountry,
		GeoLatitude:      po.GeoLatitude,
		GeoLongitude:     po.GeoLongitude,
		AuthMethod:       event.AuthMethod(po.AuthMethod),
		RiskScore:        po.RiskScore,
		RiskLevel:        event.RiskLevel(po.RiskLevel),
		CreatedAt:        po.CreatedAt,
	}

	// 处理元数据
	if po.Metadata != nil {
		e.Metadata = po.Metadata
	}

	return e
}