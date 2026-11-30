package data

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauth"
	"github.com/yitter/idgenerator-go/idgen"
)

// oauthRepo OAuth仓库实现
type oauthRepo struct {
	data *Data
}

// NewOAuthRepo 创建OAuth仓库
func NewOAuthRepo(data *Data) biz.OAuthRepo {
	return &oauthRepo{data: data}
}

// FindByOAuth 根据OAuth信息查找
func (r *oauthRepo) FindByOAuth(ctx context.Context, provider string, openID string) (*ent.Oauth, error) {
	o, err := r.data.db.Oauth.Query().
		Where(
			oauth.OauthClientEQ(provider),
			oauth.OauthOpenidEQ(openID),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return o, nil
}

// FindByAccountID 根据账号ID查找
func (r *oauthRepo) FindByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error) {
	return r.data.db.Oauth.Query().
		Where(oauth.AccountIDEQ(accountID)).
		All(ctx)
}

// Create 创建OAuth绑定
func (r *oauthRepo) Create(ctx context.Context, oauthEnt *ent.Oauth) error {
	now := time.Now()
	_, err := r.data.db.Oauth.Create().
		SetID(idgen.NextId()).
		SetAccountID(oauthEnt.AccountID).
		SetUnionid(oauthEnt.Unionid).
		SetOauthClient(oauthEnt.OauthClient).
		SetOauthOpenid(oauthEnt.OauthOpenid).
		SetNickname(oauthEnt.Nickname).
		SetStatus(oauthEnt.Status).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	return err
}

// DeleteByAccountAndProvider 根据账号和提供商删除绑定
func (r *oauthRepo) DeleteByAccountAndProvider(ctx context.Context, accountID int64, provider string) error {
	_, err := r.data.db.Oauth.Delete().
		Where(
			oauth.AccountIDEQ(accountID),
			oauth.OauthClientEQ(provider),
		).
		Exec(ctx)
	return err
}

// ListByAccountID 获取账号的OAuth绑定列表
func (r *oauthRepo) ListByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error) {
	return r.data.db.Oauth.Query().
		Where(oauth.AccountIDEQ(accountID)).
		All(ctx)
}

// CreateAccountWithBinding 在事务中创建账户和OAuth绑定
func (r *oauthRepo) CreateAccountWithBinding(ctx context.Context, account *ent.Account, oauthBinding *ent.Oauth) (*ent.Account, *ent.Oauth, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	// 1. 创建账户
	accountID := idgen.NextId()
	accountPO, err := tx.Account.Create().
		SetID(accountID).
		SetTenantID(account.TenantID).
		SetUsername(account.Username).
		SetName(account.Name).
		SetRealName(account.RealName).
		SetEmail(account.Email).
		SetMobile(account.Mobile).
		SetAvatar(account.Avatar).
		SetAccess(account.Access).
		SetPasswordHash(account.PasswordHash).
		SetSalt(account.Salt).
		SetStatus(account.Status).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, nil, err
	}

	// 2. 创建 OAuth 绑定
	now := time.Now()
	oauthPO, err := tx.Oauth.Create().
		SetID(idgen.NextId()).
		SetAccountID(accountPO.ID).
		SetUnionid(oauthBinding.Unionid).
		SetOauthClient(oauthBinding.OauthClient).
		SetOauthOpenid(oauthBinding.OauthOpenid).
		SetNickname(oauthBinding.Nickname).
		SetStatus(oauthBinding.Status).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	return accountPO, oauthPO, nil
}

// StoreOAuthState 存储 OAuth state 到 Redis（10分钟过期）
// userID=0 表示登录场景，否则表示绑定场景
func (r *oauthRepo) StoreOAuthState(ctx context.Context, state string, userID int64, provider string) error {
	key := fmt.Sprintf("oauth:state:%s", state)
	value := fmt.Sprintf("%d:%s", userID, provider)
	return r.data.redis.Set(ctx, key, value, 10*time.Minute).Err()
}

// VerifyOAuthState 验证并删除 state，返回是否有效
func (r *oauthRepo) VerifyOAuthState(ctx context.Context, state string, userID int64, provider string) (bool, error) {
	key := fmt.Sprintf("oauth:state:%s", state)
	value, err := r.data.redis.Get(ctx, key).Result()
	if err != nil {
		return false, nil // state 不存在或已过期
	}

	// 删除已使用的 state
	r.data.redis.Del(ctx, key)

	// 解析验证
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 {
		return false, nil
	}

	storedUserID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return false, nil
	}
	storedProvider := parts[1]

	// 登录场景：userID=0，只验证 provider
	// 绑定场景：验证 userID 和 provider
	if userID == 0 {
		return storedProvider == provider, nil
	}
	return storedUserID == userID && storedProvider == provider, nil
}