package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/appconversationtemplatedraft"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/appconversationtemplateonline"
	"github.com/yitter/idgenerator-go/idgen"
)

type appConversationTemplateRepo struct {
	data *Data
}

func NewAppConversationTemplateRepo(data *Data) biz.AppConversationTemplateRepo {
	return &appConversationTemplateRepo{data: data}
}

func (r *appConversationTemplateRepo) ListDraftByAppID(ctx context.Context, appID int64) ([]*ent.AppConversationTemplateDraft, error) {
	q := r.data.db.AppConversationTemplateDraft.Query().
		Where(appconversationtemplatedraft.AppIDEQ(appID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(appconversationtemplatedraft.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *appConversationTemplateRepo) ListOnlineByAppID(ctx context.Context, appID int64) ([]*ent.AppConversationTemplateOnline, error) {
	q := r.data.db.AppConversationTemplateOnline.Query().
		Where(appconversationtemplateonline.AppIDEQ(appID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(appconversationtemplateonline.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *appConversationTemplateRepo) SaveDraft(ctx context.Context, row *ent.AppConversationTemplateDraft) (*ent.AppConversationTemplateDraft, error) {
	if row.ID > 0 {
		upd := r.data.db.AppConversationTemplateDraft.UpdateOneID(row.ID).
			SetTemplateName(row.TemplateName).
			SetTemplateJSON(row.TemplateJSON)
		return upd.Save(ctx)
	}
	builder := r.data.db.AppConversationTemplateDraft.Create().
		SetID(idgen.NextId()).
		SetAppID(row.AppID).
		SetTemplateName(row.TemplateName).
		SetTemplateJSON(row.TemplateJSON).
		SetStatus(row.Status)
	if row.TenantID > 0 {
		builder.SetTenantID(row.TenantID)
	} else if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	return builder.Save(ctx)
}

func (r *appConversationTemplateRepo) DeleteDraft(ctx context.Context, id int64) error {
	return r.data.db.AppConversationTemplateDraft.DeleteOneID(id).Exec(ctx)
}

func (r *appConversationTemplateRepo) PublishForApp(ctx context.Context, appID int64) error {
	drafts, err := r.ListDraftByAppID(ctx, appID)
	if err != nil {
		return err
	}
	del := r.data.db.AppConversationTemplateOnline.Delete().
		Where(appconversationtemplateonline.AppIDEQ(appID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		del = del.Where(appconversationtemplateonline.TenantIDEQ(tenantID))
	}
	if _, err := del.Exec(ctx); err != nil {
		return err
	}
	now := time.Now()
	for _, d := range drafts {
		builder := r.data.db.AppConversationTemplateOnline.Create().
			SetID(idgen.NextId()).
			SetAppID(appID).
			SetTemplateID(d.ID).
			SetTemplateName(d.TemplateName).
			SetTemplateJSON(d.TemplateJSON).
			SetPublishedAt(now)
		if d.TenantID > 0 {
			builder.SetTenantID(d.TenantID)
		} else if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		if _, err := builder.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}
