package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/authhook"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type authHookRepo struct {
	data   *Data
	aesKey string
}

func NewAuthHookRepo(data *Data, auth *conf.Auth) biz.AuthHookRepo {
	aesKey := ""
	if auth != nil {
		aesKey = auth.AesKey
	}
	return &authHookRepo{data: data, aesKey: aesKey}
}

func (r *authHookRepo) List(ctx context.Context, tenantID int64) ([]*ent.AuthHook, error) {
	items, err := r.data.db.AuthHook.Query().
		Where(authhook.TenantIDEQ(tenantID)).
		Order(ent.Asc(authhook.FieldPriority), ent.Asc(authhook.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		it.Secret = decryptAtRest(it.Secret, r.aesKey)
	}
	return items, nil
}

func (r *authHookRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.AuthHook, error) {
	po, err := r.data.db.AuthHook.Query().
		Where(
			authhook.IDEQ(id),
			authhook.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("AUTH_HOOK_NOT_FOUND", "登录管道 Hook 不存在")
		}
		return nil, err
	}
	po.Secret = decryptAtRest(po.Secret, r.aesKey)
	return po, nil
}

func (r *authHookRepo) Create(ctx context.Context, h *ent.AuthHook) (*ent.AuthHook, error) {
	encSecret, err := encryptAtRest(h.Secret, r.aesKey)
	if err != nil {
		return nil, err
	}
	po, err := r.data.db.AuthHook.Create().
		SetID(idgen.NextId()).
		SetTenantID(h.TenantID).
		SetName(h.Name).
		SetTrigger(h.Trigger).
		SetURL(h.URL).
		SetSecret(encSecret).
		SetTimeoutMs(h.TimeoutMs).
		SetFailPolicy(h.FailPolicy).
		SetPriority(h.Priority).
		SetStatus(h.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	po.Secret = h.Secret
	return po, nil
}

func (r *authHookRepo) Update(ctx context.Context, h *ent.AuthHook) (*ent.AuthHook, error) {
	po, err := r.data.db.AuthHook.UpdateOneID(h.ID).
		SetName(h.Name).
		SetURL(h.URL).
		SetTimeoutMs(h.TimeoutMs).
		SetFailPolicy(h.FailPolicy).
		SetPriority(h.Priority).
		SetStatus(h.Status).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	po.Secret = decryptAtRest(po.Secret, r.aesKey)
	return po, nil
}

func (r *authHookRepo) Delete(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.AuthHook.Delete().
		Where(
			authhook.IDEQ(id),
			authhook.TenantIDEQ(tenantID),
		).
		Exec(ctx)
	return err
}
