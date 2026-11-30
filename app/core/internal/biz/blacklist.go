package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"github.com/go-kratos/kratos/v2/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BlacklistRepo is a Blacklist repo.
type BlacklistRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Blacklist, error)
	FindByIP(ctx context.Context, ip string) (*ent.Blacklist, error)
	ListBlacklists(ctx context.Context, opts ...ListOption) ([]*ent.Blacklist, error)
	CountBlacklists(ctx context.Context, opts ...ListOption) (int, error)
	CreateBlacklist(ctx context.Context, blacklist *ent.Blacklist) (*ent.Blacklist, error)
	UpdateBlacklist(ctx context.Context, blacklist *ent.Blacklist) (*ent.Blacklist, error)
	DeleteBlacklist(ctx context.Context, id int64) error
}

// BlacklistUsecase is a Blacklist usecase.
type BlacklistUsecase struct {
	repo BlacklistRepo
}

// NewBlacklistUsecase new a Blacklist usecase.
func NewBlacklistUsecase(repo BlacklistRepo) *BlacklistUsecase {
	return &BlacklistUsecase{repo: repo}
}

// GetBlacklist retrieves a blacklist entry by ID.
func (uc *BlacklistUsecase) GetBlacklist(ctx context.Context, id int64) (*ent.Blacklist, error) {
	return uc.repo.FindByID(ctx, id)
}

// CheckIP checks if an IP is in the blacklist.
func (uc *BlacklistUsecase) CheckIP(ctx context.Context, ip string) (bool, error) {
	entry, err := uc.repo.FindByIP(ctx, ip)
	if err != nil {
		return false, err
	}
	return entry != nil && entry.Status == 1, nil
}

// ListBlacklists lists blacklist entries with pagination.
func (uc *BlacklistUsecase) ListBlacklists(ctx context.Context, opts ...ListOption) ([]*ent.Blacklist, error) {
	return uc.repo.ListBlacklists(ctx, opts...)
}

// CountBlacklists counts blacklist entries.
func (uc *BlacklistUsecase) CountBlacklists(ctx context.Context, opts ...ListOption) (int, error) {
	return uc.repo.CountBlacklists(ctx, opts...)
}

// CreateBlacklist creates a new blacklist entry.
func (uc *BlacklistUsecase) CreateBlacklist(ctx context.Context, blacklist *ent.Blacklist) (*ent.Blacklist, error) {
	// Check if IP already exists
	if existing, _ := uc.repo.FindByIP(ctx, blacklist.IP); existing != nil {
		return nil, errors.Conflict("BLACKLIST", "IP already in blacklist")
	}

	return uc.repo.CreateBlacklist(ctx, blacklist)
}

// UpdateBlacklist updates an existing blacklist entry.
func (uc *BlacklistUsecase) UpdateBlacklist(ctx context.Context, blacklist *ent.Blacklist) (*ent.Blacklist, error) {
	// Check if blacklist entry exists
	existing, err := uc.repo.FindByID(ctx, blacklist.ID)
	if err != nil {
		return nil, err
	}

	// Check if IP is being changed and if it conflicts
	if blacklist.IP != existing.IP {
		if conflict, _ := uc.repo.FindByIP(ctx, blacklist.IP); conflict != nil {
			return nil, errors.Conflict("BLACKLIST", "IP already in blacklist")
		}
	}

	return uc.repo.UpdateBlacklist(ctx, blacklist)
}

// DeleteBlacklist deletes a blacklist entry by ID.
func (uc *BlacklistUsecase) DeleteBlacklist(ctx context.Context, id int64) error {
	return uc.repo.DeleteBlacklist(ctx, id)
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// ListBlacklistsWithAuth 列出黑名单
func (uc *BlacklistUsecase) ListBlacklistsWithAuth(ctx context.Context, req *v1.ListBlacklistsRequest) (*v1.ListBlacklistsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("ip", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	offset := int((page - 1) * req.PageSize)

	items, err := uc.ListBlacklists(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListLimit(int(req.PageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	total, err := uc.CountBlacklists(ctx, ListFilter(filter))
	if err != nil {
		return nil, err
	}

	protoItems := make([]*v1.Blacklist, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertBlacklist(item))
	}

	return &v1.ListBlacklistsResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// GetBlacklistWithAuth 获取黑名单
func (uc *BlacklistUsecase) GetBlacklistWithAuth(ctx context.Context, req *v1.GetBlacklistRequest) (*v1.Blacklist, error) {
	item, err := uc.GetBlacklist(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertBlacklist(item), nil
}

// CheckIPWithAuth 检查 IP 是否在黑名单
func (uc *BlacklistUsecase) CheckIPWithAuth(ctx context.Context, req *v1.CheckIPRequest) (*v1.CheckIPResponse, error) {
	isBlacklisted, err := uc.CheckIP(ctx, req.Ip)
	if err != nil {
		return nil, err
	}
	return &v1.CheckIPResponse{
		IsBlacklisted: isBlacklisted,
	}, nil
}

// CreateBlacklistWithAuth 创建黑名单
func (uc *BlacklistUsecase) CreateBlacklistWithAuth(ctx context.Context, req *v1.Blacklist) (*v1.Blacklist, error) {
	item := &ent.Blacklist{
		IP:     req.Ip,
		Remark: req.Remark,
		Status: int(req.Status),
	}

	created, err := uc.CreateBlacklist(ctx, item)
	if err != nil {
		return nil, err
	}
	return convertBlacklist(created), nil
}

// UpdateBlacklistWithAuth 更新黑名单
func (uc *BlacklistUsecase) UpdateBlacklistWithAuth(ctx context.Context, req *v1.Blacklist) (*v1.Blacklist, error) {
	update := &ent.Blacklist{
		ID:     req.Id,
		IP:     req.Ip,
		Remark: req.Remark,
		Status: int(req.Status),
	}

	updated, err := uc.UpdateBlacklist(ctx, update)
	if err != nil {
		return nil, err
	}
	return convertBlacklist(updated), nil
}

// DeleteBlacklistWithAuth 删除黑名单
func (uc *BlacklistUsecase) DeleteBlacklistWithAuth(ctx context.Context, req *v1.DeleteBlacklistRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteBlacklist(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// convertBlacklist 转换黑名单对象为 Proto
func convertBlacklist(m *ent.Blacklist) *v1.Blacklist {
	return &v1.Blacklist{
		Id:        m.ID,
		Ip:        m.IP,
		Remark:    m.Remark,
		Status:    int32(m.Status),
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
}