package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/samlapplication"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type samlRepo struct {
	data *Data
}

func NewSamlRepo(data *Data) biz.SamlRepo {
	return &samlRepo{data: data}
}

func (r *samlRepo) List(ctx context.Context, tenantID int64) ([]*ent.SamlApplication, error) {
	return r.data.db.SamlApplication.Query().
		Where(samlapplication.TenantIDEQ(tenantID)).
		Order(ent.Desc(samlapplication.FieldCreatedAt)).
		All(ctx)
}

func (r *samlRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.SamlApplication, error) {
	po, err := r.data.db.SamlApplication.Query().
		Where(
			samlapplication.IDEQ(id),
			samlapplication.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("SAML_APP_NOT_FOUND", "SAML 应用不存在")
		}
		return nil, err
	}
	return po, nil
}

func (r *samlRepo) FindByEntityID(ctx context.Context, entityID string) (*ent.SamlApplication, error) {
	po, err := r.data.db.SamlApplication.Query().
		Where(
			samlapplication.EntityIDEQ(entityID),
			samlapplication.StatusEQ(1),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("SAML_APP_NOT_FOUND", "未找到对应的 SAML SP 应用")
		}
		return nil, err
	}
	return po, nil
}

func (r *samlRepo) Create(ctx context.Context, app *ent.SamlApplication) (*ent.SamlApplication, error) {
	return r.data.db.SamlApplication.Create().
		SetID(idgen.NextId()).
		SetTenantID(app.TenantID).
		SetName(app.Name).
		SetEntityID(app.EntityID).
		SetAcsURL(app.AcsURL).
		SetSloURL(app.SloURL).
		SetNameIDFormat(app.NameIDFormat).
		SetSpCertificate(app.SpCertificate).
		SetSignAssertion(app.SignAssertion).
		SetSignResponse(app.SignResponse).
		SetAttributeMapping(app.AttributeMapping).
		SetStatus(app.Status).
		Save(ctx)
}

func (r *samlRepo) Update(ctx context.Context, app *ent.SamlApplication) (*ent.SamlApplication, error) {
	return r.data.db.SamlApplication.UpdateOneID(app.ID).
		SetName(app.Name).
		SetEntityID(app.EntityID).
		SetAcsURL(app.AcsURL).
		SetSloURL(app.SloURL).
		SetNameIDFormat(app.NameIDFormat).
		SetSpCertificate(app.SpCertificate).
		SetSignAssertion(app.SignAssertion).
		SetSignResponse(app.SignResponse).
		SetAttributeMapping(app.AttributeMapping).
		SetStatus(app.Status).
		SetUpdatedAt(time.Now()).
		Save(ctx)
}

func (r *samlRepo) Delete(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.SamlApplication.Delete().
		Where(
			samlapplication.IDEQ(id),
			samlapplication.TenantIDEQ(tenantID),
		).
		Exec(ctx)
	return err
}
