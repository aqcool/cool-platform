package biz

import (
	"context"
	"sort"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/tree"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Menu status constants
const (
	MenuStatusDisabled = 0
	MenuStatusEnabled  = 1
)

// Menu type constants
const (
	MenuTypeDirectory = 1 // Directory
	MenuTypeMenu      = 2 // Menu item
)

// MenuRepo is a Menu repo.
type MenuRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Menu, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.Menu, error)
	FindByName(ctx context.Context, name string) (*ent.Menu, error)
	ListMenus(ctx context.Context, opts ...ListOption) ([]*ent.Menu, error)
	CreateMenu(ctx context.Context, menu *ent.Menu) (*ent.Menu, error)
	UpdateMenu(ctx context.Context, menu *ent.Menu) (*ent.Menu, error)
	DeleteMenu(ctx context.Context, id int64) error
	ListByPID(ctx context.Context, pid int64) ([]*ent.Menu, error)
}

// MenuUsecase is a Menu usecase.
type MenuUsecase struct {
	menu  MenuRepo
	authz *authz.Client
}

// NewMenuUsecase new a Menu usecase.
func NewMenuUsecase(repo MenuRepo, authzClient *authz.Client) *MenuUsecase {
	return &MenuUsecase{
		menu:  repo,
		authz: authzClient,
	}
}

// convertMenu converts ent.Menu to v1.MenuNode proto type
func convertMenu(po *ent.Menu) *v1.MenuNode {
	return &v1.MenuNode{
		Id:         po.ID,
		Pid:        po.Pid,
		Title:      po.Title,
		Name:       po.Name,
		Path:       po.Path,
		Icon:       po.Icon,
		Type:       int32(po.Type),
		Component:  po.Component,
		Redirect:   po.Redirect,
		IsRoot:     int32(po.IsRoot),
		IsFrame:    int32(po.IsFrame),
		AlwaysShow: int32(po.AlwaysShow),
		Remark:     po.Remark,
		FrameSrc:   po.FrameSrc,
		KeepAlive:  int32(po.KeepAlive),
		Hidden:     int32(po.Hidden),
		Affix:      int32(po.Affix),
		Sort:       int32(po.Sort),
		Status:     int32(po.Status),
	}
}

// convertMenuTree converts ent menu tree to v1.MenuNode tree
func convertMenuTree(t *tree.NodeAdapter[ent.Menu]) *v1.MenuNode {
	if t == nil || t.Node == nil {
		return nil
	}
	node := convertMenu(t.Node)
	if len(t.Children) > 0 {
		node.Children = make([]*v1.MenuNode, 0, len(t.Children))
		for _, child := range t.Children {
			node.Children = append(node.Children, convertMenuTree(child))
		}
	}
	return node
}

// convertMenuTreeList converts a list of ent menu trees to v1.MenuNode list
func convertMenuTreeList(trees []*tree.NodeAdapter[ent.Menu]) []*v1.MenuNode {
	nodes := make([]*v1.MenuNode, 0, len(trees))
	for _, t := range trees {
		if t == nil || t.Node == nil {
			continue
		}
		nodes = append(nodes, convertMenuTree(t))
	}
	return nodes
}

// GetMenu retrieves a menu by ID.
func (uc *MenuUsecase) GetMenu(ctx context.Context, id int64) (*ent.Menu, error) {
	return uc.menu.FindByID(ctx, id)
}

// ListMenus lists menus with pagination.
func (uc *MenuUsecase) ListMenus(ctx context.Context, opts ...ListOption) ([]*ent.Menu, error) {
	return uc.menu.ListMenus(ctx, opts...)
}

// BuildMenuTree builds a sorted menu tree from a flat menu list.
func BuildMenuTree(menus []*ent.Menu, rootID int64) []*tree.NodeAdapter[ent.Menu] {
	sort.SliceStable(menus, func(i, j int) bool {
		return menus[i].Sort < menus[j].Sort
	})

	builder := &tree.Builder[ent.Menu]{
		GetID:  func(m *ent.Menu) int64 { return m.ID },
		GetPID: func(m *ent.Menu) int64 { return m.Pid },
	}
	return builder.Build(menus, rootID)
}

// FilterEnabledMenus returns only enabled menus for account access responses.
func FilterEnabledMenus(menus []*ent.Menu) []*ent.Menu {
	enabled := make([]*ent.Menu, 0, len(menus))
	for _, menu := range menus {
		if menu == nil || menu.Status != MenuStatusEnabled {
			continue
		}
		enabled = append(enabled, menu)
	}
	return enabled
}

