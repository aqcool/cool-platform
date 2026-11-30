package biz

import (
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// OAuthConsentRepo OAuth 授权记录仓库接口
type OAuthConsentRepo interface {
	Create(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error)
	Update(ctx context.Context, consent *ent.OAuthConsent) (*ent.OAuthConsent, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthConsent, error)
	FindByUserAndClient(ctx context.Context, userID int64, clientID string) (*ent.OAuthConsent, error)
	ListByUserID(ctx context.Context, userID int64) ([]*ent.OAuthConsent, error)
	DeleteByUserAndClient(ctx context.Context, userID int64, clientID string) error
	DeleteExpired(ctx context.Context, before time.Time) (int, error)
}

// OAuthConsentUsecase OAuth 授权记录业务逻辑
type OAuthConsentUsecase struct {
	consentRepo OAuthConsentRepo
	log         *log.Helper
}

// NewOAuthConsentUsecase 创建 OAuth 授权记录业务逻辑
func NewOAuthConsentUsecase(consentRepo OAuthConsentRepo, logger log.Logger) *OAuthConsentUsecase {
	return &OAuthConsentUsecase{
		consentRepo: consentRepo,
		log:         log.NewHelper(logger),
	}
}

// CreateConsent 创建授权记录
func (uc *OAuthConsentUsecase) CreateConsent(ctx context.Context, userID int64, clientID string, scopes []string, remember bool) (*ent.OAuthConsent, error) {
	consent := &ent.OAuthConsent{
		UserID:   userID,
		ClientID: clientID,
		Scopes:   scopes,
		Remember: remember,
	}

	return uc.consentRepo.Create(ctx, consent)
}

// UpdateConsent 更新授权记录
func (uc *OAuthConsentUsecase) UpdateConsent(ctx context.Context, id int64, scopes []string, remember bool) (*ent.OAuthConsent, error) {
	consent := &ent.OAuthConsent{
		ID:       id,
		Scopes:   scopes,
		Remember: remember,
	}

	return uc.consentRepo.Update(ctx, consent)
}

// DeleteConsent 删除授权记录
func (uc *OAuthConsentUsecase) DeleteConsent(ctx context.Context, id int64) error {
	return uc.consentRepo.Delete(ctx, id)
}

// GetConsent 获取授权记录
func (uc *OAuthConsentUsecase) GetConsent(ctx context.Context, id int64) (*ent.OAuthConsent, error) {
	return uc.consentRepo.FindByID(ctx, id)
}

// GetConsentByUserAndClient 获取用户对客户端的授权记录
func (uc *OAuthConsentUsecase) GetConsentByUserAndClient(ctx context.Context, userID int64, clientID string) (*ent.OAuthConsent, error) {
	return uc.consentRepo.FindByUserAndClient(ctx, userID, clientID)
}

// ListUserConsents 列出用户的所有授权记录
func (uc *OAuthConsentUsecase) ListUserConsents(ctx context.Context, userID int64) ([]*ent.OAuthConsent, error) {
	return uc.consentRepo.ListByUserID(ctx, userID)
}

// RevokeConsent 撤销用户对客户端的授权
func (uc *OAuthConsentUsecase) RevokeConsent(ctx context.Context, userID int64, clientID string) error {
	return uc.consentRepo.DeleteByUserAndClient(ctx, userID, clientID)
}

// CheckConsent 检查用户是否已授权客户端
// 返回：已授权的 scope 列表，是否需要重新授权
func (uc *OAuthConsentUsecase) CheckConsent(ctx context.Context, userID int64, clientID string, requestedScopes []string) ([]string, bool, error) {
	// 查询授权记录
	consent, err := uc.consentRepo.FindByUserAndClient(ctx, userID, clientID)
	if err != nil {
		return nil, true, err
	}

	// 无授权记录，需要授权
	if consent == nil {
		return nil, true, nil
	}

	// 检查授权范围是否覆盖请求范围
	authorizedScopes := consent.Scopes
	needNewConsent := false

	// 检查请求的 scope 是否都已授权
	for _, reqScope := range requestedScopes {
		found := false
		for _, authScope := range authorizedScopes {
			if reqScope == authScope {
				found = true
				break
			}
		}
		if !found {
			needNewConsent = true
			break
		}
	}

	// 如果需要新的授权且用户选择了记住，则更新授权范围
	if needNewConsent && consent.Remember {
		// 合并授权范围
		newScopes := mergeScopes(authorizedScopes, requestedScopes)
		_, err = uc.consentRepo.Update(ctx, &ent.OAuthConsent{
			ID:     consent.ID,
			Scopes: newScopes,
		})
		if err != nil {
			return nil, true, err
		}
		return newScopes, false, nil
	}

	// 如果不需要新授权，返回已授权的范围
	if !needNewConsent {
		return authorizedScopes, false, nil
	}

	// 需要重新授权
	return nil, true, nil
}

// mergeScopes 合并授权范围（去重）
func mergeScopes(scopes1, scopes2 []string) []string {
	scopeMap := make(map[string]bool)
	for _, scope := range scopes1 {
		scopeMap[scope] = true
	}
	for _, scope := range scopes2 {
		scopeMap[scope] = true
	}

	result := make([]string, 0, len(scopeMap))
	for scope := range scopeMap {
		result = append(result, scope)
	}
	return result
}

// CleanupExpiredConsents 清理过期的授权记录
func (uc *OAuthConsentUsecase) CleanupExpiredConsents(ctx context.Context, days int) (int, error) {
	before := time.Now().AddDate(0, 0, -days)
	return uc.consentRepo.DeleteExpired(ctx, before)
}