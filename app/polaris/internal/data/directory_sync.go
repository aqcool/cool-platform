package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/directorysynclog"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/scimtoken"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type directorySyncRepo struct {
	data *Data
}

func NewDirectorySyncRepo(data *Data) biz.DirectorySyncRepo {
	return &directorySyncRepo{data: data}
}

func (r *directorySyncRepo) ListScimTokens(ctx context.Context, tenantID int64) ([]*ent.ScimToken, error) {
	return r.data.db.ScimToken.Query().
		Where(scimtoken.TenantIDEQ(tenantID)).
		Order(ent.Desc(scimtoken.FieldCreatedAt)).
		All(ctx)
}

func (r *directorySyncRepo) CreateScimToken(ctx context.Context, tok *ent.ScimToken) (*ent.ScimToken, error) {
	return r.data.db.ScimToken.Create().
		SetID(idgen.NextId()).
		SetTenantID(tok.TenantID).
		SetName(tok.Name).
		SetTokenPrefix(tok.TokenPrefix).
		SetTokenHash(tok.TokenHash).
		SetScopes(tok.Scopes).
		SetNillableExpiresAt(tok.ExpiresAt).
		SetStatus(tok.Status).
		SetCreatedBy(tok.CreatedBy).
		Save(ctx)
}

func (r *directorySyncRepo) FindScimTokenByHash(ctx context.Context, hash string) (*ent.ScimToken, error) {
	po, err := r.data.db.ScimToken.Query().
		Where(
			scimtoken.TokenHashEQ(hash),
			scimtoken.StatusEQ(1),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.Unauthorized("INVALID_SCIM_TOKEN", "SCIM 令牌无效或已撤销")
		}
		return nil, err
	}
	return po, nil
}

func (r *directorySyncRepo) TouchScimToken(ctx context.Context, id int64) error {
	now := time.Now()
	_, err := r.data.db.ScimToken.UpdateOneID(id).
		SetLastUsedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	return err
}

func (r *directorySyncRepo) RevokeScimToken(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.ScimToken.Update().
		Where(
			scimtoken.IDEQ(id),
			scimtoken.TenantIDEQ(tenantID),
		).
		SetStatus(2).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	return err
}

func (r *directorySyncRepo) CreateSyncLog(ctx context.Context, log *ent.DirectorySyncLog) (*ent.DirectorySyncLog, error) {
	return r.data.db.DirectorySyncLog.Create().
		SetID(idgen.NextId()).
		SetTenantID(log.TenantID).
		SetProviderID(log.ProviderID).
		SetTrigger(log.Trigger).
		SetStatus(log.Status).
		SetUsersCreated(log.UsersCreated).
		SetUsersUpdated(log.UsersUpdated).
		SetUsersDisabled(log.UsersDisabled).
		SetGroupsSynced(log.GroupsSynced).
		SetErrorSummary(log.ErrorSummary).
		SetStartedAt(log.StartedAt).
		SetNillableFinishedAt(log.FinishedAt).
		Save(ctx)
}

func (r *directorySyncRepo) ListSyncLogs(ctx context.Context, tenantID, providerID int64, page, pageSize int) ([]*ent.DirectorySyncLog, int, error) {
	q := r.data.db.DirectorySyncLog.Query().
		Where(directorysynclog.TenantIDEQ(tenantID))
	if providerID > 0 {
		q = q.Where(directorysynclog.ProviderIDEQ(providerID))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	items, err := q.Order(ent.Desc(directorysynclog.FieldStartedAt)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
