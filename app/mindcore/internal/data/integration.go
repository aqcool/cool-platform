package data

import (
	"encoding/json"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/crypto"

	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

type integrationRepo struct {
	data *Data
	log  *log.Helper
}

func NewIntegrationRepo(data *Data, logger log.Logger) *integrationRepo {
	return &integrationRepo{data: data, log: log.NewHelper(logger)}
}

func (r *integrationRepo) FindByID(ctx context.Context, id int64) (*ent.Integration, error) {
	po, err := r.data.db.Integration.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrIntegrationNotFound
		}
		return nil, err
	}
	// Mask secret for API responses
	return maskIntegrationSecret(po), nil
}

func (r *integrationRepo) FindByIDWithItems(ctx context.Context, id int64) (*ent.Integration, error) {
	po, err := r.data.db.Integration.Query().
		Where(integration.IDEQ(id)).
		WithItems(func(q *ent.IntegrationItemQuery) {
			q.Where(integrationitem.DeletedAtIsNil()).
				Order(ent.Asc(integrationitem.FieldPriority), ent.Asc(integrationitem.FieldCreatedAt))
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrIntegrationNotFound
		}
		return nil, err
	}
	return maskIntegrationSecret(po), nil
}

func (r *integrationRepo) FindByIDPlain(ctx context.Context, id int64) (*ent.Integration, error) {
	po, err := r.data.db.Integration.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrIntegrationNotFound
		}
		return nil, err
	}
	secret, err := r.decryptSecret(ctx, id)
	if err != nil {
		return nil, err
	}
	po.Secret = secret
	return po, nil
}

