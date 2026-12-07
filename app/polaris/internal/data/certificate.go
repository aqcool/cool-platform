package data

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/certificate"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
)

var releaseCertificateLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`)

// CertificateRepo 负责签名密钥的数据库持久化与 PEM 转换。
type CertificateRepo struct {
	data   *Data
	logger *slog.Logger
}

// NewCertificateRepo 创建证书仓库
func NewCertificateRepo(data *Data, logger *slog.Logger) biz.CertificateRepo {
	return &CertificateRepo{data: data, logger: logger}
}

// GetOrCreateActiveKey 获取或创建活跃密钥（Casdoor 风格：永不过期，按需创建）
func (r *CertificateRepo) GetOrCreateActiveKey(ctx context.Context, tenantID int64, keyType biz.KeyType) (*biz.SigningKey, error) {
	lockKey := fmt.Sprintf("lock:certificate:create:%d:%s", tenantID, keyType)
	for {
		key, err := r.GetActiveKey(ctx, tenantID, keyType)
		if err == nil {
			return key, nil
		}
		if !errors.IsNotFound(err) {
			return nil, err
		}

		owner, err := generateKeyID()
		if err != nil {
			return nil, err
		}
		locked, err := r.data.redis.SetNX(ctx, lockKey, owner, 30*time.Second).Result()
		if err != nil {
			return nil, fmt.Errorf("获取证书创建锁: %w", err)
		}
		if locked {
			defer func() {
				if err := releaseCertificateLockScript.Run(ctx, r.data.redis, []string{lockKey}, owner).Err(); err != nil {
					r.logger.Warn("释放证书创建锁失败", "error", err)
				}
			}()

			// 锁外查询与加锁之间可能已有其他实例完成创建，持锁后必须再次确认。
			key, err = r.GetActiveKey(ctx, tenantID, keyType)
			if err == nil {
				return key, nil
			}
			if !errors.IsNotFound(err) {
				return nil, err
			}
			r.logger.Info(fmt.Sprintf("Creating new %s certificate for tenant %d", keyType, tenantID))
			return r.createKey(ctx, tenantID, keyType)
		}

		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// GetJWKS 获取 JWKS（公钥集合）
func (r *CertificateRepo) GetJWKS(ctx context.Context, tenantID int64, keyType biz.KeyType) (*biz.JWKS, error) {
	keys, err := r.GetAllActiveKeys(ctx, tenantID, keyType)
	if err != nil {
		return nil, err
	}

	jwks := &biz.JWKS{
		Keys: make([]biz.JWK, 0, len(keys)),
	}

	for _, key := range keys {
		jwk, err := r.keyToJWK(key)
		if err != nil {
			r.logger.Warn(fmt.Sprintf("Failed to convert key %s to JWK: %v", key.KeyID, err))
			continue
		}
		jwks.Keys = append(jwks.Keys, jwk)
	}

	return jwks, nil
}

// createKey 创建新密钥（RS256，永不过期）
func (r *CertificateRepo) createKey(ctx context.Context, tenantID int64, keyType biz.KeyType) (*biz.SigningKey, error) {
	keyID, err := generateKeyID()
	if err != nil {
		return nil, err
	}
	now := time.Now()

	// 生成 RSA 2048 密钥
	privateKey, publicKey, err := generateRSAKey(2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	key := &biz.SigningKey{
		TenantID:   tenantID,
		Type:       keyType,
		Algorithm:  biz.AlgorithmRS256,
		KeyID:      keyID,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Sequence:   int32(now.Unix()),
		CreatedAt:  now,
		Status:     1,
		IsActive:   true,
	}

	// 保存到数据库
	return r.Create(ctx, key)
}

// keyToJWK 将密钥转换为 JWK 格式
func (r *CertificateRepo) keyToJWK(key *biz.SigningKey) (biz.JWK, error) {
	jwk := biz.JWK{
		KeyID:     key.KeyID,
		Algorithm: string(key.Algorithm),
		Use:       "sig",
	}

	switch k := key.PublicKey.(type) {
	case *rsa.PublicKey:
		jwk.KeyType = "RSA"
		jwk.N = base64URLEncode(k.N.Bytes())
		jwk.E = base64URLEncode(bigIntToBytes(k.E))
	case *ecdsa.PublicKey:
		jwk.KeyType = "EC"
		switch k.Params().BitSize {
		case 256:
			jwk.Crv = "P-256"
		case 384:
			jwk.Crv = "P-384"
		case 521:
			jwk.Crv = "P-521"
		}
		jwk.X = base64URLEncode(k.X.Bytes())
		jwk.Y = base64URLEncode(k.Y.Bytes())
	default:
		return biz.JWK{}, fmt.Errorf("unsupported key type")
	}

	return jwk, nil
}

// --- Repository 接口实现 ---

// Create 创建证书
func (r *CertificateRepo) Create(ctx context.Context, k *biz.SigningKey) (*biz.SigningKey, error) {
	privateKeyPEM, err := biz.EncodePrivateKeyPEM(k)
	if err != nil {
		return nil, err
	}
	publicKeyPEM, err := biz.EncodePublicKeyPEM(k)
	if err != nil {
		return nil, err
	}

	po, err := r.data.db.Certificate.Create().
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

// GetActiveKey 获取活跃证书
func (r *CertificateRepo) GetActiveKey(ctx context.Context, tenantID int64, keyType biz.KeyType) (*biz.SigningKey, error) {
	po, err := r.data.db.Certificate.Query().
		Where(
			certificate.TenantIDEQ(tenantID),
			certificate.TypeEQ(string(keyType)),
			certificate.IsActiveEQ(true),
			certificate.StatusEQ(1),
			certificate.Or(
				certificate.ExpiresAtIsNil(),
				certificate.ExpiresAtGT(time.Now()),
			),
		).
		Order(ent.Desc(certificate.FieldSequence)).
		First(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("CERTIFICATE_NOT_FOUND", "当前有效证书不存在")
		}
		return nil, err
	}

	return r.entToKey(po, nil, nil)
}

// GetAllActiveKeys 获取所有有效证书（用于 JWKS）
func (r *CertificateRepo) GetAllActiveKeys(ctx context.Context, tenantID int64, keyType biz.KeyType) ([]*biz.SigningKey, error) {
	now := time.Now()

	pos, err := r.data.db.Certificate.Query().
		Where(
			certificate.TenantIDEQ(tenantID),
			certificate.TypeEQ(string(keyType)),
			certificate.IsActiveEQ(true),
			certificate.StatusEQ(1),
			certificate.Or(
				certificate.ExpiresAtIsNil(),
				certificate.ExpiresAtGT(now),
			),
		).
		Order(ent.Desc(certificate.FieldSequence)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	keys := make([]*biz.SigningKey, 0, len(pos))
	for _, po := range pos {
		k, err := r.entToKey(po, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("解析证书 %s: %w", po.KeyID, err)
		}
		keys = append(keys, k)
	}

	return keys, nil
}

// GetByKeyID 根据 KeyID 获取证书
func (r *CertificateRepo) GetByKeyID(ctx context.Context, keyID string) (*biz.SigningKey, error) {
	po, err := r.data.db.Certificate.Query().
		Where(certificate.KeyIDEQ(keyID)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("CERTIFICATE_NOT_FOUND", "证书不存在")
		}
		return nil, err
	}

	return r.entToKey(po, nil, nil)
}

// ListKeys 列出全部证书（包含活跃与已撤销），按序列号倒序排列。
func (r *CertificateRepo) ListKeys(ctx context.Context, tenantID int64, keyType biz.KeyType) ([]*biz.SigningKey, error) {
	q := r.data.db.Certificate.Query().Where(certificate.TenantIDEQ(tenantID))
	if keyType != "" {
		q = q.Where(certificate.TypeEQ(string(keyType)))
	}
	pos, err := q.Order(ent.Desc(certificate.FieldSequence), ent.Desc(certificate.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	keys := make([]*biz.SigningKey, 0, len(pos))
	for _, po := range pos {
		k, err := r.entToKey(po, nil, nil)
		if err != nil {
			r.logger.Warn("解析历史证书失败", "kid", po.KeyID, "error", err)
			continue
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// RotateKey 轮换指定类型的签名密钥：签发更高 sequence 的新活跃密钥；若 gracePeriod <= 0 则立即撤销旧活跃密钥，
// 若 gracePeriod > 0 则保留旧密钥在 JWKS 中继续用于验签直至管理员手动撤销或自然过期。
func (r *CertificateRepo) RotateKey(ctx context.Context, tenantID int64, keyType biz.KeyType, alg biz.Algorithm, gracePeriod time.Duration) (*biz.SigningKey, error) {
	if alg == "" {
		alg = biz.AlgorithmRS256
	}
	if keyType == "" {
		keyType = biz.KeyTypeJWT
	}

	var (
		privateKey any
		publicKey  any
		err        error
	)
	switch alg {
	case biz.AlgorithmRS256, biz.AlgorithmRS384, biz.AlgorithmRS512:
		privateKey, publicKey, err = generateRSAKey(2048)
	case biz.AlgorithmES256:
		privateKey, publicKey, err = generateECDSAKey(256)
	case biz.AlgorithmES384:
		privateKey, publicKey, err = generateECDSAKey(384)
	case biz.AlgorithmES512:
		privateKey, publicKey, err = generateECDSAKey(512)
	default:
		return nil, errors.BadRequest("INVALID_ALGORITHM", "不支持的签名算法")
	}
	if err != nil {
		return nil, fmt.Errorf("生成新签名密钥失败: %w", err)
	}

	keyID, err := generateKeyID()
	if err != nil {
		return nil, err
	}

	// 计算严格递增的 sequence，确保新密钥成为主签名密钥
	now := time.Now()
	nextSeq := int32(now.Unix())
	existingActive, err := r.data.db.Certificate.Query().
		Where(
			certificate.TenantIDEQ(tenantID),
			certificate.TypeEQ(string(keyType)),
			certificate.IsActiveEQ(true),
			certificate.StatusEQ(1),
		).
		Order(ent.Desc(certificate.FieldSequence)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, old := range existingActive {
		if old.Sequence >= nextSeq {
			nextSeq = old.Sequence + 1
		}
	}

	newKey, err := r.Create(ctx, &biz.SigningKey{
		TenantID:   tenantID,
		Type:       keyType,
		Algorithm:  alg,
		KeyID:      keyID,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Sequence:   nextSeq,
		CreatedAt:  now,
		Status:     1,
		IsActive:   true,
	})
	if err != nil {
		return nil, err
	}

	if gracePeriod <= 0 {
		for _, old := range existingActive {
			_ = r.Revoke(ctx, old.ID)
		}
	}

	return newKey, nil
}

// Revoke 撤销证书（禁止撤销该类型唯一剩余的活跃密钥）
func (r *CertificateRepo) Revoke(ctx context.Context, id int64) error {
	target, err := r.data.db.Certificate.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return errors.NotFound("CERTIFICATE_NOT_FOUND", "证书不存在")
		}
		return err
	}
	if target.IsActive && target.Status == 1 {
		activeCount, err := r.data.db.Certificate.Query().
			Where(
				certificate.TenantIDEQ(target.TenantID),
				certificate.TypeEQ(target.Type),
				certificate.IsActiveEQ(true),
				certificate.StatusEQ(1),
			).
			Count(ctx)
		if err != nil {
			return err
		}
		if activeCount <= 1 {
			return errors.BadRequest("CANNOT_REVOKE_LAST_ACTIVE_KEY", "不能撤销该类型唯一剩余的活跃密钥，请先执行轮换")
		}
	}
	now := time.Now()
	_, err = r.data.db.Certificate.UpdateOneID(id).
		SetIsActive(false).
		SetStatus(0).
		SetRevokedAt(now).
		SetUpdatedAt(now).
		Save(ctx)

	return err
}

// DeleteExpiredKeys 清理过期证书
func (r *CertificateRepo) DeleteExpiredKeys(ctx context.Context) (int, error) {
	now := time.Now()

	deleted, err := r.data.db.Certificate.Delete().
		Where(
			certificate.ExpiresAtLT(now),
			certificate.IsActiveEQ(false),
		).
		Exec(ctx)

	return deleted, err
}

// entToKey 将 ent 实体转换为 Key 模型
func (r *CertificateRepo) entToKey(po *ent.Certificate, privateKey, publicKey interface{}) (*biz.SigningKey, error) {
	k := &biz.SigningKey{
		ID:           po.ID,
		TenantID:     po.TenantID,
		Type:         biz.KeyType(po.Type),
		Algorithm:    biz.Algorithm(po.Algorithm),
		KeyID:        po.KeyID,
		PublicKeyPEM: po.PublicKey,
		Sequence:     po.Sequence,
		CreatedAt:    po.CreatedAt,
		ExpiresAt:    po.ExpiresAt,
		RevokedAt:    po.RevokedAt,
		Status:       po.Status,
		IsActive:     po.IsActive,
	}

	if privateKey != nil && publicKey != nil {
		k.PrivateKey = privateKey
		k.PublicKey = publicKey
		return k, nil
	}

	parsedPrivate, parsedPublic, err := biz.ParsePEMKeyPair(po.PrivateKey, po.PublicKey, biz.Algorithm(po.Algorithm))
	if err != nil {
		return nil, err
	}

	k.PrivateKey = parsedPrivate
	k.PublicKey = parsedPublic

	return k, nil
}

// --- 密钥生成辅助函数 ---

func generateKeyID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("生成密钥 ID: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func generateRSAKey(bitSize int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	key, err := rsa.GenerateKey(rand.Reader, bitSize)
	if err != nil {
		return nil, nil, err
	}
	return key, &key.PublicKey, nil
}

func generateECDSAKey(bitSize int) (*ecdsa.PrivateKey, *ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch bitSize {
	case 256:
		curve = elliptic.P256()
	case 384:
		curve = elliptic.P384()
	case 521:
		curve = elliptic.P521()
	default:
		return nil, nil, fmt.Errorf("unsupported ECDSA bit size: %d", bitSize)
	}

	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return key, &key.PublicKey, nil
}

func base64URLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func bigIntToBytes(n int) []byte {
	return big.NewInt(int64(n)).Bytes()
}
