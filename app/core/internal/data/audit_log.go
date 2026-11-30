package data

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/auditlog"
	pkgauditlog "github.com/aqcool/cool-platform/app/core/internal/infra/auditlog"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// auditLogRepoImpl 审计日志仓库实现
type auditLogRepoImpl struct {
	data   *Data
	logger *log.Helper
}

// NewAuditLogRepo 创建审计日志仓库（返回 biz 接口）
func NewAuditLogRepo(data *Data, logger log.Logger) biz.AuditLogRepo {
	return &auditLogRepoImpl{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建审计日志
func (r *auditLogRepoImpl) Create(ctx context.Context, l *pkgauditlog.Log) (*pkgauditlog.Log, error) {
	detailsJSON, _ := json.Marshal(l.Details)
	oldValuesJSON, _ := json.Marshal(l.OldValues)
	newValuesJSON, _ := json.Marshal(l.NewValues)

	now := time.Now()
	create := r.data.db.AuditLog.Create().
		SetID(idgen.NextId()).
		SetTenantID(l.TenantID).
		SetAction(string(l.Action)).
		SetResourceType(string(l.ResourceType)).
		SetStatus(string(l.Status)).
		SetIPAddress(l.IPAddress).
		SetUserAgent(l.UserAgent).
		SetRequestID(l.RequestID).
		SetErrorMessage(l.ErrorMessage).
		SetCreatedAt(now)

	if l.UserID > 0 {
		create.SetUserID(l.UserID)
	}
	if l.ResourceID > 0 {
		create.SetResourceID(l.ResourceID)
	}
	if l.ResourceName != "" {
		create.SetResourceName(l.ResourceName)
	}
	if l.Details != nil {
		create.SetDetails(string(detailsJSON))
	}
	if l.OldValues != nil {
		create.SetOldValues(string(oldValuesJSON))
	}
	if l.NewValues != nil {
		create.SetNewValues(string(newValuesJSON))
	}

	created, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	return entAuditLogToModel(created), nil
}

// List 列出审计日志
func (r *auditLogRepoImpl) List(ctx context.Context, tenantID, userID int64, action string, resourceType string, limit, offset int) ([]*pkgauditlog.Log, int, error) {
	query := r.data.db.AuditLog.Query()

	if tenantID > 0 {
		query.Where(auditlog.TenantIDEQ(tenantID))
	}
	if userID > 0 {
		query.Where(auditlog.UserIDEQ(userID))
	}
	if action != "" {
		query.Where(auditlog.ActionEQ(action))
	}
	if resourceType != "" {
		query.Where(auditlog.ResourceTypeEQ(resourceType))
	}

	// 获取总数
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	query.Order(ent.Desc(auditlog.FieldCreatedAt))
	if limit > 0 {
		query.Limit(limit)
	}
	if offset > 0 {
		query.Offset(offset)
	}

	records, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return entAuditLogsToModels(records), total, nil
}

// DeleteOlderThan 删除旧日志
func (r *auditLogRepoImpl) DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error) {
	return r.data.db.AuditLog.Delete().
		Where(auditlog.CreatedAtLT(olderThan)).
		Exec(ctx)
}

// entAuditLogToModel 转换 AuditLog 到模型
func entAuditLogToModel(record *ent.AuditLog) *pkgauditlog.Log {
	l := &pkgauditlog.Log{
		ID:           record.ID,
		TenantID:     record.TenantID,
		Action:       pkgauditlog.Action(record.Action),
		ResourceType: pkgauditlog.ResourceType(record.ResourceType),
		Status:       pkgauditlog.Status(record.Status),
		CreatedAt:    record.CreatedAt,
	}

	if record.UserID != nil {
		l.UserID = *record.UserID
	}
	if record.ResourceID != nil {
		l.ResourceID = *record.ResourceID
	}
	if record.ResourceName != nil {
		l.ResourceName = *record.ResourceName
	}
	if record.IPAddress != nil {
		l.IPAddress = *record.IPAddress
	}
	if record.UserAgent != nil {
		l.UserAgent = *record.UserAgent
	}
	if record.RequestID != nil {
		l.RequestID = *record.RequestID
	}
	if record.ErrorMessage != nil {
		l.ErrorMessage = *record.ErrorMessage
	}
	if record.Details != nil {
		l.Details = pkgauditlog.ParseJSON(*record.Details)
	}
	if record.OldValues != nil {
		l.OldValues = pkgauditlog.ParseJSON(*record.OldValues)
	}
	if record.NewValues != nil {
		l.NewValues = pkgauditlog.ParseJSON(*record.NewValues)
	}

	return l
}

// entAuditLogsToModels 转换多个 AuditLog 到模型
func entAuditLogsToModels(records []*ent.AuditLog) []*pkgauditlog.Log {
	result := make([]*pkgauditlog.Log, len(records))
	for i, r := range records {
		result[i] = entAuditLogToModel(r)
	}
	return result
}
