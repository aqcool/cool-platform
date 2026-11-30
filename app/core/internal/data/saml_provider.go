package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlprovider"
	"github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

// SAMLProviderRepo SAML Provider 仓库
type SAMLProviderRepo struct {
	data *Data
}

// NewSAMLProviderRepo 创建 SAML Provider 仓库
func NewSAMLProviderRepo(data *Data) biz.SAMLProviderRepo {
	return &SAMLProviderRepo{data: data}
}


// Create 创建 SAML Provider
func (r *SAMLProviderRepo) Create(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error) {
	po, err := r.data.db.SAMLProvider.Create().
		SetID(idgen.NextId()).
		SetTenantID(provider.TenantID).
		SetName(provider.Name).
		SetEntityID(provider.EntityID).
		SetNillableMetadataURL(&provider.MetadataURL).
		SetNillableMetadataXML(&provider.MetadataXML).
		SetSSOURL(provider.SSOURL).
		SetNillableSloURL(&provider.SloURL).
		SetCertificate(provider.Certificate).
		SetWantSignedAssertion(provider.WantSignedAssertion).
		SetWantSignedResponse(provider.WantSignedResponse).
		SetNameIDFormat(provider.NameIDFormat).
		SetNillableAttributeMapping(&provider.AttributeMapping).
		SetStatus(provider.Status).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, errors.BadRequest("SAML_PROVIDER_EXISTS", "SAML provider already exists")
		}
		return nil, err
	}

	return po, nil
}

// Update 更新 SAML Provider
func (r *SAMLProviderRepo) Update(ctx context.Context, provider *ent.SAMLProvider) (*ent.SAMLProvider, error) {
	po, err := r.data.db.SAMLProvider.UpdateOneID(provider.ID).
		SetName(provider.Name).
		SetNillableMetadataURL(&provider.MetadataURL).
		SetNillableMetadataXML(&provider.MetadataXML).
		SetSSOURL(provider.SSOURL).
		SetNillableSloURL(&provider.SloURL).
		SetCertificate(provider.Certificate).
		SetWantSignedAssertion(provider.WantSignedAssertion).
		SetWantSignedResponse(provider.WantSignedResponse).
		SetNameIDFormat(provider.NameIDFormat).
		SetNillableAttributeMapping(&provider.AttributeMapping).
		SetStatus(provider.Status).
		SetUpdatedAt(time.Now()).
		Save(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLProviderNotFound
		}
		return nil, err
	}

	return po, nil
}

// Delete 删除 SAML Provider
func (r *SAMLProviderRepo) Delete(ctx context.Context, id int64) error {
	err := r.data.db.SAMLProvider.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return saml.ErrSAMLProviderNotFound
		}
		return err
	}
	return nil
}

// FindByID 根据 ID 查询 SAML Provider
func (r *SAMLProviderRepo) FindByID(ctx context.Context, id int64) (*ent.SAMLProvider, error) {
	po, err := r.data.db.SAMLProvider.Query().
		Where(samlprovider.ID(id)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLProviderNotFound
		}
		return nil, err
	}

	return po, nil
}

// FindByEntityID 根据 EntityID 查询 SAML Provider
func (r *SAMLProviderRepo) FindByEntityID(ctx context.Context, entityID string) (*ent.SAMLProvider, error) {
	po, err := r.data.db.SAMLProvider.Query().
		Where(samlprovider.EntityID(entityID)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLProviderNotFound
		}
		return nil, err
	}

	return po, nil
}

// ListAll 列出所有启用的 SAML Provider
func (r *SAMLProviderRepo) ListAll(ctx context.Context, tenantID int64) ([]*ent.SAMLProvider, error) {
	query := r.data.db.SAMLProvider.Query().
		Where(samlprovider.Status(1)) // 只查询启用的

	if tenantID > 0 {
		query = query.Where(samlprovider.TenantID(tenantID))
	}

	providers, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return providers, nil
}

// ParseMetadata 解析 IdP 元数据并保存
func (r *SAMLProviderRepo) ParseMetadata(ctx context.Context, id int64, metadataXML string) (*ent.SAMLProvider, error) {
	// 解析元数据
	idpConfig, err := saml.ParseIdPMetadata(metadataXML)
	if err != nil {
		return nil, err
	}

	// 更新 Provider
	po, err := r.data.db.SAMLProvider.UpdateOneID(id).
		SetMetadataXML(metadataXML).
		SetSSOURL(idpConfig.SSOURL).
		SetNillableSloURL(&idpConfig.SLOURL).
		SetCertificate(idpConfig.Certificate).
		SetUpdatedAt(time.Now()).
		Save(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLProviderNotFound
		}
		return nil, err
	}

	return po, nil
}