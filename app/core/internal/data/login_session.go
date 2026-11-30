package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/loginsession"
	"github.com/yitter/idgenerator-go/idgen"
)

// loginSessionRepo 会话数据仓库
type loginSessionRepo struct {
	data *Data
}

// NewLoginSessionRepo 创建会话仓库实例
func NewLoginSessionRepo(data *Data) biz.LoginSessionRepo {
	return &loginSessionRepo{data: data}
}

// Create 创建会话
func (r *loginSessionRepo) Create(ctx context.Context, session *ent.LoginSession) (*ent.LoginSession, error) {
	po, err := r.data.db.LoginSession.Create().
		SetID(idgen.NextId()).
		SetUserID(session.UserID).
		SetTenantID(session.TenantID).
		SetSessionToken(session.SessionToken).
		SetDeviceInfo(session.DeviceInfo).
		SetIPAddress(session.IPAddress).
		SetUserAgent(session.UserAgent).
		SetExpiresAt(session.ExpiresAt).
		SetStatus(session.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// Get 根据会话令牌获取会话
func (r *loginSessionRepo) Get(ctx context.Context, sessionToken string) (*ent.LoginSession, error) {
	po, err := r.data.db.LoginSession.Query().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrSessionNotFound
		}
		return nil, err
	}

	// 检查会话状态
	if po.Status == biz.SessionStatusLoggedOut {
		return nil, biz.ErrSessionRevoked
	}

	// 检查是否过期
	if time.Now().After(po.ExpiresAt) {
		return nil, biz.ErrSessionExpired
	}

	return po, nil
}

// GetByID 根据 ID 获取会话
func (r *loginSessionRepo) GetByID(ctx context.Context, id int64) (*ent.LoginSession, error) {
	po, err := r.data.db.LoginSession.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrSessionNotFound
		}
		return nil, err
	}
	return po, nil
}

// ListByUser 获取用户的所有活跃会话
func (r *loginSessionRepo) ListByUser(ctx context.Context, userID int64) ([]*ent.LoginSession, error) {
	pos, err := r.data.db.LoginSession.Query().
		Where(
			loginsession.UserIDEQ(userID),
			loginsession.StatusEQ(biz.SessionStatusActive),
		).
		Order(ent.Desc(loginsession.FieldLastActiveAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

// UpdateLastActive 更新会话最后活跃时间
func (r *loginSessionRepo) UpdateLastActive(ctx context.Context, sessionToken string) error {
	return r.data.db.LoginSession.Update().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		SetLastActiveAt(time.Now()).
		Exec(ctx)
}

// Revoke 撤销会话
func (r *loginSessionRepo) Revoke(ctx context.Context, sessionToken string) error {
	return r.data.db.LoginSession.Update().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// RevokeByID 根据 ID 撤销会话
func (r *loginSessionRepo) RevokeByID(ctx context.Context, id int64) error {
	return r.data.db.LoginSession.UpdateOneID(id).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// RevokeAllByUser 撤销用户的所有会话
func (r *loginSessionRepo) RevokeAllByUser(ctx context.Context, userID int64) error {
	return r.data.db.LoginSession.Update().
		Where(
			loginsession.UserIDEQ(userID),
			loginsession.StatusEQ(biz.SessionStatusActive),
		).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// DeleteExpired 删除过期的会话
func (r *loginSessionRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.data.db.LoginSession.Delete().
		Where(loginsession.ExpiresAtLT(time.Now())).
		Exec(ctx)
	return err
}
