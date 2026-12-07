package data

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webauthncredential"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
)

const webAuthnSessionPrefix = "webauthn:session:"

type webAuthNRepo struct {
	data   *Data
	logger *slog.Logger
}

// NewWebAuthNRepo 创建 WebAuthN 凭证与 Redis 会话挑战仓储。
func NewWebAuthNRepo(data *Data, logger *slog.Logger) biz.WebAuthNRepo {
	return &webAuthNRepo{
		data:   data,
		logger: logger,
	}
}

func (r *webAuthNRepo) CreateCredential(ctx context.Context, cred *ent.WebauthnCredential) (*ent.WebauthnCredential, error) {
	if cred.ID == 0 {
		cred.ID = idgen.NextId()
	}
	now := time.Now()
	create := r.data.db.WebauthnCredential.Create().
		SetID(cred.ID).
		SetTenantID(cred.TenantID).
		SetUserID(cred.UserID).
		SetCredentialID(cred.CredentialID).
		SetPublicKey(cred.PublicKey).
		SetSignCount(cred.SignCount).
		SetAaguid(cred.Aaguid).
		SetAttestationType(cred.AttestationType).
		SetCredentialType(cred.CredentialType).
		SetFlags(cred.Flags).
		SetStatus(cred.Status).
		SetCreatedAt(now).
		SetUpdatedAt(now)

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

func (r *webAuthNRepo) FindCredentialByID(ctx context.Context, id int64) (*ent.WebauthnCredential, error) {
	po, err := r.data.db.WebauthnCredential.Query().
		Where(webauthncredential.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrCredentialNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *webAuthNRepo) FindCredentialByCredentialID(ctx context.Context, credentialID string) (*ent.WebauthnCredential, error) {
	po, err := r.data.db.WebauthnCredential.Query().
		Where(webauthncredential.CredentialIDEQ(credentialID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrCredentialNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *webAuthNRepo) ListCredentialsByUserID(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error) {
	return r.data.db.WebauthnCredential.Query().
		Where(webauthncredential.UserIDEQ(userID)).
		Order(ent.Desc(webauthncredential.FieldCreatedAt)).
		All(ctx)
}

func (r *webAuthNRepo) UpdateCredentialUsage(ctx context.Context, id int64, signCount int64, flags int32) error {
	now := time.Now()
	return r.data.db.WebauthnCredential.UpdateOneID(id).
		SetSignCount(signCount).
		SetFlags(flags).
		SetLastUsedAt(now).
		SetUpdatedAt(now).
		Exec(ctx)
}

func (r *webAuthNRepo) UpdateCredentialDisplayName(ctx context.Context, id int64, displayName string) error {
	return r.data.db.WebauthnCredential.UpdateOneID(id).
		SetDisplayName(displayName).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

func (r *webAuthNRepo) DeleteCredential(ctx context.Context, id int64) error {
	return r.data.db.WebauthnCredential.DeleteOneID(id).Exec(ctx)
}

func (r *webAuthNRepo) DeleteCredentialsByUser(ctx context.Context, userID int64) error {
	_, err := r.data.db.WebauthnCredential.Delete().
		Where(webauthncredential.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

func (r *webAuthNRepo) SaveSession(ctx context.Context, challengeID string, payload []byte, ttl time.Duration) error {
	if r.data.redis == nil {
		return errors.New("redis client unavailable")
	}
	return r.data.redis.Set(ctx, webAuthnSessionPrefix+challengeID, payload, ttl).Err()
}

func (r *webAuthNRepo) ConsumeSession(ctx context.Context, challengeID string) ([]byte, error) {
	if r.data.redis == nil {
		return nil, errors.New("redis client unavailable")
	}
	data, err := r.data.redis.GetDel(ctx, webAuthnSessionPrefix+challengeID).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, biz.ErrChallengeInvalid
		}
		return nil, err
	}
	return data, nil
}
