package biz

import (
	"context"
	"fmt"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	// ErrTenantNotFound 租户不存在
	ErrTenantNotFound = errors.NotFound("TENANT_NOT_FOUND", "租户不存在")
	// ErrTenantSlugExists 租户标识已存在
	ErrTenantSlugExists = errors.Conflict("TENANT_SLUG_EXISTS", "租户标识已存在")
	// ErrTenantNameExists 租户名称已存在
	ErrTenantNameExists = errors.Conflict("TENANT_NAME_EXISTS", "租户名称已存在")
	// ErrTenantSuspended 租户已暂停
	ErrTenantSuspended = errors.Forbidden("TENANT_SUSPENDED", "租户已暂停")
	// ErrTenantDeleted 租户已删除
	ErrTenantDeleted = errors.Forbidden("TENANT_DELETED", "租户已删除")
)

// TenantRepo 租户仓库接口
type TenantRepo interface {
	// Create 创建租户
	Create(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error)
	// GetByID 根据 ID 获取租户
	GetByID(ctx context.Context, id int64) (*ent.Tenant, error)
	// GetBySlug 根据 Slug 获取租户
	GetBySlug(ctx context.Context, slug string) (*ent.Tenant, error)
	// List 列出租户
	List(ctx context.Context, opts ...ListOption) ([]*ent.Tenant, int64, error)
	// Update 更新租户
	Update(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error)
	// UpdateStatus 更新租户状态
	UpdateStatus(ctx context.Context, id int64, status int32) error
	// Delete 删除租户
	Delete(ctx context.Context, id int64) error
	// Count 统计租户数量
	Count(ctx context.Context, opts ...ListOption) (int64, error)
	// ResolveBySlug 通过 slug 解析租户ID（实现 middleware.TenantResolver 接口）
	ResolveBySlug(ctx context.Context, slug string) (tenantID int64, status int, err error)
	// GetTenant 获取租户信息（实现 middleware.TenantResolver 接口）
	GetTenant(ctx context.Context, tenantID int64) (*ent.Tenant, error)
}

// TenantUsecase 租户业务逻辑
type TenantUsecase struct {
	repo TenantRepo
}

// NewTenantUsecase 创建租户业务逻辑
func NewTenantUsecase(repo TenantRepo) *TenantUsecase {
	return &TenantUsecase{
		repo: repo,
	}
}

// createTenant 创建租户（私有方法）
func (uc *TenantUsecase) createTenant(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	// 设置默认值
	if t.Type == 0 {
		t.Type = 1 // 默认企业类型
	}
	if t.Status == 0 {
		t.Status = 1 // 默认正常状态
	}
	if t.MaxUsers == 0 {
		t.MaxUsers = 100 // 默认最大用户数
	}

	return uc.repo.Create(ctx, t)
}

// updateTenant 更新租户（私有方法）
func (uc *TenantUsecase) updateTenant(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, t.ID)
	if err != nil {
		return nil, err
	}

	return uc.repo.Update(ctx, t)
}

// updateTenantStatus 更新租户状态（私有方法）
func (uc *TenantUsecase) updateTenantStatus(ctx context.Context, id int64, status int32) error {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 验证状态值
	if status < 1 || status > 3 {
		return errors.BadRequest("INVALID_STATUS", "状态值必须为 1、2 或 3")
	}

	return uc.repo.UpdateStatus(ctx, id, status)
}

// deleteTenant 删除租户（私有方法）
func (uc *TenantUsecase) deleteTenant(ctx context.Context, id int64) error {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return uc.repo.Delete(ctx, id)
}

// ValidateTenantStatus 验证租户状态
func (uc *TenantUsecase) ValidateTenantStatus(ctx context.Context, tenantID int64) error {
	tenant, err := uc.repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	switch tenant.Status {
	case 2:
		return ErrTenantSuspended
	case 3:
		return ErrTenantDeleted
	}

	// 检查是否过期
	if tenant.ExpireAt != nil && tenant.ExpireAt.Before(time.Now()) {
		return errors.Forbidden("TENANT_EXPIRED", "租户已过期")
	}

	return nil
}

func requireTenantSuperAdmin(ctx context.Context, msg string) error {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return authn.ErrUnauthorized
	}
	if !claims.IsSuper {
		return errors.Forbidden("TENANT_SUPER_REQUIRED", msg)
	}
	return nil
}

// CreateTenant 创建租户
func (uc *TenantUsecase) CreateTenant(ctx context.Context, req *v1.CreateTenantRequest) (*v1.Tenant, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可创建租户"); err != nil {
		return nil, err
	}
	// 构建租户对象
	tenant := &ent.Tenant{
		Name:     req.Name,
		Slug:     req.Slug,
		Logo:     req.Logo,
		Type:     int(req.Type),
		MaxUsers: int(req.MaxUsers),
	}

	// 设置过期时间
	if req.ExpireAt != nil {
		t := req.ExpireAt.AsTime()
		tenant.ExpireAt = &t
	}

	// 创建租户
	result, err := uc.createTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      result.ID,
		EventType:     "tenant.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceTenant,
		TargetType:    "tenant",
		TargetID:      auditID(result.ID),
		TargetName:    result.Name,
		Summary:       fmt.Sprintf("创建租户 %s (%s)", result.Name, result.Slug),
		Representation: map[string]any{
			"name":      result.Name,
			"slug":      result.Slug,
			"type":      result.Type,
			"max_users": result.MaxUsers,
		},
	})

	return convertTenant(result), nil
}

