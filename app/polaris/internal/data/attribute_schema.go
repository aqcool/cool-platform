package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/userattributeschema"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type attributeSchemaRepo struct {
	data *Data
}

func NewAttributeSchemaRepo(data *Data) biz.AttributeSchemaRepo {
	return &attributeSchemaRepo{data: data}
}

func (r *attributeSchemaRepo) List(ctx context.Context, tenantID int64) ([]*ent.UserAttributeSchema, error) {
	return r.data.db.UserAttributeSchema.Query().
		Where(userattributeschema.TenantIDEQ(tenantID)).
		Order(ent.Asc(userattributeschema.FieldSort), ent.Asc(userattributeschema.FieldID)).
		All(ctx)
}

func (r *attributeSchemaRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.UserAttributeSchema, error) {
	po, err := r.data.db.UserAttributeSchema.Query().
		Where(
			userattributeschema.IDEQ(id),
			userattributeschema.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("ATTRIBUTE_SCHEMA_NOT_FOUND", "自定义属性定义不存在")
		}
		return nil, err
	}
	return po, nil
}

func (r *attributeSchemaRepo) Create(ctx context.Context, s *ent.UserAttributeSchema) (*ent.UserAttributeSchema, error) {
	return r.data.db.UserAttributeSchema.Create().
		SetID(idgen.NextId()).
		SetTenantID(s.TenantID).
		SetKey(s.Key).
		SetLabel(s.Label).
		SetValueType(s.ValueType).
		SetRequired(s.Required).
		SetUserEditable(s.UserEditable).
		SetOidcClaim(s.OidcClaim).
		SetEnumOptions(s.EnumOptions).
		SetSort(s.Sort).
		Save(ctx)
}

func (r *attributeSchemaRepo) Update(ctx context.Context, s *ent.UserAttributeSchema) (*ent.UserAttributeSchema, error) {
	return r.data.db.UserAttributeSchema.UpdateOneID(s.ID).
		SetLabel(s.Label).
		SetValueType(s.ValueType).
		SetRequired(s.Required).
		SetUserEditable(s.UserEditable).
		SetOidcClaim(s.OidcClaim).
		SetEnumOptions(s.EnumOptions).
		SetSort(s.Sort).
		SetUpdatedAt(time.Now()).
		Save(ctx)
}

func (r *attributeSchemaRepo) Delete(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.UserAttributeSchema.Delete().
		Where(
			userattributeschema.IDEQ(id),
			userattributeschema.TenantIDEQ(tenantID),
		).
		Exec(ctx)
	return err
}
