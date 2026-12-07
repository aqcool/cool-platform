package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/tenantinvitation"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type invitationRepo struct {
	data *Data
}

func NewInvitationRepo(data *Data) biz.InvitationRepo {
	return &invitationRepo{data: data}
}

func (r *invitationRepo) Create(ctx context.Context, inv *ent.TenantInvitation) (*ent.TenantInvitation, error) {
	return r.data.db.TenantInvitation.Create().
		SetID(idgen.NextId()).
		SetTenantID(inv.TenantID).
		SetTokenHash(inv.TokenHash).
		SetEmail(inv.Email).
		SetRoleIds(inv.RoleIds).
		SetGroupIds(inv.GroupIds).
		SetInvitedBy(inv.InvitedBy).
		SetMaxUses(inv.MaxUses).
		SetUsedCount(inv.UsedCount).
		SetExpiresAt(inv.ExpiresAt).
		SetStatus(inv.Status).
		SetNote(inv.Note).
		Save(ctx)
}

func (r *invitationRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*ent.TenantInvitation, error) {
	po, err := r.data.db.TenantInvitation.Query().
		Where(tenantinvitation.TokenHashEQ(tokenHash)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("INVITATION_NOT_FOUND", "邀请链接不存在或已失效")
		}
		return nil, err
	}
	return po, nil
}

func (r *invitationRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.TenantInvitation, error) {
	po, err := r.data.db.TenantInvitation.Query().
		Where(
			tenantinvitation.IDEQ(id),
			tenantinvitation.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("INVITATION_NOT_FOUND", "邀请记录不存在")
		}
		return nil, err
	}
	return po, nil
}

func (r *invitationRepo) List(ctx context.Context, tenantID int64, status, email string, page, pageSize int) ([]*ent.TenantInvitation, int, error) {
	q := r.data.db.TenantInvitation.Query().
		Where(tenantinvitation.TenantIDEQ(tenantID))
	if status != "" {
		q = q.Where(tenantinvitation.StatusEQ(status))
	}
	if email != "" {
		q = q.Where(tenantinvitation.EmailContainsFold(email))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	items, err := q.Order(ent.Desc(tenantinvitation.FieldCreatedAt)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *invitationRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.data.db.TenantInvitation.UpdateOneID(id).
		SetStatus(status).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	return err
}

func (r *invitationRepo) ConsumeSlot(ctx context.Context, id int64, maxUses int) (bool, error) {
	upd := r.data.db.TenantInvitation.Update().
		Where(
			tenantinvitation.IDEQ(id),
			tenantinvitation.StatusEQ(biz.InvitationStatusPending),
			tenantinvitation.ExpiresAtGT(time.Now()),
		).
		AddUsedCount(1).
		SetUpdatedAt(time.Now())
	if maxUses > 0 {
		upd = upd.Where(tenantinvitation.UsedCountLT(maxUses))
	}
	affected, err := upd.Save(ctx)
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, nil
	}
	if maxUses > 0 {
		_, _ = r.data.db.TenantInvitation.Update().
			Where(
				tenantinvitation.IDEQ(id),
				tenantinvitation.UsedCountGTE(maxUses),
			).
			SetStatus(biz.InvitationStatusAccepted).
			SetUpdatedAt(time.Now()).
			Save(ctx)
	}
	return true, nil
}