// GetTenant 获取租户
func (uc *TenantUsecase) GetTenant(ctx context.Context, req *v1.GetTenantRequest) (*v1.Tenant, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可查看租户详情"); err != nil {
		return nil, err
	}
	tenant, err := uc.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertTenant(tenant), nil
}

// GetTenantBySlug 通过 Slug 获取租户
func (uc *TenantUsecase) GetTenantBySlug(ctx context.Context, req *v1.GetTenantBySlugRequest) (*v1.Tenant, error) {
	tenant, err := uc.repo.GetBySlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	return convertTenant(tenant), nil
}

// ListTenants 列出租户
func (uc *TenantUsecase) ListTenants(ctx context.Context, req *v1.ListTenantsRequest) (*v1.ListTenantsResponse, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可查询租户列表"); err != nil {
		return nil, err
	}
	// 声明支持的过滤字段
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("slug", filtering.TypeString),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
		filtering.DeclareIdent("updated_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}

	// 解析 filter
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}

	// 解析 order_by
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	// 查询列表（使用传统分页）
	items, total, err := uc.repo.List(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
	if err != nil {
		return nil, err
	}

	// 转换为 Proto
	protoItems := make([]*v1.Tenant, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertTenant(item))
	}

	return &v1.ListTenantsResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// UpdateTenant 更新租户
func (uc *TenantUsecase) UpdateTenant(ctx context.Context, req *v1.UpdateTenantRequest) (*v1.Tenant, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可更新租户"); err != nil {
		return nil, err
	}
	// 构建租户对象
	tenant := &ent.Tenant{
		ID:       req.Id,
		Name:     req.Name,
		Logo:     req.Logo,
		MaxUsers: int(req.MaxUsers),
	}

	// 设置过期时间
	if req.ExpireAt != nil {
		t := req.ExpireAt.AsTime()
		tenant.ExpireAt = &t
	}

	// 更新租户
	result, err := uc.updateTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      result.ID,
		EventType:     "tenant.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceTenant,
		TargetType:    "tenant",
		TargetID:      auditID(result.ID),
		TargetName:    result.Name,
		Summary:       fmt.Sprintf("更新租户 %s (%s)", result.Name, result.Slug),
		Representation: map[string]any{
			"name":      result.Name,
			"slug":      result.Slug,
			"max_users": result.MaxUsers,
		},
	})

	return convertTenant(result), nil
}

// UpdateTenantStatus 更新租户状态
func (uc *TenantUsecase) UpdateTenantStatus(ctx context.Context, req *v1.UpdateTenantStatusRequest) (*v1.Tenant, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可修改租户状态"); err != nil {
		return nil, err
	}
	// 更新状态
	if err := uc.updateTenantStatus(ctx, req.Id, req.Status); err != nil {
		return nil, err
	}

	// 返回更新后的租户
	tenant, err := uc.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      tenant.ID,
		EventType:     "tenant.status.changed",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceTenant,
		TargetType:    "tenant",
		TargetID:      auditID(tenant.ID),
		TargetName:    tenant.Name,
		Summary:       fmt.Sprintf("变更租户 %s 状态为 %d", tenant.Name, tenant.Status),
		Representation: map[string]any{
			"slug":   tenant.Slug,
			"status": tenant.Status,
		},
	})

	return convertTenant(tenant), nil
}

// DeleteTenant 删除租户
func (uc *TenantUsecase) DeleteTenant(ctx context.Context, req *v1.DeleteTenantRequest) (*emptypb.Empty, error) {
	if err := requireTenantSuperAdmin(ctx, "仅平台超级用户可删除租户"); err != nil {
		return nil, err
	}
	// 删除租户
	if err := uc.deleteTenant(ctx, req.Id); err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      req.Id,
		EventType:     "tenant.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceTenant,
		TargetType:    "tenant",
		TargetID:      auditID(req.Id),
		Summary:       fmt.Sprintf("删除租户 #%d", req.Id),
	})

	return &emptypb.Empty{}, nil
}

// convertTenant 转换租户对象为 Proto
func convertTenant(t *ent.Tenant) *v1.Tenant {
	proto := &v1.Tenant{
		Id:        t.ID,
		Name:      t.Name,
		Slug:      t.Slug,
		Logo:      t.Logo,
		Type:      int32(t.Type),
		Status:    int32(t.Status),
		MaxUsers:  int32(t.MaxUsers),
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
	}

	if t.ExpireAt != nil {
		proto.ExpireAt = timestamppb.New(*t.ExpireAt)
	}

	return proto
}
