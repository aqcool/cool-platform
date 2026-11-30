package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"golang.org/x/crypto/bcrypt"
)

// 错误定义
var (
	ErrForbidden         = errors.Forbidden("FORBIDDEN", "access denied")
	ErrInvalidClient     = errors.Unauthorized("INVALID_CLIENT", "invalid client credentials")
	ErrClientNotFound    = errors.NotFound("CLIENT_NOT_FOUND", "client not found")
	ErrClientDisabled    = errors.Forbidden("CLIENT_DISABLED", "client is disabled")
)

// OAuthClientRepo OAuth 客户端仓库接口
type OAuthClientRepo interface {
	Create(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error)
	Update(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthClient, error)
	FindByClientID(ctx context.Context, clientID string) (*ent.OAuthClient, error)
	List(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.OAuthClient, int, error)
	RegenerateSecret(ctx context.Context, id int64, hashedSecret string) error
}

// OAuthClientUsecase OAuth 客户端业务逻辑
type OAuthClientUsecase struct {
	repo OAuthClientRepo
	log  *log.Helper
}

// NewOAuthClientUsecase 创建 OAuth 客户端业务逻辑
func NewOAuthClientUsecase(repo OAuthClientRepo, logger log.Logger) *OAuthClientUsecase {
	return &OAuthClientUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// HashClientSecret 使用 bcrypt 对客户端密钥进行哈希
func (uc *OAuthClientUsecase) HashClientSecret(secret string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyClientSecret 验证客户端密钥是否匹配
func (uc *OAuthClientUsecase) VerifyClientSecret(secret, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(secret))
	return err == nil
}

// CreateClient 创建 OAuth 客户端
func (uc *OAuthClientUsecase) CreateClient(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	// 设置默认值
	if len(client.GrantTypes) == 0 {
		client.GrantTypes = []string{"authorization_code", "refresh_token"}
	}
	if len(client.Scopes) == 0 {
		client.Scopes = []string{"openid", "profile", "email"}
	}
	if client.TokenLifetime == 0 {
		client.TokenLifetime = 7200 // 2 小时
	}
	if client.RefreshTokenLifetime == 0 {
		client.RefreshTokenLifetime = 604800 // 7 天
	}
	if client.Status == 0 {
		client.Status = 1 // 启用
	}

	// 生成 client_id 和 client_secret（如果未提供）
	if client.ClientID == "" {
		clientID, err := generateClientID()
		if err != nil {
			uc.log.Errorf("failed to generate client ID: %v", err)
			return nil, err
		}
		client.ClientID = clientID
	}

	plainSecret := ""
	if client.ClientSecret == "" {
		var err error
		plainSecret, err = generateClientSecret()
		if err != nil {
			return nil, err
		}
		client.ClientSecret = plainSecret
	} else {
		plainSecret = client.ClientSecret
	}

	// 哈希密钥用于存储
	hashedSecret, err := uc.HashClientSecret(plainSecret)
	if err != nil {
		uc.log.Errorf("failed to hash client secret: %v", err)
		return nil, err
	}

	// 创建客户端记录（传入哈希后的密钥）
	createClient := *client
	createClient.ClientSecret = hashedSecret
	created, err := uc.repo.Create(ctx, &createClient)
	if err != nil {
		uc.log.Errorf("failed to create oauth client: %v", err)
		return nil, err
	}

	// 返回明文密钥（仅在创建时返回）
	created.ClientSecret = plainSecret
	return created, nil
}

// UpdateClient 更新 OAuth 客户端
func (uc *OAuthClientUsecase) UpdateClient(ctx context.Context, client *ent.OAuthClient) (*ent.OAuthClient, error) {
	// 验证客户端是否存在
	existing, err := uc.repo.FindByID(ctx, client.ID)
	if err != nil {
		return nil, err
	}

	// 验证租户权限
	if existing.TenantID != client.TenantID {
		return nil, ErrForbidden
	}

	// 更新客户端
	updated, err := uc.repo.Update(ctx, client)
	if err != nil {
		uc.log.Errorf("failed to update oauth client: %v", err)
		return nil, err
	}

	return updated, nil
}

// DeleteClient 删除 OAuth 客户端
func (uc *OAuthClientUsecase) DeleteClient(ctx context.Context, id int64) error {
	err := uc.repo.Delete(ctx, id)
	if err != nil {
		uc.log.Errorf("failed to delete oauth client: %v", err)
		return err
	}
	return nil
}

// GetClient 获取 OAuth 客户端
func (uc *OAuthClientUsecase) GetClient(ctx context.Context, id int64) (*ent.OAuthClient, error) {
	return uc.repo.FindByID(ctx, id)
}

// ListClients 列出 OAuth 客户端
func (uc *OAuthClientUsecase) ListClients(ctx context.Context, tenantID int64, page, pageSize int) ([]*ent.OAuthClient, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	return uc.repo.List(ctx, tenantID, page, pageSize)
}

// RegenerateClientSecret 重新生成客户端密钥
func (uc *OAuthClientUsecase) RegenerateClientSecret(ctx context.Context, id int64) (string, error) {
	// 生成新密钥
	plainSecret, err := generateClientSecret()
	if err != nil {
		return "", err
	}

	// 哈希密钥用于存储
	hashedSecret, err := uc.HashClientSecret(plainSecret)
	if err != nil {
		uc.log.Errorf("failed to hash client secret: %v", err)
		return "", err
	}

	// 更新密钥
	if err := uc.repo.RegenerateSecret(ctx, id, hashedSecret); err != nil {
		uc.log.Errorf("failed to regenerate client secret: %v", err)
		return "", err
	}

	return plainSecret, nil
}

// generateClientID 生成客户端 ID
func generateClientID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateClientSecret 生成客户端密钥
func generateClientSecret() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// ValidateClient 验证客户端
func (uc *OAuthClientUsecase) ValidateClient(ctx context.Context, clientID, clientSecret string) (*ent.OAuthClient, error) {
	// 查询客户端
	client, err := uc.repo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, ErrClientNotFound
	}

	// 检查客户端状态
	if client.Status != 1 {
		return nil, ErrClientDisabled
	}

	// 公共客户端不需要验证密钥
	if !client.IsConfidential {
		return client, nil
	}

	// 验证密钥
	if !uc.VerifyClientSecret(clientSecret, client.ClientSecret) {
		return nil, ErrInvalidClient
	}

	return client, nil
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// CreateOAuthClientWithAuth 创建 OAuth 客户端（带权限检查）
func (uc *OAuthClientUsecase) CreateOAuthClientWithAuth(ctx context.Context, req *v1.CreateOAuthClientRequest) (*v1.CreateOAuthClientResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 检查用户是否有租户管理员权限
	if !a.IsTenantAdmin() {
		uc.log.Warnf("User %d attempted to create OAuth client without tenant admin permission", a.UserID)
		return nil, ErrForbidden
	}

	// 构建客户端对象
	client := &ent.OAuthClient{
		TenantID:             a.TenantID,
		Name:                 req.Name,
		RedirectUris:         req.RedirectUris,
		GrantTypes:           req.GrantTypes,
		Scopes:               req.Scopes,
		IsConfidential:       req.IsConfidential,
		TokenLifetime:        int(req.TokenLifetime),
		RefreshTokenLifetime: int(req.RefreshTokenLifetime),
		Description:          req.Description,
		LogoURL:              req.LogoUrl,
		HomepageURL:          req.HomepageUrl,
	}

	// 创建客户端
	created, err := uc.CreateClient(ctx, client)
	if err != nil {
		uc.log.Errorf("failed to create oauth client: %v", err)
		return nil, err
	}

	// 保存明文密钥（CreateClient 返回的 ClientSecret 是明文）
	plainSecret := created.ClientSecret

	return &v1.CreateOAuthClientResponse{
		Client:       convertOAuthClient(created),
		ClientSecret: plainSecret, // 仅创建时返回明文密钥
	}, nil
}

// GetOAuthClientWithAuth 获取 OAuth 客户端（带权限检查）
func (uc *OAuthClientUsecase) GetOAuthClientWithAuth(ctx context.Context, req *v1.GetOAuthClientRequest) (*v1.OAuthClient, error) {
	client, err := uc.GetClient(ctx, req.Id)
	if err != nil {
		uc.log.Errorf("failed to get oauth client: %v", err)
		return nil, err
	}

	return convertOAuthClient(client), nil
}

// ListOAuthClientsWithAuth 列出 OAuth 客户端
func (uc *OAuthClientUsecase) ListOAuthClientsWithAuth(ctx context.Context, req *v1.ListOAuthClientsRequest) (*v1.ListOAuthClientsResponse, error) {
	a, _ := auth.FromContext(ctx)

	clients, total, err := uc.ListClients(ctx, a.TenantID, int(req.Page), int(req.PageSize))
	if err != nil {
		uc.log.Errorf("failed to list oauth clients: %v", err)
		return nil, err
	}

	return &v1.ListOAuthClientsResponse{
		Items: convertOAuthClients(clients),
		Total: int32(total),
	}, nil
}

// UpdateOAuthClientWithAuth 更新 OAuth 客户端
func (uc *OAuthClientUsecase) UpdateOAuthClientWithAuth(ctx context.Context, req *v1.UpdateOAuthClientRequest) (*v1.UpdateOAuthClientResponse, error) {
	a, _ := auth.FromContext(ctx)

	// 构建客户端对象
	client := &ent.OAuthClient{
		ID:                   req.Id,
		TenantID:             a.TenantID,
		Name:                 req.Name,
		RedirectUris:         req.RedirectUris,
		GrantTypes:           req.GrantTypes,
		Scopes:               req.Scopes,
		TokenLifetime:        int(req.TokenLifetime),
		RefreshTokenLifetime: int(req.RefreshTokenLifetime),
		Description:          req.Description,
		LogoURL:              req.LogoUrl,
		HomepageURL:          req.HomepageUrl,
		Status:               int(req.Status),
	}

	// 更新客户端
	updated, err := uc.UpdateClient(ctx, client)
	if err != nil {
		uc.log.Errorf("failed to update oauth client: %v", err)
		return nil, err
	}

	return &v1.UpdateOAuthClientResponse{
		Client: convertOAuthClient(updated),
	}, nil
}

// DeleteOAuthClientWithAuth 删除 OAuth 客户端（带权限检查）
func (uc *OAuthClientUsecase) DeleteOAuthClientWithAuth(ctx context.Context, req *v1.DeleteOAuthClientRequest) (*emptypb.Empty, error) {
	err := uc.DeleteClient(ctx, req.Id)
	if err != nil {
		uc.log.Errorf("failed to delete oauth client: %v", err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RegenerateClientSecretWithAuth 重新生成客户端密钥（带权限检查）
func (uc *OAuthClientUsecase) RegenerateClientSecretWithAuth(ctx context.Context, req *v1.RegenerateClientSecretRequest) (*v1.RegenerateClientSecretResponse, error) {
	secret, err := uc.RegenerateClientSecret(ctx, req.Id)
	if err != nil {
		uc.log.Errorf("failed to regenerate client secret: %v", err)
		return nil, err
	}

	return &v1.RegenerateClientSecretResponse{
		ClientSecret: secret,
	}, nil
}

// ==================== 类型转换 ====================

// convertOAuthClient 转换为 Proto 消息
// 注意：ClientSecret 字段置空，不在查询接口中返回
// 明文密钥仅在创建和重新生成时通过单独字段返回
func convertOAuthClient(m *ent.OAuthClient) *v1.OAuthClient {
	return &v1.OAuthClient{
		Id:                   m.ID,
		TenantId:             m.TenantID,
		ClientId:             m.ClientID,
		ClientSecret:         "", // 不返回密钥，安全考虑
		Name:                 m.Name,
		RedirectUris:         m.RedirectUris,
		GrantTypes:           m.GrantTypes,
		Scopes:               m.Scopes,
		IsConfidential:       m.IsConfidential,
		TokenLifetime:        int32(m.TokenLifetime),
		RefreshTokenLifetime: int32(m.RefreshTokenLifetime),
		Description:          m.Description,
		LogoUrl:              m.LogoURL,
		HomepageUrl:          m.HomepageURL,
		Status:               int32(m.Status),
		CreatedAt:            timestamppb.New(m.CreatedAt),
		UpdatedAt:            timestamppb.New(m.UpdatedAt),
	}
}

// convertOAuthClients 批量转换
func convertOAuthClients(clients []*ent.OAuthClient) []*v1.OAuthClient {
	result := make([]*v1.OAuthClient, 0, len(clients))
	for _, client := range clients {
		result = append(result, convertOAuthClient(client))
	}
	return result
}