package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	pkgsaml "github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	crewjamsaml "github.com/crewjam/saml"
	"github.com/go-kratos/kratos/v2/log"
)

// SAMLAuthUsecase SAML 认证业务逻辑
type SAMLAuthUsecase struct {
	providerRepo SAMLProviderRepo
	bindingRepo  SAMLBindingRepo
	accountRepo  AccountRepo
	samlService  *pkgsaml.SAMLService
	log          *log.Helper
}

// NewSAMLAuthUsecase 创建 SAML 认证业务逻辑
func NewSAMLAuthUsecase(
	providerRepo SAMLProviderRepo,
	bindingRepo SAMLBindingRepo,
	accountRepo AccountRepo,
	samlService *pkgsaml.SAMLService,
	logger log.Logger,
) *SAMLAuthUsecase {
	return &SAMLAuthUsecase{
		providerRepo: providerRepo,
		bindingRepo:  bindingRepo,
		accountRepo:  accountRepo,
		samlService:  samlService,
		log:          log.NewHelper(logger),
	}
}

// InitiateSSO 发起 SSO 登录
func (uc *SAMLAuthUsecase) InitiateSSO(ctx context.Context, providerID int64, relayState string) (string, error) {
	return uc.samlService.InitiateSSO(ctx, providerID, relayState)
}

// HandleACS 处理 ACS 响应
// tenantID: URL 参数传入的 tenantID，为 0 时使用 Provider 配置的 tenantID
func (uc *SAMLAuthUsecase) HandleACS(ctx context.Context, response *crewjamsaml.Response, tenantID int64) (*auth.Auth, error) {
	// 处理 SAML Response
	session, err := uc.samlService.ProcessResponse(ctx, response)
	if err != nil {
		return nil, err
	}

	// 提取 Assertion
	if response.Assertion == nil {
		return nil, pkgsaml.ErrInvalidSAMLResponse
	}

	assertion := response.Assertion

	// 获取 Provider 信息
	provider, err := uc.providerRepo.FindByID(ctx, session.ProviderID)
	if err != nil {
		return nil, err
	}

	// 使用 Provider 配置的 tenantID 作为默认值
	if tenantID <= 0 {
		tenantID = provider.TenantID
	}
	if tenantID <= 0 {
		return nil, fmt.Errorf("missing tenant_id: provider has no tenant configured and no tenant_id provided")
	}

	// 解析属性映射
	mapping, err := pkgsaml.ParseAttributeMapping(provider.AttributeMapping)
	if err != nil {
		mapping = &pkgsaml.DefaultAttributeMapping
	}

	// 映射属性
	attributes, err := pkgsaml.MapAttributes(assertion, mapping)
	if err != nil {
		return nil, err
	}

	// 查找或创建用户及绑定
	user, err := uc.findOrCreateUserWithBinding(ctx, session, attributes, tenantID, provider.ID)
	if err != nil {
		return nil, err
	}

	// 构建 Auth 结构
	authInfo := &auth.Auth{
		UserID:   user.ID,
		TenantID: tenantID,
	}

	return authInfo, nil
}

