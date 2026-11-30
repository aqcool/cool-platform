package data

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/webauthnchallenge"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/webauthncredential"
	"github.com/aqcool/cool-platform/app/core/internal/infra/webauthn"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// WebAuthNCredentialRepo WebAuthN 凭证仓库
type WebAuthNCredentialRepo struct {
	data   *Data
	logger *log.Helper
}

// NewWebAuthNCredentialRepo 创建 WebAuthN 凭证仓库
func NewWebAuthNCredentialRepo(data *Data, logger log.Logger) *WebAuthNCredentialRepo {
	return &WebAuthNCredentialRepo{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建凭证
func (r *WebAuthNCredentialRepo) Create(ctx context.Context, cred *ent.WebauthnCredential) (*ent.WebauthnCredential, error) {
	if cred.ID == 0 {
		cred.ID = idgen.NextId()
	}
	now := time.Now()
	create := r.data.db.WebauthnCredential.Create().
		SetID(cred.ID).
		SetUserID(cred.UserID).
		SetCredentialID(cred.CredentialID).
		SetPublicKey(cred.PublicKey).
		SetSignCount(cred.SignCount).
		SetAaguid(cred.Aaguid).
		SetCredentialType(cred.CredentialType).
		SetFlags(cred.Flags).
		SetStatus(cred.Status).
		SetCreatedAt(now).
		SetUpdatedAt(now)

	// Optional fields
	if len(cred.Transports) > 0 {
		create.SetTransports(cred.Transports)
	}
	if cred.DisplayName != nil {
		create.SetDisplayName(*cred.DisplayName)
	}
	if cred.LastUsedAt != nil {
		create.SetLastUsedAt(*cred.LastUsedAt)
	}

	return create.Save(ctx)
}

// FindByCredentialID 根据 WebAuthN 凭证ID查找
func (r *WebAuthNCredentialRepo) FindByCredentialID(ctx context.Context, credentialID string) (*ent.WebauthnCredential, error) {
	return r.data.db.WebauthnCredential.Query().
		Where(webauthncredential.CredentialIDEQ(credentialID)).
		Only(ctx)
}

// FindByUserAndCredentialID 根据用户ID和凭证ID查找
func (r *WebAuthNCredentialRepo) FindByUserAndCredentialID(ctx context.Context, userID int64, credentialID string) (*ent.WebauthnCredential, error) {
	return r.data.db.WebauthnCredential.Query().
		Where(
			webauthncredential.UserIDEQ(userID),
			webauthncredential.CredentialIDEQ(credentialID),
		).
		Only(ctx)
}

// ListByUserID 列出用户所有凭证
func (r *WebAuthNCredentialRepo) ListByUserID(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error) {
	return r.data.db.WebauthnCredential.Query().
		Where(webauthncredential.UserIDEQ(userID)).
		Order(ent.Desc(webauthncredential.FieldCreatedAt)).
		All(ctx)
}

// UpdateSignCount 更新签名计数
func (r *WebAuthNCredentialRepo) UpdateSignCount(ctx context.Context, id int64, signCount int64) error {
	return r.data.db.WebauthnCredential.UpdateOneID(id).
		SetSignCount(signCount).
		SetLastUsedAt(time.Now()).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// UpdateStatus 更新状态
func (r *WebAuthNCredentialRepo) UpdateStatus(ctx context.Context, id int64, status int32) error {
	return r.data.db.WebauthnCredential.UpdateOneID(id).
		SetStatus(status).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// UpdateDisplayName 更新展示名称
func (r *WebAuthNCredentialRepo) UpdateDisplayName(ctx context.Context, id int64, displayName string) error {
	return r.data.db.WebauthnCredential.UpdateOneID(id).
		SetDisplayName(displayName).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// Delete 删除凭证
func (r *WebAuthNCredentialRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.WebauthnCredential.DeleteOneID(id).Exec(ctx)
}

// DeleteByUser 删除用户所有凭证
func (r *WebAuthNCredentialRepo) DeleteByUser(ctx context.Context, userID int64) error {
	_, err := r.data.db.WebauthnCredential.Delete().
		Where(webauthncredential.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

// WebAuthNChallengeRepo WebAuthN 挑战仓库
type WebAuthNChallengeRepo struct {
	data   *Data
	logger *log.Helper
}

// NewWebAuthNChallengeRepo 创建 WebAuthN 挑战仓库
func NewWebAuthNChallengeRepo(data *Data, logger log.Logger) *WebAuthNChallengeRepo {
	return &WebAuthNChallengeRepo{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建挑战
func (r *WebAuthNChallengeRepo) Create(ctx context.Context, challenge *ent.WebauthnChallenge) (*ent.WebauthnChallenge, error) {
	if challenge.ID == 0 {
		challenge.ID = idgen.NextId()
	}
	return r.data.db.WebauthnChallenge.Create().
		SetID(challenge.ID).
		SetUserID(challenge.UserID).
		SetNillableSessionID(challenge.SessionID).
		SetChallengeType(challenge.ChallengeType).
		SetChallenge(challenge.Challenge).
		SetSessionData(challenge.SessionData).
		SetUserVerification(challenge.UserVerification).
		SetNillableAuthenticatorSelection(challenge.AuthenticatorSelection).
		SetResidentKey(challenge.ResidentKey).
		SetNillableOrigin(challenge.Origin).
		SetStatus(challenge.Status).
		SetExpiresAt(challenge.ExpiresAt).
		SetCreatedAt(time.Now()).
		Save(ctx)
}

// FindByChallenge 根据挑战值查找
func (r *WebAuthNChallengeRepo) FindByChallenge(ctx context.Context, challenge string) (*ent.WebauthnChallenge, error) {
	return r.data.db.WebauthnChallenge.Query().
		Where(webauthnchallenge.ChallengeEQ(challenge)).
		Only(ctx)
}

// FindByID 根据ID查找
func (r *WebAuthNChallengeRepo) FindByID(ctx context.Context, id int64) (*ent.WebauthnChallenge, error) {
	return r.data.db.WebauthnChallenge.Query().
		Where(webauthnchallenge.IDEQ(id)).
		Only(ctx)
}

// MarkCompleted 标记为已完成
func (r *WebAuthNChallengeRepo) MarkCompleted(ctx context.Context, id int64) error {
	return r.data.db.WebauthnChallenge.UpdateOneID(id).
		SetStatus("completed").
		SetCompletedAt(time.Now()).
		Exec(ctx)
}

// MarkExpired 标记为已过期
func (r *WebAuthNChallengeRepo) MarkExpired(ctx context.Context, id int64) error {
	return r.data.db.WebauthnChallenge.UpdateOneID(id).
		SetStatus("expired").
		Exec(ctx)
}

// DeleteExpired 清理过期挑战
func (r *WebAuthNChallengeRepo) DeleteExpired(ctx context.Context) (int, error) {
	return r.data.db.WebauthnChallenge.Delete().
		Where(
			webauthnchallenge.ExpiresAtLT(time.Now()),
			webauthnchallenge.StatusEQ("pending"),
		).
		Exec(ctx)
}

// ==================== 类型转换函数 ====================

// CredentialToModel 转换 ent 凭证到 webauthn 模型
func CredentialToModel(cred *ent.WebauthnCredential) *webauthn.Credential {
	model := &webauthn.Credential{
		ID:              cred.ID,
		UserID:          cred.UserID,
		CredentialID:    cred.CredentialID,
		PublicKey:       cred.PublicKey,
		SignCount:       cred.SignCount,
		AAGUID:          cred.Aaguid,
		CredentialType:  cred.CredentialType,
		Transports:      cred.Transports,
		Flags:           cred.Flags,
		Status:          cred.Status,
		LastUsedAt:      cred.LastUsedAt,
		CreatedAt:       cred.CreatedAt,
		UpdatedAt:       cred.UpdatedAt,
	}
	if cred.DisplayName != nil {
		model.DisplayName = *cred.DisplayName
	}
	return model
}

// CredentialsToModels 批量转换
func CredentialsToModels(creds []*ent.WebauthnCredential) []*webauthn.Credential {
	result := make([]*webauthn.Credential, len(creds))
	for i, c := range creds {
		result[i] = CredentialToModel(c)
	}
	return result
}

// ParseAttestationResponse 解析认证器响应
func ParseAttestationResponse(attestationObjectBase64 string) (*webauthn.AttestationResponse, error) {
	data, err := base64.RawURLEncoding.DecodeString(attestationObjectBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode attestation object: %w", err)
	}

	var response webauthn.AttestationResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse attestation object: %w", err)
	}

	return &response, nil
}

// ParseClientData 解析客户端数据
func ParseClientData(clientDataJSONBase64 string) (*webauthn.ClientData, error) {
	data, err := base64.RawURLEncoding.DecodeString(clientDataJSONBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode client data: %w", err)
	}

	var clientData webauthn.ClientData
	if err := json.Unmarshal(data, &clientData); err != nil {
		return nil, fmt.Errorf("failed to parse client data: %w", err)
	}

	return &clientData, nil
}