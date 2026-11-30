package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/key"
	pkgkey "github.com/aqcool/cool-platform/app/core/internal/infra/key"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

// keyRepo 密钥仓库
type keyRepo struct {
	data *Data
}

// NewKeyRepo 创建密钥仓库
func NewKeyRepo(data *Data) pkgkey.Repository {
	return &keyRepo{data: data}
}

// Create 创建密钥
func (r *keyRepo) Create(ctx context.Context, k *pkgkey.Key) (*pkgkey.Key, error) {
	// 获取私钥和公钥的 PEM 格式
	privateKeyPEM, err := pkgkey.GetPrivateKeyPEM(k)
	if err != nil {
		return nil, err
	}
	publicKeyPEM, err := pkgkey.GetPublicKeyPEM(k)
	if err != nil {
		return nil, err
	}

	po, err := r.data.db.Key.Create().
		SetID(idgen.NextId()).
		SetTenantID(k.TenantID).
		SetType(string(k.Type)).
		SetAlgorithm(string(k.Algorithm)).
		SetKeyID(k.KeyID).
		SetPrivateKey(privateKeyPEM).
		SetPublicKey(publicKeyPEM).
		SetSequence(k.Sequence).
		SetCreatedAt(k.CreatedAt).
		SetUpdatedAt(k.CreatedAt).
		SetNillableExpiresAt(k.ExpiresAt).
		SetStatus(k.Status).
		SetIsActive(k.IsActive).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return r.entToKey(po, k.PrivateKey, k.PublicKey)
}

// GetActiveKey 获取活跃密钥
func (r *keyRepo) GetActiveKey(ctx context.Context, tenantID int64, keyType pkgkey.KeyType) (*pkgkey.Key, error) {
	po, err := r.data.db.Key.Query().
		Where(
			key.TenantIDEQ(tenantID),
			key.TypeEQ(string(keyType)),
			key.IsActiveEQ(true),
			key.StatusEQ(1),
		).
		Order(ent.Desc(key.FieldSequence)).
		First(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("KEY_NOT_FOUND", "active key not found")
		}
		return nil, err
	}

	return r.entToKey(po, nil, nil)
}

// GetAllActiveKeys 获取所有有效密钥（用于 JWKS）
func (r *keyRepo) GetAllActiveKeys(ctx context.Context, tenantID int64, keyType pkgkey.KeyType) ([]*pkgkey.Key, error) {
	now := time.Now()

	pos, err := r.data.db.Key.Query().
		Where(
			key.TenantIDEQ(tenantID),
			key.TypeEQ(string(keyType)),
			key.StatusEQ(1),
			key.Or(
				key.ExpiresAtIsNil(),
				key.ExpiresAtGT(now),
			),
		).
		Order(ent.Desc(key.FieldSequence)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	keys := make([]*pkgkey.Key, 0, len(pos))
	for _, po := range pos {
		k, err := r.entToKey(po, nil, nil)
		if err != nil {
			continue
		}
		keys = append(keys, k)
	}

	return keys, nil
}

// GetByKeyID 根据 KeyID 获取密钥
func (r *keyRepo) GetByKeyID(ctx context.Context, keyID string) (*pkgkey.Key, error) {
	po, err := r.data.db.Key.Query().
		Where(key.KeyIDEQ(keyID)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("KEY_NOT_FOUND", "key not found")
		}
		return nil, err
	}

	return r.entToKey(po, nil, nil)
}

// Revoke 撤销密钥
func (r *keyRepo) Revoke(ctx context.Context, id int64) error {
	now := time.Now()
	_, err := r.data.db.Key.UpdateOneID(id).
		SetIsActive(false).
		SetStatus(0).
		SetRevokedAt(now).
		SetUpdatedAt(now).
		Save(ctx)

	return err
}

// DeleteExpiredKeys 清理过期密钥
func (r *keyRepo) DeleteExpiredKeys(ctx context.Context) (int, error) {
	now := time.Now()

	// 删除已过期且已撤销的密钥
	deleted, err := r.data.db.Key.Delete().
		Where(
			key.ExpiresAtLT(now),
			key.IsActiveEQ(false),
		).
		Exec(ctx)

	return deleted, err
}

// entToKey 将 ent 实体转换为 Key 模型
func (r *keyRepo) entToKey(po *ent.Key, privateKey, publicKey interface{}) (*pkgkey.Key, error) {
	k := &pkgkey.Key{
		ID:         po.ID,
		TenantID:   po.TenantID,
		Type:       pkgkey.KeyType(po.Type),
		Algorithm:  pkgkey.Algorithm(po.Algorithm),
		KeyID:      po.KeyID,
		Sequence:   po.Sequence,
		CreatedAt:  po.CreatedAt,
		ExpiresAt:  po.ExpiresAt,
		RevokedAt:  po.RevokedAt,
		Status:     po.Status,
		IsActive:   po.IsActive,
	}

	// 如果传入了私钥和公钥对象，直接使用
	if privateKey != nil && publicKey != nil {
		k.PrivateKey = privateKey
		k.PublicKey = publicKey
		return k, nil
	}

	// 否则从 PEM 解析
	parsedPrivate, parsedPublic, err := pkgkey.ParsePEMKeyPair(po.PrivateKey, po.PublicKey, po.Algorithm)
	if err != nil {
		return nil, err
	}

	k.PrivateKey = parsedPrivate
	k.PublicKey = parsedPublic

	return k, nil
}
