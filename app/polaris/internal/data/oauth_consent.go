package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthconsent"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

// OAuthConsentRepo OAuth 授权记录仓库
type OAuthConsentRepo struct {
	data *Data
}

// NewOAuthConsentRepo 创建 OAuth 授权记录仓库
func NewOAuthConsentRepo(data *Data) biz.OAuthConsentRepo {
	return &OAuthConsentRepo{data: data}
}

// Create 创建授权记录
func (r *OAuthConsentRepo) Create(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error) {
	po, err := r.data.db.OAuthConsent.Create().
		SetID(idgen.NextId()).
		SetUserID(consent.UserID).
		SetClientID(consent.ClientID).
		SetScopes(consent.Scopes).
		SetRemember(consent.Remember).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return po, nil
}

// Update 更新授权记录
func (r *OAuthConsentRepo) Update(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error) {
	update := r.data.db.OAuthConsent.UpdateOneID(consent.ID)

	if len(consent.Scopes) > 0 {
		update.SetScopes(consent.Scopes)
	}
	update.SetRemember(consent.Remember)

	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Delete 删除授权记录
func (r *OAuthConsentRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.OAuthConsent.DeleteOneID(id).Exec(ctx)
}

// FindByID 根据 ID 查询授权记录
func (r *OAuthConsentRepo) FindByID(ctx context.Context, id int64) (*ent.OAuthConsent, error) {
	po, err := r.data.db.OAuthConsent.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("OAUTH_CONSENT_NOT_FOUND", "OAuth 授权记录不存在")
		}
		return nil, err
	}
	return po, nil
}

// FindByUserAndClient 根据用户ID和客户端ID查询授权记录
func (r *OAuthConsentRepo) FindByUserAndClient(ctx context.Context, userID int64, clientID string) (*ent.OAuthConsent, error) {
	po, err := r.data.db.OAuthConsent.Query().
		Where(
			oauthconsent.UserIDEQ(userID),
			oauthconsent.ClientIDEQ(clientID),
		).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil // 未找到记录返回 nil（不报错）
		}
		return nil, err
	}

	return po, nil
}

// ListByUserID 列出用户的所有授权记录
func (r *OAuthConsentRepo) ListByUserID(ctx context.Context, userID int64) ([]*ent.OAuthConsent, error) {
	pos, err := r.data.db.OAuthConsent.Query().
		Where(oauthconsent.UserIDEQ(userID)).
		Order(ent.Desc(oauthconsent.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	consents := make([]*ent.OAuthConsent, 0, len(pos))
	for _, po := range pos {
		consents = append(consents, po)
	}

	return consents, nil
}

// ListByClientID 列出指定客户端的所有授权记录
func (r *OAuthConsentRepo) ListByClientID(ctx context.Context, clientID string) ([]*ent.OAuthConsent, error) {
	pos, err := r.data.db.OAuthConsent.Query().
		Where(oauthconsent.ClientIDEQ(clientID)).
		Order(ent.Desc(oauthconsent.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	consents := make([]*ent.OAuthConsent, 0, len(pos))
	for _, po := range pos {
		consents = append(consents, po)
	}

	return consents, nil
}

// DeleteByUserAndClient 删除用户对特定客户端的授权
func (r *OAuthConsentRepo) DeleteByUserAndClient(ctx context.Context, userID int64, clientID string) error {
	_, err := r.data.db.OAuthConsent.Delete().
		Where(
			oauthconsent.UserIDEQ(userID),
			oauthconsent.ClientIDEQ(clientID),
		).
		Exec(ctx)

	return err
}

// DeleteExpired 删除过期的授权记录（不记住的授权）
func (r *OAuthConsentRepo) DeleteExpired(ctx context.Context, before time.Time) (int, error) {
	// 删除创建时间早于指定时间且不记住的授权
	return r.data.db.OAuthConsent.Delete().
		Where(
			oauthconsent.CreatedAtLT(before),
			oauthconsent.RememberEQ(false),
		).
		Exec(ctx)
}