// findOrCreateUserWithBinding 查找用户或创建用户和绑定（使用事务）
func (uc *SAMLAuthUsecase) findOrCreateUserWithBinding(ctx context.Context, session *pkgsaml.SAMLSession, attributes *pkgsaml.UserAttributes, tenantID int64, providerID int64) (*ent.Account, error) {
	// 1. 先检查是否已有 SAML 绑定
	existingBinding, err := uc.bindingRepo.FindByProviderAndNameID(ctx, providerID, session.NameID)
	if err == nil && existingBinding != nil {
		// 已有绑定，直接返回用户
		return uc.accountRepo.FindByID(ctx, existingBinding.UserID)
	}

	// 2. 尝试根据邮箱查找已有用户
	var existingUser *ent.Account
	if attributes.Email != "" {
		existingUser, err = uc.accountRepo.FindByEmail(ctx, attributes.Email)
		if err != nil && !isNotFoundError(err) {
			return nil, err
		}
	}

	// 3. 如果找到已有用户，创建绑定并返回
	if existingUser != nil {
		// 更新用户属性
		existingUser = uc.updateUserFields(existingUser, attributes)
		if _, err := uc.accountRepo.UpdateAccount(ctx, existingUser); err != nil {
			return nil, err
		}
		// 创建绑定
		newBinding := &ent.SAMLBinding{
			UserID:       existingUser.ID,
			ProviderID:   providerID,
			TenantID:     tenantID,
			NameID:       session.NameID,
			SessionIndex: session.SessionIndex,
			Attributes:   session.Attributes,
		}
		if _, err := uc.bindingRepo.Create(ctx, newBinding); err != nil {
			return nil, err
		}
		return existingUser, nil
	}

	// 4. 没有找到已有用户，在事务中创建新用户和绑定
	newUser := uc.prepareSAMLUser(session.NameID, attributes, tenantID)
	newBinding := &ent.SAMLBinding{
		ProviderID:   providerID,
		TenantID:     tenantID,
		NameID:       session.NameID,
		SessionIndex: session.SessionIndex,
		Attributes:   session.Attributes,
	}

	user, _, err := uc.bindingRepo.CreateAccountWithSAMLBinding(ctx, newUser, newBinding)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// prepareSAMLUser 准备 SAML 用户数据（不执行创建）
func (uc *SAMLAuthUsecase) prepareSAMLUser(nameID string, attributes *pkgsaml.UserAttributes, tenantID int64) *ent.Account {
	username := attributes.Email
	if username == "" {
		username = nameID
	}

	name := attributes.DisplayName
	if attributes.FirstName != "" && attributes.LastName != "" {
		name = attributes.FirstName + " " + attributes.LastName
	} else if attributes.Name != "" {
		name = attributes.Name
	}

	return &ent.Account{
		TenantID: tenantID,
		Username: username,
		Email:    attributes.Email,
		Name:     name,
		Mobile:   attributes.Phone,
		Status:   1, // 默认启用
	}
}

// updateUserFields 更新用户字段
func (uc *SAMLAuthUsecase) updateUserFields(user *ent.Account, attributes *pkgsaml.UserAttributes) *ent.Account {
	if attributes.Email != "" {
		user.Email = attributes.Email
	}
	if attributes.Phone != "" {
		user.Mobile = attributes.Phone
	}
	if attributes.DisplayName != "" {
		user.Name = attributes.DisplayName
	} else if attributes.FirstName != "" && attributes.LastName != "" {
		user.Name = attributes.FirstName + " " + attributes.LastName
	} else if attributes.Name != "" {
		user.Name = attributes.Name
	}
	return user
}

// isNotFoundError 检查是否为未找到错误
func isNotFoundError(err error) bool {
	return err == ErrAccountNotFound || ent.IsNotFound(err)
}

// createOrGetUser 创建或获取用户（使用数据库约束 + 重试处理并发）
func (uc *SAMLAuthUsecase) createOrGetUser(ctx context.Context, nameID string, attributes *pkgsaml.UserAttributes, tenantID int64) (*ent.Account, error) {
	// 首先尝试查找已有用户
	if attributes.Email != "" {
		user, err := uc.accountRepo.FindByEmail(ctx, attributes.Email)
		if err == nil {
			return uc.updateUserAttributes(ctx, user, attributes)
		}
		if !isNotFoundError(err) {
			return nil, err
		}
	}

	// 准备新用户数据
	username := attributes.Email
	if username == "" {
		username = nameID
	}

	newUser := &ent.Account{
		TenantID: tenantID,
		Username: username,
		Email:    attributes.Email,
		Name:     attributes.DisplayName,
		Mobile:   attributes.Phone,
		Status:   1,
	}

	if attributes.FirstName != "" && attributes.LastName != "" {
		newUser.Name = attributes.FirstName + " " + attributes.LastName
	} else if attributes.Name != "" {
		newUser.Name = attributes.Name
	}

	// 尝试创建用户，处理并发冲突
	created, err := uc.accountRepo.CreateAccount(ctx, newUser)
	if err != nil {
		// 唯一约束冲突 = 其他请求已创建用户，重新查找
		if ent.IsConstraintError(err) && attributes.Email != "" {
			uc.log.Warnf("Concurrent user creation detected for email %s, retrying lookup", attributes.Email)
			time.Sleep(50 * time.Millisecond)
			user, findErr := uc.accountRepo.FindByEmail(ctx, attributes.Email)
			if findErr == nil {
				return uc.updateUserAttributes(ctx, user, attributes)
			}
		}
		return nil, err
	}

	return created, nil
}

// updateUserAttributes 更新用户属性
func (uc *SAMLAuthUsecase) updateUserAttributes(ctx context.Context, user *ent.Account, attributes *pkgsaml.UserAttributes) (*ent.Account, error) {
	// 更新用户信息
	if attributes.Email != "" && user.Email != attributes.Email {
		user.Email = attributes.Email
	}

	if attributes.DisplayName != "" && user.Name != attributes.DisplayName {
		user.Name = attributes.DisplayName
	}

	if attributes.Phone != "" && user.Mobile != attributes.Phone {
		user.Mobile = attributes.Phone
	}

	// 设置姓名
	if attributes.FirstName != "" && attributes.LastName != "" {
		user.Name = attributes.FirstName + " " + attributes.LastName
	} else if attributes.Name != "" {
		user.Name = attributes.Name
	}

	return uc.accountRepo.UpdateAccount(ctx, user)
}

// createOrUpdateBinding 创建或更新绑定
func (uc *SAMLAuthUsecase) createOrUpdateBinding(ctx context.Context, userID, providerID, tenantID int64, session *pkgsaml.SAMLSession) (*ent.SAMLBinding, error) {
	// 查找现有绑定
	binding, err := uc.bindingRepo.FindByProviderAndNameID(ctx, providerID, session.NameID)
	if err == nil {
		// 更新 SessionIndex
		if session.SessionIndex != "" {
			uc.bindingRepo.UpdateSessionIndex(ctx, binding.ID, session.SessionIndex)
		}
		return binding, nil
	}

	// 创建新绑定
	newBinding := &ent.SAMLBinding{
		UserID:       userID,
		ProviderID:   providerID,
		TenantID:     tenantID,
		NameID:       session.NameID,
		SessionIndex: session.SessionIndex,
		Attributes:   session.Attributes,
	}

	return uc.bindingRepo.Create(ctx, newBinding)
}

// InitiateSLO 发起 SLO
func (uc *SAMLAuthUsecase) InitiateSLO(ctx context.Context, sessionID string, relayState string) (string, error) {
	return uc.samlService.InitiateSLO(ctx, sessionID, relayState)
}

// HandleSLO 处理 SLO 请求/响应
func (uc *SAMLAuthUsecase) HandleSLO(ctx context.Context, logoutRequest *crewjamsaml.LogoutRequest) error {
	return uc.samlService.ProcessSLORequest(ctx, logoutRequest)
}

// GetUserBindings 获取用户绑定列表
func (uc *SAMLAuthUsecase) GetUserBindings(ctx context.Context, userID int64) ([]*ent.SAMLBinding, error) {
	return uc.bindingRepo.FindByUserID(ctx, userID)
}

// MapAttributesToUser 映射属性到用户
func (uc *SAMLAuthUsecase) MapAttributesToUser(assertion *crewjamsaml.Assertion, mappingJSON string) (*pkgsaml.UserAttributes, error) {
	mapping, err := pkgsaml.ParseAttributeMapping(mappingJSON)
	if err != nil {
		mapping = &pkgsaml.DefaultAttributeMapping
	}

	return pkgsaml.MapAttributes(assertion, mapping)
}

// ParseAttributes 解析属性 JSON
func (uc *SAMLAuthUsecase) ParseAttributes(attributesJSON string) (map[string][]string, error) {
	if attributesJSON == "" {
		return nil, nil
	}

	attrs := make(map[string][]string)
	if err := json.Unmarshal([]byte(attributesJSON), &attrs); err != nil {
		return nil, fmt.Errorf("parse attributes failed: %w", err)
	}

	return attrs, nil
}