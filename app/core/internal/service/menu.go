package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// MenuService is a menu service.
type MenuService struct {
	v1.UnimplementedMenuServiceServer
	uc *biz.MenuUsecase
}

// NewMenuService creates a new menu service.
func NewMenuService(uc *biz.MenuUsecase) *MenuService {
	return &MenuService{uc: uc}
}

// ListMenus returns a menu tree.
func (s *MenuService) ListMenus(ctx context.Context, req *v1.ListMenusRequest) (*v1.ListMenusResponse, error) {
	return s.uc.ListMenusWithAuth(ctx, req)
}

// GetMenu retrieves a menu by ID.
func (s *MenuService) GetMenu(ctx context.Context, req *v1.GetMenuRequest) (*v1.MenuNode, error) {
	return s.uc.GetMenuWithAuth(ctx, req)
}

// CreateMenu creates a new menu.
func (s *MenuService) CreateMenu(ctx context.Context, req *v1.MenuNode) (*v1.MenuNode, error) {
	return s.uc.CreateMenuWithAuth(ctx, req)
}

// UpdateMenu updates an existing menu.
func (s *MenuService) UpdateMenu(ctx context.Context, req *v1.MenuNode) (*v1.MenuNode, error) {
	return s.uc.UpdateMenuWithAuth(ctx, req)
}

// DeleteMenu deletes a menu by ID.
func (s *MenuService) DeleteMenu(ctx context.Context, req *v1.DeleteMenuRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteMenuWithAuth(ctx, req)
}