func (r *integrationRepo) ListIntegrations(ctx context.Context, opts ...biz.ListOption) ([]*ent.Integration, error) {
	options := biz.ListOptions{}
	for _, opt := range opts {
		opt(&options)
	}
	query := r.data.db.Integration.Query().
		Where(integration.DeletedAtIsNil()).
		WithItems(func(q *ent.IntegrationItemQuery) {
			q.Where(integrationitem.DeletedAtIsNil()).
				Order(ent.Asc(integrationitem.FieldPriority), ent.Asc(integrationitem.FieldCreatedAt))
		})

	// 应用过滤
	if options.Category != "" {
		query = query.Where(integration.CategoryEQ(integration.Category(options.Category)))
	}
	if options.IntegrationType != "" {
		query = query.Where(integration.IntegrationTypeEQ(integration.IntegrationType(options.IntegrationType)))
	}
	if options.ProviderType != "" {
		query = query.Where(integration.ProviderTypeEQ(integration.ProviderType(options.ProviderType)))
	}
	if options.Status != nil {
		query = query.Where(integration.StatusEQ(*options.Status))
	}
	if options.Keyword != "" {
		query = query.Where(integration.NameContains(options.Keyword))
	}

	query = query.Order(ent.Asc(integration.FieldCreatedAt))

	if options.Limit > 0 {
		query = query.Limit(options.Limit)
	}
	if options.Offset > 0 {
		query = query.Offset(options.Offset)
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	// Mask secrets for API responses
	items := make([]*ent.Integration, 0, len(pos))
	for _, po := range pos {
		items = append(items, maskIntegrationSecret(po))
	}
	return items, nil
}

func (r *integrationRepo) CountIntegrations(ctx context.Context, opts biz.ListOptions) (int, error) {
	query := r.data.db.Integration.Query().Where(integration.DeletedAtIsNil())

	// 应用相同的过滤条件
	if opts.Category != "" {
		query = query.Where(integration.CategoryEQ(integration.Category(opts.Category)))
	}
	if opts.IntegrationType != "" {
		query = query.Where(integration.IntegrationTypeEQ(integration.IntegrationType(opts.IntegrationType)))
	}
	if opts.ProviderType != "" {
		query = query.Where(integration.ProviderTypeEQ(integration.ProviderType(opts.ProviderType)))
	}
	if opts.Status != nil {
		query = query.Where(integration.StatusEQ(*opts.Status))
	}
	if opts.Keyword != "" {
		query = query.Where(integration.NameContains(opts.Keyword))
	}

	return query.Count(ctx)
}

func (r *integrationRepo) CreateIntegration(ctx context.Context, instance *ent.Integration, items []*ent.IntegrationItem) (*ent.Integration, error) {
	// 加密 secret 字段
	secret := instance.Secret
	if secret != "" && r.data.encryptionKey != nil {
		encrypted, err := crypto.Encrypt(secret, r.data.encryptionKey)
		if err != nil {
			r.data.log.Errorf("failed to encrypt secret: %v", err)
			return nil, err
		}
		secret = encrypted
	}

	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	created, err := tx.Integration.Create().
		SetID(idgen.NextId()).
		SetTenantID(instance.TenantID).
		SetCategory(instance.Category).
		SetIntegrationType(instance.IntegrationType).
		SetName(instance.Name).
		SetDescription(instance.Description).
		SetProviderType(instance.ProviderType).
		SetProviderKey(instance.ProviderKey).
		SetConfig(instance.Config).
		SetSecret(secret).
		SetStatus(instance.Status).
		SetMetadata(instance.Metadata).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	for _, item := range items {
		_, err := tx.IntegrationItem.Create().
			SetID(idgen.NextId()).
			SetTenantID(instance.TenantID).
			SetIntegrationID(created.ID).
			SetItemKey(item.ItemKey).
			SetName(item.Name).
			SetDescription(item.Description).
			SetStatus(item.Status).
			SetIsDefault(item.IsDefault).
			SetPriority(item.Priority).
			SetData(item.Data).
			Save(ctx)
		if err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.FindByIDWithItems(ctx, created.ID)
}

func (r *integrationRepo) UpdateIntegration(ctx context.Context, instance *ent.Integration) (*ent.Integration, error) {
	update := r.data.db.Integration.UpdateOneID(instance.ID)
	if instance.Name != "" {
		update.SetName(instance.Name)
	}
	if instance.Description != "" {
		update.SetDescription(instance.Description)
	}
	if instance.Config != "" {
		update.SetConfig(instance.Config)
	}
	if instance.Secret != "" {
		// 加密 secret 字段
		secret := instance.Secret
		if r.data.encryptionKey != nil {
			encrypted, err := crypto.Encrypt(secret, r.data.encryptionKey)
			if err != nil {
				r.data.log.Errorf("failed to encrypt secret: %v", err)
				return nil, err
			}
			secret = encrypted
		}
		update.SetSecret(secret)
	}
	if instance.ProviderKey != "" {
		update.SetProviderKey(instance.ProviderKey)
	}
	if instance.Metadata != "" {
		update.SetMetadata(instance.Metadata)
	}
	// always set status (0 = unconfigured is a valid state)
	update.SetStatus(instance.Status)
	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return maskIntegrationSecret(po), nil
}

func (r *integrationRepo) UpdateIntegrationTestStatus(ctx context.Context, id int64, status, lastTestStatus int, message, errorCode string, testedAt time.Time) error {
	return r.data.db.Integration.UpdateOneID(id).
		SetStatus(status).
		SetLastTestStatus(lastTestStatus).
		SetLastTestMessage(message).
		SetLastErrorCode(errorCode).
		SetLastTestAt(testedAt).
		Exec(ctx)
}

func (r *integrationRepo) DeleteIntegration(ctx context.Context, id int64) error {
	now := time.Now()
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	if _, err := tx.IntegrationItem.Update().
		Where(integrationitem.IntegrationIDEQ(id), integrationitem.DeletedAtIsNil()).
		SetDeletedAt(now).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Integration.UpdateOneID(id).SetDeletedAt(now).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *integrationRepo) ListIntegrationItems(ctx context.Context, integrationID int64) ([]*ent.IntegrationItem, error) {
	return r.data.db.IntegrationItem.Query().
		Where(integrationitem.IntegrationIDEQ(integrationID), integrationitem.DeletedAtIsNil()).
		Order(ent.Asc(integrationitem.FieldPriority), ent.Asc(integrationitem.FieldCreatedAt)).
		All(ctx)
}

func (r *integrationRepo) FindIntegrationItemByID(ctx context.Context, id int64) (*ent.IntegrationItem, error) {
	return r.data.db.IntegrationItem.Query().
		Where(integrationitem.IDEQ(id), integrationitem.DeletedAtIsNil()).
		Only(ctx)
}

func (r *integrationRepo) CreateIntegrationItem(ctx context.Context, item *ent.IntegrationItem) (*ent.IntegrationItem, error) {
	po, err := r.data.db.IntegrationItem.Create().
		SetID(idgen.NextId()).
		SetTenantID(item.TenantID).
		SetIntegrationID(item.IntegrationID).
		SetItemKey(item.ItemKey).
		SetName(item.Name).
		SetDescription(item.Description).
		SetStatus(item.Status).
		SetIsDefault(item.IsDefault).
		SetPriority(item.Priority).
		SetData(item.Data).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if item.IsDefault {
		po, err = r.SetDefaultIntegrationItem(ctx, po.ID)
	}
	return po, err
}

func (r *integrationRepo) UpdateIntegrationItem(ctx context.Context, item *ent.IntegrationItem) (*ent.IntegrationItem, error) {
	update := r.data.db.IntegrationItem.UpdateOneID(item.ID)
	if item.ItemKey != "" {
		update.SetItemKey(item.ItemKey)
	}
	if item.Name != "" {
		update.SetName(item.Name)
	}
	if item.Description != "" {
		update.SetDescription(item.Description)
	}
	if item.Status >= 0 {
		update.SetStatus(item.Status)
	}
	if item.IsDefault {
		update.SetIsDefault(true)
	}
	if item.Priority >= 0 {
		update.SetPriority(item.Priority)
	}
	if item.Data != nil {
		update.SetData(item.Data)
	}
	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	if item.IsDefault {
		return r.SetDefaultIntegrationItem(ctx, po.ID)
	}
	return po, nil
}

func (r *integrationRepo) DeleteIntegrationItem(ctx context.Context, id int64) (*ent.IntegrationItem, error) {
	po, err := r.data.db.IntegrationItem.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.data.db.IntegrationItem.UpdateOneID(id).SetDeletedAt(time.Now()).Exec(ctx); err != nil {
		return nil, err
	}
	return po, nil
}

func (r *integrationRepo) SetDefaultIntegrationItem(ctx context.Context, id int64) (*ent.IntegrationItem, error) {
	item, err := r.data.db.IntegrationItem.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := tx.IntegrationItem.Update().
		Where(integrationitem.IntegrationIDEQ(item.IntegrationID), integrationitem.DeletedAtIsNil()).
		SetIsDefault(false).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	updated, err := tx.IntegrationItem.UpdateOneID(id).SetIsDefault(true).Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

// maskIntegrationSecret masks the secret field for API responses
func maskIntegrationSecret(po *ent.Integration) *ent.Integration {
	if po.Secret != "" {
		maskedJSON, _ := json.Marshal(map[string]bool{"masked": true})
		po.Secret = string(maskedJSON)
	}
	return po
}

// DecryptIntegrationSecret decrypts an integration secret for infra adapters (e.g. workflow LLM).
func (r *integrationRepo) DecryptIntegrationSecret(ctx context.Context, id int64) (string, error) {
	return r.decryptSecret(ctx, id)
}

// decryptSecret 解密 secret 字段，供 Biz 层内部使用
// 返回明文 secret JSON 字符串
func (r *integrationRepo) decryptSecret(ctx context.Context, id int64) (string, error) {
	po, err := r.data.db.Integration.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", biz.ErrIntegrationNotFound
		}
		return "", err
	}

	secret := po.Secret
	if secret == "" {
		return "", nil
	}

	// 如果有加密密钥，尝试解密
	if r.data.encryptionKey != nil {
		decrypted, err := crypto.Decrypt(secret, r.data.encryptionKey)
		if err != nil {
			r.data.log.Errorf("failed to decrypt secret for instance %d: %v", id, err)
			// 解密失败，可能数据未加密，返回原始数据
			return secret, nil
		}
		return decrypted, nil
	}

	// 未配置加密密钥，返回原始数据
	return secret, nil
}

// Ensure integrationRepo filters are available
var _ = integration.StatusEQ
