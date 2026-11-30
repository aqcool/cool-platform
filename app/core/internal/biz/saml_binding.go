package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SAMLBindingRepo SAML Binding 仓库接口
type SAMLBindingRepo interface {
	Create(ctx context.Context, binding *ent.SAMLBinding) (*ent.SAMLBinding, error)
	FindByID(ctx context.Context, id int64) (*ent.SAMLBinding, error)
	FindByUserID(ctx context.Context, userID int64) ([]*ent.SAMLBinding, error)
	FindByNameID(ctx context.Context, nameID string) ([]*ent.SAMLBinding, error)
	FindByProviderAndNameID(ctx context.Context, providerID int64, nameID string) (*ent.SAMLBinding, error)
	UpdateSessionIndex(ctx context.Context, id int64, sessionIndex string) error
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
	List(ctx context.Context, tenantID int64, providerID int64, page, pageSize int) ([]*ent.SAMLBinding, int, error)
	// CreateAccountWithSAMLBinding 在事务中创建账户和SAML绑定
	CreateAccountWithSAMLBinding(ctx context.Context, account *ent.Account, binding *ent.SAMLBinding) (*ent.Account, *ent.SAMLBinding, error)
}

// SAMLBindingUsecase SAML Binding 业务逻辑
type SAMLBindingUsecase struct {
	repo SAMLBindingRepo
	log  *log.Helper
}

// NewSAMLBindingUsecase 创建 SAML Binding 业务逻辑
func NewSAMLBindingUsecase(repo SAMLBindingRepo, logger log.Logger) *SAMLBindingUsecase {
	return &SAMLBindingUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// Create 创建绑定
func (uc *SAMLBindingUsecase) Create(ctx context.Context, binding *ent.SAMLBinding) (*ent.SAMLBinding, error) {
	return uc.repo.Create(ctx, binding)
}

// Get 获取绑定
func (uc *SAMLBindingUsecase) Get(ctx context.Context, id int64) (*ent.SAMLBinding, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetUserBindings 获取用户绑定列表
func (uc *SAMLBindingUsecase) GetUserBindings(ctx context.Context, userID int64) ([]*ent.SAMLBinding, error) {
	return uc.repo.FindByUserID(ctx, userID)
}

// FindByProviderAndNameID 根据提供商和 NameID 查询绑定
func (uc *SAMLBindingUsecase) FindByProviderAndNameID(ctx context.Context, providerID int64, nameID string) (*ent.SAMLBinding, error) {
	return uc.repo.FindByProviderAndNameID(ctx, providerID, nameID)
}

// UpdateSessionIndex 更新 SessionIndex
func (uc *SAMLBindingUsecase) UpdateSessionIndex(ctx context.Context, id int64, sessionIndex string) error {
	return uc.repo.UpdateSessionIndex(ctx, id, sessionIndex)
}

// Delete 删除绑定
func (uc *SAMLBindingUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// DeleteByUserID 删除用户所有绑定
func (uc *SAMLBindingUsecase) DeleteByUserID(ctx context.Context, userID int64) error {
	return uc.repo.DeleteByUserID(ctx, userID)
}

// List 列出绑定
func (uc *SAMLBindingUsecase) List(ctx context.Context, tenantID int64, providerID int64, page, pageSize int) ([]*ent.SAMLBinding, int, error) {
	return uc.repo.List(ctx, tenantID, providerID, page, pageSize)
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// GetUserBindingsWithAuth 获取用户 SAML 绑定
func (uc *SAMLBindingUsecase) GetUserBindingsWithAuth(ctx context.Context, req *v1.GetUserBindingsRequest) (*v1.GetUserBindingsResponse, error) {
	bindings, err := uc.GetUserBindings(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.SAMLBinding, 0, len(bindings))
	for _, b := range bindings {
		items = append(items, convertSAMLBindingToProto(b))
	}

	return &v1.GetUserBindingsResponse{
		Items: items,
	}, nil
}

// DeleteBindingWithAuth 删除 SAML 绑定
func (uc *SAMLBindingUsecase) DeleteBindingWithAuth(ctx context.Context, req *v1.DeleteBindingRequest) (*emptypb.Empty, error) {
	err := uc.Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ListBindingsWithAuth 列出 SAML 绑定
func (uc *SAMLBindingUsecase) ListBindingsWithAuth(ctx context.Context, req *v1.ListBindingsRequest) (*v1.ListSAMLBindingsResponse, error) {
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}

	bindings, total, err := uc.List(ctx, req.TenantId, req.ProviderId, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.SAMLBinding, 0, len(bindings))
	for _, b := range bindings {
		items = append(items, convertSAMLBindingToProto(b))
	}

	return &v1.ListSAMLBindingsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// ==================== 类型转换 ====================

// convertSAMLBindingToProto 转换为 Proto 消息
func convertSAMLBindingToProto(b *ent.SAMLBinding) *v1.SAMLBinding {
	if b == nil {
		return nil
	}

	return &v1.SAMLBinding{
		Id:            b.ID,
		UserId:        b.UserID,
		ProviderId:    b.ProviderID,
		TenantId:      b.TenantID,
		NameId:        b.NameID,
		NameIdFormat:  b.NameIDFormat,
		Attributes:    b.Attributes,
		SessionIndex:  b.SessionIndex,
		CreatedAt:     timestamppb.New(b.CreatedAt),
		UpdatedAt:     timestamppb.New(b.UpdatedAt),
	}
}