// CreateMenu creates a new menu.
func (uc *MenuUsecase) CreateMenu(ctx context.Context, menu *ent.Menu) (*ent.Menu, error) {
	if !isMenuType(menu.Type) {
		return nil, errors.BadRequest("MENU", "menu type must be directory or menu")
	}

	// Validate parent menu if specified
	if menu.Pid > 0 {
		_, err := uc.menu.FindByID(ctx, menu.Pid)
		if err != nil {
			return nil, errors.NotFound("MENU", "parent menu not found")
		}
	}

	// Create menu in database
	created, err := uc.menu.CreateMenu(ctx, menu)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateMenu updates an existing menu.
func (uc *MenuUsecase) UpdateMenu(ctx context.Context, menu *ent.Menu) (*ent.Menu, error) {
	if !isMenuType(menu.Type) {
		return nil, errors.BadRequest("MENU", "menu type must be directory or menu")
	}

	if menu.Pid > 0 {
		_, err := uc.menu.FindByID(ctx, menu.Pid)
		if err != nil {
			return nil, errors.NotFound("MENU", "parent menu not found")
		}
	}

	return uc.menu.UpdateMenu(ctx, menu)
}

func isMenuType(menuType int) bool {
	return menuType == MenuTypeDirectory || menuType == MenuTypeMenu
}

// DeleteMenu deletes a menu by ID.
func (uc *MenuUsecase) DeleteMenu(ctx context.Context, id int64) error {
	// Check if menu has children
	children, err := uc.menu.ListByPID(ctx, id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return errors.BadRequest("MENU", "cannot delete menu with children")
	}

	// Delete from database
	if err := uc.menu.DeleteMenu(ctx, id); err != nil {
		return err
	}

	// TODO: Note: OpenFGA relationships will be cleaned up automatically
	// when roles are deleted or permissions are revoked

	return nil
}

// GetMenuTree returns the menu tree.
func (uc *MenuUsecase) GetMenuTree(ctx context.Context, rootID int64) []*tree.NodeAdapter[ent.Menu] {
	// Query all menus with a large limit to ensure all menus are returned
	menus, err := uc.menu.ListMenus(ctx, ListLimit(1000))
	if err != nil {
		return []*tree.NodeAdapter[ent.Menu]{}
	}

	return BuildMenuTree(menus, rootID)
}

// GetUserMenus gets all menus a user can view.
func (uc *MenuUsecase) GetUserMenus(ctx context.Context, userID int64) ([]*ent.Menu, error) {
	// Try OpenFGA first
	menuIDs, err := uc.authz.GetUserMenus(ctx, userID)
	if err != nil {
		log.Errorf("OpenFGA GetUserMenus failed: %v", err)
		return nil, err
	}
	if len(menuIDs) == 0 {
		return []*ent.Menu{}, nil
	}

	// First pass: batch get all menus
	menus, err := uc.menu.FindByIDs(ctx, menuIDs)
	if err != nil {
		log.Errorf("OpenFGA GetUserMenus failed: %v", err)
		return nil, err
	}
	if len(menus) == 0 {
		return []*ent.Menu{}, nil
	}

	// Collect menu IDs and parent IDs
	menuIDSet := make(map[int64]bool)
	parentIDSet := make(map[int64]bool)
	for _, menu := range menus {
		menuIDSet[menu.ID] = true
		if menu.Pid != 0 {
			parentIDSet[menu.Pid] = true
		}
	}

	// Second pass: batch get parent menus
	if len(parentIDSet) > 0 {
		parentIDs := make([]int64, 0, len(parentIDSet))
		for id := range parentIDSet {
			parentIDs = append(parentIDs, id)
		}
		parents, err := uc.menu.FindByIDs(ctx, parentIDs)
		if err == nil {
			for _, parent := range parents {
				if !menuIDSet[parent.ID] {
					menus = append(menus, parent)
					menuIDSet[parent.ID] = true
				}
			}
		}
	}

	return menus, nil
}

// GetUserMenuTree gets the menu tree for a user.
func (uc *MenuUsecase) GetUserMenuTree(ctx context.Context, userID, rootID int64) []*tree.NodeAdapter[ent.Menu] {
	// Get user's menus
	menus, err := uc.GetUserMenus(ctx, userID)
	if err != nil {
		return []*tree.NodeAdapter[ent.Menu]{}
	}

	return BuildMenuTree(menus, rootID)
}

// GrantMenuPermission grants a menu permission to a role.
func (uc *MenuUsecase) GrantMenuPermission(ctx context.Context, roleID, menuID int64, permission string) error {
	// Verify menu exists
	if _, err := uc.menu.FindByID(ctx, menuID); err != nil {
		return err
	}

	// Grant permission in OpenFGA
	return uc.authz.GrantMenuPermission(ctx, roleID, menuID, permission)
}

// RevokeMenuPermission revokes a menu permission from a role.
func (uc *MenuUsecase) RevokeMenuPermission(ctx context.Context, roleID, menuID int64, permission string) error {
	// Verify menu exists
	if _, err := uc.menu.FindByID(ctx, menuID); err != nil {
		return err
	}

	// Revoke permission in OpenFGA
	return uc.authz.RevokeMenuPermission(ctx, roleID, menuID, permission)
}

// CheckMenuAccess checks if a user can view a menu.
func (uc *MenuUsecase) CheckMenuAccess(ctx context.Context, userID, menuID int64) (bool, error) {
	return uc.authz.CheckMenuAccess(ctx, userID, menuID)
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// ListMenusWithAuth 列出菜单
func (uc *MenuUsecase) ListMenusWithAuth(ctx context.Context, req *v1.ListMenusRequest) (*v1.ListMenusResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("title", filtering.TypeString),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("type", filtering.TypeInt),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("pid", filtering.TypeInt),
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

	menus, err := uc.ListMenus(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
	)
	if err != nil {
		return nil, err
	}

	return &v1.ListMenusResponse{
		Items: convertMenuTreeList(BuildMenuTree(menus, 0)),
	}, nil
}

// GetMenuWithAuth 获取菜单
func (uc *MenuUsecase) GetMenuWithAuth(ctx context.Context, req *v1.GetMenuRequest) (*v1.MenuNode, error) {
	menu, err := uc.GetMenu(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertMenu(menu), nil
}

// CreateMenuWithAuth 创建菜单
func (uc *MenuUsecase) CreateMenuWithAuth(ctx context.Context, req *v1.MenuNode) (*v1.MenuNode, error) {
	menuCreate := &ent.Menu{
		ID:         req.Id,
		Pid:        req.Pid,
		Title:      req.Title,
		Name:       req.Name,
		Path:       req.Path,
		Icon:       req.Icon,
		Type:       int(req.Type),
		Redirect:   req.Redirect,
		Component:  req.Component,
		AlwaysShow: int(req.AlwaysShow),
		IsRoot:     int(req.IsRoot),
		IsFrame:    int(req.IsFrame),
		FrameSrc:   req.FrameSrc,
		KeepAlive:  int(req.KeepAlive),
		Hidden:     int(req.Hidden),
		Affix:      int(req.Affix),
		Sort:       int(req.Sort),
		Remark:     req.Remark,
		Status:     int(req.Status),
	}

	created, err := uc.CreateMenu(ctx, menuCreate)
	if err != nil {
		return nil, err
	}
	return convertMenu(created), nil
}

// UpdateMenuWithAuth 更新菜单
func (uc *MenuUsecase) UpdateMenuWithAuth(ctx context.Context, req *v1.MenuNode) (*v1.MenuNode, error) {
	menuUpdate := &ent.Menu{
		ID:         req.Id,
		Pid:        req.Pid,
		Title:      req.Title,
		Name:       req.Name,
		Path:       req.Path,
		Icon:       req.Icon,
		Type:       int(req.Type),
		Redirect:   req.Redirect,
		Component:  req.Component,
		AlwaysShow: int(req.AlwaysShow),
		IsRoot:     int(req.IsRoot),
		IsFrame:    int(req.IsFrame),
		FrameSrc:   req.FrameSrc,
		KeepAlive:  int(req.KeepAlive),
		Hidden:     int(req.Hidden),
		Affix:      int(req.Affix),
		Sort:       int(req.Sort),
		Remark:     req.Remark,
		Status:     int(req.Status),
	}

	updated, err := uc.UpdateMenu(ctx, menuUpdate)
	if err != nil {
		return nil, err
	}
	return convertMenu(updated), nil
}

// DeleteMenuWithAuth 删除菜单
func (uc *MenuUsecase) DeleteMenuWithAuth(ctx context.Context, req *v1.DeleteMenuRequest) (*emptypb.Empty, error) {
	if err := uc.DeleteMenu(ctx, req.Id); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// accessMenuNodeFromEnt converts ent.Menu to v1.AccessMenuNode
func accessMenuNodeFromEnt(m *ent.Menu) *v1.AccessMenuNode {
	return &v1.AccessMenuNode{
		Id:        m.ID,
		Pid:       m.Pid,
		Title:     m.Title,
		Name:      m.Name,
		Path:      m.Path,
		Icon:      m.Icon,
		Type:      int32(m.Type),
		Component: m.Component,
		Redirect:  m.Redirect,
		IsRoot:    int32(m.IsRoot),
		IsFrame:   int32(m.IsFrame),
		Remark:    m.Remark,
		Sort:      int32(m.Sort),
		Status:    int32(m.Status),
		Meta: &v1.MenuMeta{
			Hidden:     m.Hidden == 1,
			KeepAlive:  m.KeepAlive == 1,
			Affix:      m.Affix == 1,
			FrameSrc:   m.FrameSrc,
			AlwaysShow: m.AlwaysShow == 1,
		},
	}
}

// accessMenuNodeTreeFromEntTree converts ent menu tree to v1.AccessMenuNode tree
func accessMenuNodeTreeFromEntTree(trees []*tree.NodeAdapter[ent.Menu]) []*v1.AccessMenuNode {
	nodes := make([]*v1.AccessMenuNode, 0, len(trees))
	for _, t := range trees {
		if t == nil || t.Node == nil {
			continue
		}
		node := accessMenuNodeFromEnt(t.Node)
		node.Children = accessMenuNodeTreeFromEntTree(t.Children)
		nodes = append(nodes, node)
	}
	return nodes
}