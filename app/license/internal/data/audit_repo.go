package data

import (
	"context"
	"strings"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/auditlog"
	"github.com/yitter/idgenerator-go/idgen"
)

type auditRepo struct {
	data *Data
}

func NewAuditRepo(data *Data) biz.AuditRepo {
	return &auditRepo{data: data}
}

func (r *auditRepo) Create(ctx context.Context, log *biz.AuditLog) error {
	id := log.ID
	if id == 0 {
		id = idgen.NextId()
	}
	detail := log.Detail
	if detail == nil {
		detail = map[string]any{}
	}
	_, err := r.data.db.AuditLog.Create().
		SetID(id).
		SetTenantID(log.TenantID).
		SetLicenseID(log.LicenseID).
		SetActorUserID(log.ActorUserID).
		SetAction(log.Action).
		SetIP(log.IP).
		SetDetail(detail).
		Save(ctx)
	return err
}

func (r *auditRepo) CreateBatch(ctx context.Context, logs []*biz.AuditLog) error {
	if len(logs) == 0 {
		return nil
	}
	builders := make([]*ent.AuditLogCreate, 0, len(logs))
	for _, log := range logs {
		id := log.ID
		if id == 0 {
			id = idgen.NextId()
		}
		detail := log.Detail
		if detail == nil {
			detail = map[string]any{}
		}
		builders = append(builders, r.data.db.AuditLog.Create().
			SetID(id).
			SetTenantID(log.TenantID).
			SetLicenseID(log.LicenseID).
			SetActorUserID(log.ActorUserID).
			SetAction(log.Action).
			SetIP(log.IP).
			SetDetail(detail))
	}
	_, err := r.data.db.AuditLog.CreateBulk(builders...).Save(ctx)
	return err
}

func (r *auditRepo) List(ctx context.Context, filter biz.ListAuditLogsFilter) ([]*biz.AuditLog, int32, error) {
	q := r.data.db.AuditLog.Query()
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(auditlog.TenantIDEQ(tid))
	}
	if filter.LicenseID > 0 {
		q = q.Where(auditlog.LicenseIDEQ(filter.LicenseID))
	}
	if action := strings.TrimSpace(filter.Action); action != "" {
		q = q.Where(auditlog.ActionEQ(action))
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	offset := int((filter.Page - 1) * filter.PageSize)
	rows, err := q.WithLicense().
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Offset(offset).
		Limit(int(filter.PageSize)).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	out := make([]*biz.AuditLog, 0, len(rows))
	for _, row := range rows {
		var licKey string
		if row.Edges.License != nil {
			licKey = row.Edges.License.LicenseKey
		}
		out = append(out, &biz.AuditLog{
			ID:          row.ID,
			TenantID:    row.TenantID,
			LicenseID:   row.LicenseID,
			LicenseKey:  licKey,
			ActorUserID: row.ActorUserID,
			Action:      row.Action,
			IP:          row.IP,
			Detail:      row.Detail,
			CreatedAt:   row.CreatedAt,
		})
	}
	return out, int32(total), nil
}
