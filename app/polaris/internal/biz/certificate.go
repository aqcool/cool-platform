package biz

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CertificateUsecase 管理 JWKS / OIDC / SAML 签名密钥的查询、轮换与撤销。
type CertificateUsecase struct {
	repo   CertificateRepo
	tokens *Tokens
	logger *slog.Logger
}

func NewCertificateUsecase(repo CertificateRepo, tokens *Tokens, logger *slog.Logger) *CertificateUsecase {
	return &CertificateUsecase{
		repo:   repo,
		tokens: tokens,
		logger: logger,
	}
}

func (uc *CertificateUsecase) ListCertificatesFromProto(ctx context.Context, req *v1.ListCertificatesRequest) (*v1.ListCertificatesResponse, error) {
	keyType := KeyType(strings.TrimSpace(req.GetType()))
	keys, err := uc.repo.ListKeys(middleware.SkipTenantScope(ctx), 0, keyType)
	if err != nil {
		return nil, err
	}

	// 标记每种 type 下 sequence 最高的活跃密钥为主签名密钥
	primaryByType := make(map[KeyType]int64)
	for _, k := range keys {
		if !k.IsActive || k.Status != 1 {
			continue
		}
		if _, exists := primaryByType[k.Type]; !exists {
			primaryByType[k.Type] = k.ID
		}
	}

	items := make([]*v1.SigningCertificate, 0, len(keys))
	for _, k := range keys {
		items = append(items, convertSigningKeyToProto(k, primaryByType[k.Type] == k.ID))
	}
	return &v1.ListCertificatesResponse{Items: items}, nil
}

func (uc *CertificateUsecase) RotateCertificateFromProto(ctx context.Context, req *v1.RotateCertificateRequest) (*v1.RotateCertificateResponse, error) {
	keyType := KeyType(strings.TrimSpace(req.GetType()))
	if keyType == "" {
		keyType = KeyTypeJWT
	}
	switch keyType {
	case KeyTypeJWT, KeyTypeOIDC, KeyTypeOAuth:
	default:
		return nil, errors.BadRequest("INVALID_KEY_TYPE", "不支持的密钥类型，可选值: jwt, oidc, oauth")
	}

	alg := Algorithm(strings.TrimSpace(req.GetAlgorithm()))
	if alg == "" {
		alg = AlgorithmRS256
	}
	if keyType == KeyTypeJWT && alg != AlgorithmRS256 {
		return nil, errors.BadRequest("INVALID_ALGORITHM", "JWT 签名密钥当前仅支持 RS256")
	}

	grace := time.Duration(req.GetGracePeriodHours()) * time.Hour
	if req.GetGracePeriodHours() == 0 {
		grace = 24 * time.Hour // 默认 24 小时宽限期，保留旧公钥供已签发 Token 验签
	}

	newKey, err := uc.repo.RotateKey(middleware.SkipTenantScope(ctx), 0, keyType, alg, grace)
	if err != nil {
		return nil, err
	}

	if keyType == KeyTypeJWT && uc.tokens != nil {
		if err := uc.tokens.Reload(middleware.SkipTenantScope(ctx)); err != nil {
			uc.logger.Error("热刷新 JWT 签名密钥失败", "error", err)
			return nil, errors.InternalServer("KEY_RELOAD_FAILED", "密钥已生成但内存热刷新失败")
		}
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "certificate.rotate",
		OperationType: "CREATE",
		ResourceType:  "certificate",
		TargetType:    "certificate",
		TargetID:      newKey.KeyID,
		Representation: map[string]any{
			"type":               string(keyType),
			"algorithm":          string(alg),
			"grace_period_hours": int(grace / time.Hour),
		},
	})

	return &v1.RotateCertificateResponse{
		Certificate: convertSigningKeyToProto(newKey, true),
	}, nil
}

func (uc *CertificateUsecase) RevokeCertificateFromProto(ctx context.Context, req *v1.RevokeCertificateRequest) error {
	if req.GetId() <= 0 {
		return errors.BadRequest("INVALID_ARGUMENT", "证书 ID 不能为空")
	}
	if err := uc.repo.Revoke(middleware.SkipTenantScope(ctx), req.GetId()); err != nil {
		return err
	}
	if uc.tokens != nil {
		if err := uc.tokens.Reload(middleware.SkipTenantScope(ctx)); err != nil {
			uc.logger.Error("撤销证书后热刷新 JWT 密钥失败", "error", err)
			return errors.InternalServer("KEY_RELOAD_FAILED", "证书已撤销但内存密钥刷新失败")
		}
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "certificate.revoke",
		OperationType: "UPDATE",
		ResourceType:  "certificate",
		TargetType:    "certificate",
		TargetID:      strconv.FormatInt(req.GetId(), 10),
	})
	return nil
}

func convertSigningKeyToProto(k *SigningKey, isPrimary bool) *v1.SigningCertificate {
	item := &v1.SigningCertificate{
		Id:        k.ID,
		TenantId:  k.TenantID,
		Type:      string(k.Type),
		Algorithm: string(k.Algorithm),
		KeyId:     k.KeyID,
		PublicKey: k.PublicKeyPEM,
		Sequence:  k.Sequence,
		Status:    k.Status,
		IsActive:  k.IsActive,
		IsPrimary: isPrimary,
		CreatedAt: timestamppb.New(k.CreatedAt),
	}
	if k.ExpiresAt != nil {
		item.ExpiresAt = timestamppb.New(*k.ExpiresAt)
	}
	if k.RevokedAt != nil {
		item.RevokedAt = timestamppb.New(*k.RevokedAt)
	}
	return item
}
