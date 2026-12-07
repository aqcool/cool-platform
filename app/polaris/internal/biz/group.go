package biz

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	GroupStatusEnabled  = 1
	GroupStatusDisabled = 2

	GroupTypeOrg   = "org"
	GroupTypeGroup = "group"
)

var (
	// ErrGroupNotFound 用户组不存在
	ErrGroupNotFound = errors.NotFound("GROUP_NOT_FOUND", "用户组不存在")
)

func normalizeGroupType(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case GroupTypeOrg:
		return GroupTypeOrg
	default:
		return GroupTypeGroup
	}
}

func uniquePositiveIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result
}

// CollectDescendantGroupIDs 返回指定用户组及所有子孙用户组 ID（含自身，自动防环）。
func CollectDescendantGroupIDs(groups []*ent.UserGroup, rootID int64) []int64 {
	if rootID <= 0 {
		return nil
	}
	childrenByParent := make(map[int64][]int64, len(groups))
	for _, g := range groups {
		if g != nil {
			childrenByParent[g.ParentID] = append(childrenByParent[g.ParentID], g.ID)
		}
	}
	seen := map[int64]struct{}{rootID: {}}
	result := []int64{rootID}
	for i := 0; i < len(result); i++ {
		for _, childID := range childrenByParent[result[i]] {
			if _, ok := seen[childID]; !ok {
				seen[childID] = struct{}{}
				result = append(result, childID)
			}
		}
	}
	return result
}

// GroupMemberRecord 聚合用户组成员账号、主归属标记与加入时间。
type GroupMemberRecord struct {
	Account   *ent.Account
	IsPrimary bool
	JoinedAt  time.Time
}

// GroupRepo 定义用户组及成员关系持久化仓储接口。
type GroupRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.UserGroup, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*ent.UserGroup, error)
	FindByCode(ctx context.Context, code string) (*ent.UserGroup, error)
	ListGroups(ctx context.Context, opts ...ListOption) ([]*ent.UserGroup, int, error)
	ListAllGroups(ctx context.Context, tenantID int64) ([]*ent.UserGroup, error)
	HasChildren(ctx context.Context, groupID int64) (bool, error)
	CountMembersByGroupIDs(ctx context.Context, groupIDs []int64) (map[int64]int32, error)
	CreateGroup(ctx context.Context, group *ent.UserGroup) (*ent.UserGroup, error)
	UpdateGroup(ctx context.Context, group *ent.UserGroup) (*ent.UserGroup, error)
	DeleteGroup(ctx context.Context, id int64) error
	ListMembers(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]*GroupMemberRecord, int, error)
	AddMembers(ctx context.Context, tenantID, groupID int64, accountIDs []int64) ([]int64, error)
	RemoveMembers(ctx context.Context, tenantID, groupID int64, accountIDs []int64) ([]int64, error)
	SetMemberPrimary(ctx context.Context, tenantID, groupID, accountID int64) (added bool, err error)
	GetAccountGroupIDs(ctx context.Context, accountID int64) ([]int64, error)
	GetAccountGroupIDsMap(ctx context.Context, accountIDs []int64) (map[int64][]int64, error)
	GetAccountPrimaryGroupID(ctx context.Context, accountID int64) (int64, error)
	GetAccountPrimaryGroupMap(ctx context.Context, accountIDs []int64) (map[int64]int64, error)
	ListAllMemberIDs(ctx context.Context, tenantID, groupID int64) ([]int64, error)
	ListMemberIDsByGroupIDs(ctx context.Context, tenantID int64, groupIDs []int64) ([]int64, error)
	GetAccountGroupCodes(ctx context.Context, accountID int64) ([]string, error)
	SyncAccountGroups(ctx context.Context, tenantID, accountID int64, groupIDs []int64, primaryGroupID int64) (added []int64, removed []int64, err error)
	RemoveAccountFromAllGroups(ctx context.Context, tenantID, accountID int64) error
}

// GroupUsecase 编排用户组管理、成员绑定与 OpenFGA 角色继承。
type GroupUsecase struct {
	group   GroupRepo
	role    RoleRepo
	account AccountRepo
	authz   AuthorizationService
}

// NewGroupUsecase 创建用户组业务逻辑实例。
func NewGroupUsecase(repo GroupRepo, roleRepo RoleRepo, accountRepo AccountRepo, authz AuthorizationService) *GroupUsecase {
	return &GroupUsecase{
		group:   repo,
		role:    roleRepo,
		account: accountRepo,
		authz:   authz,
	}
}

func convertGroup(po *ent.UserGroup, memberCount int32, leaderName string) *v1.UserGroup {
	return &v1.UserGroup{
		Id:          po.ID,
		ParentId:    po.ParentID,
		Type:        normalizeGroupType(po.Type),
		LeaderId:    po.LeaderID,
		LeaderName:  leaderName,
		Code:        po.Code,
		Name:        po.Name,
		Description: po.Description,
		Sort:        int32(po.Sort),
		Status:      int32(po.Status),
		MemberCount: memberCount,
		CreatedAt:   timestamppb.New(po.CreatedAt),
		UpdatedAt:   timestamppb.New(po.UpdatedAt),
	}
}

func formatAccountDisplayName(a *ent.Account) string {
	if a == nil {
		return ""
	}
	if strings.TrimSpace(a.RealName) != "" {
		return strings.TrimSpace(a.RealName)
	}
	if strings.TrimSpace(a.Name) != "" {
		return strings.TrimSpace(a.Name)
	}
	return strings.TrimSpace(a.Username)
}

func (uc *GroupUsecase) resolveLeaderNames(ctx context.Context, groups []*ent.UserGroup) map[int64]string {
	result := make(map[int64]string)
	if uc.account == nil || len(groups) == 0 {
		return result
	}
	idSet := make(map[int64]struct{})
	ids := make([]int64, 0, len(groups))
	for _, g := range groups {
		if g != nil && g.LeaderID > 0 {
			if _, ok := idSet[g.LeaderID]; !ok {
				idSet[g.LeaderID] = struct{}{}
				ids = append(ids, g.LeaderID)
			}
		}
	}
	if len(ids) == 0 {
		return result
	}
	accounts, err := uc.account.FindByIDs(ctx, ids)
	if err != nil {
		return result
	}
	for _, acc := range accounts {
		result[acc.ID] = formatAccountDisplayName(acc)
	}
	return result
}

func (uc *GroupUsecase) validateParentGroup(ctx context.Context, tenantID, selfID, parentID int64) error {
	if parentID <= 0 {
		return nil
	}
	if selfID > 0 && parentID == selfID {
		return errors.BadRequest("GROUP_INVALID_PARENT", "上级用户组不能设置为自己")
	}
	allGroups, err := uc.group.ListAllGroups(ctx, tenantID)
	if err != nil {
		return err
	}
	byID := make(map[int64]*ent.UserGroup, len(allGroups))
	for _, g := range allGroups {
		byID[g.ID] = g
	}
	if _, ok := byID[parentID]; !ok {
		return errors.BadRequest("GROUP_PARENT_NOT_FOUND", "上级用户组不存在")
	}
	if selfID <= 0 {
		return nil
	}
	// 沿父链向上检测，防止形成环状层级。
	visited := make(map[int64]struct{})
	curr := parentID
	for curr > 0 {
		if curr == selfID {
			return errors.BadRequest("GROUP_CYCLE", "不能将子级用户组设为上级，避免形成循环层级")
		}
		if _, seen := visited[curr]; seen {
			break
		}
		visited[curr] = struct{}{}
		node := byID[curr]
		if node == nil {
			break
		}
		curr = node.ParentID
	}
	return nil
}

func (uc *GroupUsecase) validateLeaderAccount(ctx context.Context, tenantID, leaderID int64) (string, error) {
	if leaderID <= 0 || uc.account == nil {
		return "", nil
	}
	acc, err := uc.account.FindByID(ctx, leaderID)
	if err != nil {
		if stderrors.Is(err, ErrAccountNotFound) {
			return "", errors.BadRequest("GROUP_LEADER_NOT_FOUND", "负责人账号不存在")
		}
		return "", err
	}
	if acc.TenantID != tenantID {
		return "", errors.BadRequest("GROUP_LEADER_NOT_FOUND", "负责人账号不属于当前租户")
	}
	return formatAccountDisplayName(acc), nil
}

func (uc *GroupUsecase) ListGroups(ctx context.Context, req *v1.ListGroupsRequest) (*v1.ListGroupsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("code", filtering.TypeString),
		filtering.DeclareIdent("type", filtering.TypeString),
		filtering.DeclareIdent("parent_id", filtering.TypeInt),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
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

	groups, total, err := uc.group.ListGroups(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	)
	if err != nil {
		return nil, err
	}

	groupIDs := make([]int64, 0, len(groups))
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID)
	}
	counts, err := uc.group.CountMembersByGroupIDs(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	leaderNames := uc.resolveLeaderNames(ctx, groups)

	items := make([]*v1.UserGroup, 0, len(groups))
	for _, g := range groups {
		items = append(items, convertGroup(g, counts[g.ID], leaderNames[g.LeaderID]))
	}
	return &v1.ListGroupsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

func (uc *GroupUsecase) GetGroup(ctx context.Context, req *v1.GetGroupRequest) (*v1.UserGroup, error) {
	po, err := uc.group.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	counts, err := uc.group.CountMembersByGroupIDs(ctx, []int64{po.ID})
	if err != nil {
		return nil, err
	}
	leaderNames := uc.resolveLeaderNames(ctx, []*ent.UserGroup{po})
	return convertGroup(po, counts[po.ID], leaderNames[po.LeaderID]), nil
}

func (uc *GroupUsecase) CreateGroup(ctx context.Context, req *v1.UserGroup) (*v1.UserGroup, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if name == "" || code == "" {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组名称和编码不能为空")
	}
	existing, err := uc.group.FindByCode(ctx, code)
	if err != nil && !stderrors.Is(err, ErrGroupNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.Conflict("GROUP_CODE_EXISTS", "用户组编码已存在")
	}

	tenantID := middleware.GetTenantIDFromContext(ctx)
	if err := uc.validateParentGroup(ctx, tenantID, 0, req.ParentId); err != nil {
		return nil, err
	}
	leaderName, err := uc.validateLeaderAccount(ctx, tenantID, req.LeaderId)
	if err != nil {
		return nil, err
	}

	status := int(req.Status)
	if status != GroupStatusEnabled && status != GroupStatusDisabled {
		status = GroupStatusEnabled
	}

	created, err := uc.group.CreateGroup(ctx, &ent.UserGroup{
		ParentID:    req.ParentId,
		Type:        normalizeGroupType(req.Type),
		LeaderID:    req.LeaderId,
		Name:        name,
		Code:        code,
		Description: strings.TrimSpace(req.Description),
		Sort:        int(req.Sort),
		Status:      status,
	})
	if err != nil {
		return nil, err
	}

	if uc.authz != nil {
		if err := uc.authz.EnsureGroupScope(ctx, created.TenantID, created.ID); err != nil {
			return nil, err
		}
		if created.Status == GroupStatusEnabled && created.ParentID > 0 {
			if err := uc.authz.SyncGroupParent(ctx, created.TenantID, created.ID, 0, created.ParentID); err != nil {
				return nil, err
			}
		}
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "group.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceGroup,
		TargetType:    "group",
		TargetID:      auditID(created.ID),
		TargetName:    created.Name,
		Summary:       fmt.Sprintf("创建用户组 %s", created.Name),
		Representation: map[string]any{
			"name":      created.Name,
			"code":      created.Code,
			"type":      created.Type,
			"parent_id": created.ParentID,
			"leader_id": created.LeaderID,
			"status":    created.Status,
		},
	})
	return convertGroup(created, 0, leaderName), nil
}

func (uc *GroupUsecase) UpdateGroup(ctx context.Context, req *v1.UserGroup) (*v1.UserGroup, error) {
	if req.Id <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	existing, err := uc.group.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = existing.Name
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = existing.Code
	}
	if code != existing.Code {
		conflict, findErr := uc.group.FindByCode(ctx, code)
		if findErr != nil && !stderrors.Is(findErr, ErrGroupNotFound) {
			return nil, findErr
		}
		if conflict != nil {
			return nil, errors.Conflict("GROUP_CODE_EXISTS", "用户组编码已存在")
		}
	}

	if err := uc.validateParentGroup(ctx, existing.TenantID, existing.ID, req.ParentId); err != nil {
		return nil, err
	}
	leaderName, err := uc.validateLeaderAccount(ctx, existing.TenantID, req.LeaderId)
	if err != nil {
		return nil, err
	}

	groupType := existing.Type
	if strings.TrimSpace(req.Type) != "" {
		groupType = normalizeGroupType(req.Type)
	}

	status := int(req.Status)
	if status != GroupStatusEnabled && status != GroupStatusDisabled {
		status = existing.Status
	}

	updated, err := uc.group.UpdateGroup(ctx, &ent.UserGroup{
		ID:          existing.ID,
		ParentID:    req.ParentId,
		Type:        groupType,
		LeaderID:    req.LeaderId,
		Name:        name,
		Code:        code,
		Description: strings.TrimSpace(req.Description),
		Sort:        int(req.Sort),
		Status:      status,
	})
	if err != nil {
		return nil, err
	}

	if uc.authz != nil {
		if existing.Status != updated.Status {
			memberIDs, listErr := uc.group.ListAllMemberIDs(ctx, updated.TenantID, updated.ID)
			if listErr != nil {
				return nil, listErr
			}
			if updated.Status == GroupStatusDisabled {
				if err := uc.authz.RemoveGroupMembers(ctx, updated.TenantID, updated.ID, memberIDs); err != nil {
					return nil, err
				}
				if existing.ParentID > 0 {
					if err := uc.authz.SyncGroupParent(ctx, updated.TenantID, updated.ID, existing.ParentID, 0); err != nil {
						return nil, err
					}
				}
			} else if updated.Status == GroupStatusEnabled {
				if err := uc.authz.EnsureGroupScope(ctx, updated.TenantID, updated.ID); err != nil {
					return nil, err
				}
				if err := uc.authz.AddGroupMembers(ctx, updated.TenantID, updated.ID, memberIDs); err != nil {
					return nil, err
				}
				if updated.ParentID > 0 {
					if err := uc.authz.SyncGroupParent(ctx, updated.TenantID, updated.ID, 0, updated.ParentID); err != nil {
						return nil, err
					}
				}
			}
		} else if updated.Status == GroupStatusEnabled && existing.ParentID != updated.ParentID {
			if err := uc.authz.SyncGroupParent(ctx, updated.TenantID, updated.ID, existing.ParentID, updated.ParentID); err != nil {
				return nil, err
			}
		}
	}

	counts, err := uc.group.CountMembersByGroupIDs(ctx, []int64{updated.ID})
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "group.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceGroup,
		TargetType:    "group",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.Name,
		Summary:       fmt.Sprintf("更新用户组 %s", updated.Name),
		Representation: map[string]any{
			"name_before": existing.Name,
			"name_after":  updated.Name,
			"code":        updated.Code,
			"type":        updated.Type,
			"parent_id":   updated.ParentID,
			"leader_id":   updated.LeaderID,
			"status":      updated.Status,
		},
	})
	return convertGroup(updated, counts[updated.ID], leaderName), nil
}

func (uc *GroupUsecase) DeleteGroup(ctx context.Context, req *v1.DeleteGroupRequest) (*emptypb.Empty, error) {
	if req.Id <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	existing, err := uc.group.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	hasChildren, err := uc.group.HasChildren(ctx, existing.ID)
	if err != nil {
		return nil, err
	}
	if hasChildren {
		return nil, errors.BadRequest("GROUP_HAS_CHILDREN", "该用户组下仍存在子用户组，请先移出或删除子用户组")
	}

	if uc.authz != nil {
		if err := uc.authz.DeleteGroup(ctx, existing.TenantID, existing.ID); err != nil {
			return nil, err
		}
	}
	if err := uc.group.DeleteGroup(ctx, existing.ID); err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      existing.TenantID,
		EventType:     "group.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceGroup,
		TargetType:    "group",
		TargetID:      auditID(existing.ID),
		TargetName:    existing.Name,
		Summary:       fmt.Sprintf("删除用户组 %s", existing.Name),
	})
	return &emptypb.Empty{}, nil
}

func (uc *GroupUsecase) ListGroupMembers(ctx context.Context, req *v1.ListGroupMembersRequest) (*v1.ListGroupMembersResponse, error) {
	if req.GroupId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	if _, err := uc.group.FindByID(ctx, req.GroupId); err != nil {
		return nil, err
	}

	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}

	records, total, err := uc.group.ListMembers(ctx, req.GroupId, req.Keyword, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.GroupMember, 0, len(records))
	for _, rec := range records {
		if rec == nil || rec.Account == nil {
			continue
		}
		a := rec.Account
		items = append(items, &v1.GroupMember{
			Id:        a.ID,
			Username:  a.Username,
			RealName:  a.RealName,
			Avatar:    a.Avatar,
			Email:     a.Email,
			Mobile:    a.Mobile,
			Status:    int32(a.Status),
			IsPrimary: rec.IsPrimary,
			JoinedAt:  timestamppb.New(rec.JoinedAt),
		})
	}
	return &v1.ListGroupMembersResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

func (uc *GroupUsecase) AddGroupMembers(ctx context.Context, req *v1.AddGroupMembersRequest) (*emptypb.Empty, error) {
	if req.GroupId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	group, err := uc.group.FindByID(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}

	userIDs := uniquePositiveIDs(req.UserIds)
	if len(userIDs) == 0 {
		return &emptypb.Empty{}, nil
	}

	validIDs := make([]int64, 0, len(userIDs))
	userNames := make([]string, 0, len(userIDs))
	targets := make([]AuditTarget, 0, len(userIDs))
	for _, uid := range userIDs {
		acct, findErr := uc.account.FindByID(ctx, uid)
		if findErr != nil {
			return nil, findErr
		}
		if acct.TenantID != group.TenantID {
			return nil, ErrAccountNotFound
		}
		validIDs = append(validIDs, acct.ID)
		userNames = append(userNames, acct.Username)
		targets = append(targets, auditTarget("user", acct.ID, acct.Username))
	}

	addedIDs, err := uc.group.AddMembers(ctx, group.TenantID, group.ID, validIDs)
	if err != nil {
		return nil, err
	}
	if uc.authz != nil && len(addedIDs) > 0 && group.Status == GroupStatusEnabled {
		if err := uc.authz.AddGroupMembers(ctx, group.TenantID, group.ID, addedIDs); err != nil {
			return nil, err
		}
	}

	if len(addedIDs) > 0 {
		RecordAdminEvent(ctx, AdminEventRecord{
			TenantID:      group.TenantID,
			EventType:     "group.member.added",
			OperationType: AdminOperationUpdate,
			ResourceType:  AdminResourceGroupMembership,
			TargetType:    "group",
			TargetID:      auditID(group.ID),
			TargetName:    group.Name,
			Targets:       targets,
			Summary:       fmt.Sprintf("用户组 %s 新增 %d 名成员", group.Name, len(addedIDs)),
			Representation: map[string]any{
				"user_ids":   addedIDs,
				"user_names": userNames,
			},
		})
	}
	return &emptypb.Empty{}, nil
}

func (uc *GroupUsecase) RemoveGroupMembers(ctx context.Context, req *v1.RemoveGroupMembersRequest) (*emptypb.Empty, error) {
	if req.GroupId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	group, err := uc.group.FindByID(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	userIDs := uniquePositiveIDs(req.UserIds)
	if len(userIDs) == 0 {
		return &emptypb.Empty{}, nil
	}

	tenantID := group.TenantID
	if tenantID <= 0 {
		tenantID = middleware.GetTenantIDFromContext(ctx)
	}
	removedIDs, err := uc.group.RemoveMembers(ctx, tenantID, group.ID, userIDs)
	if err != nil {
		return nil, err
	}
	if uc.authz != nil && len(removedIDs) > 0 {
		if err := uc.authz.RemoveGroupMembers(ctx, tenantID, group.ID, removedIDs); err != nil {
			return nil, err
		}
	}

	if len(removedIDs) > 0 {
		targets := make([]AuditTarget, 0, len(removedIDs))
		for _, uid := range removedIDs {
			targets = append(targets, auditTarget("user", uid, ""))
		}
		RecordAdminEvent(ctx, AdminEventRecord{
			TenantID:      group.TenantID,
			EventType:     "group.member.removed",
			OperationType: AdminOperationUpdate,
			ResourceType:  AdminResourceGroupMembership,
			TargetType:    "group",
			TargetID:      auditID(group.ID),
			TargetName:    group.Name,
			Targets:       targets,
			Summary:       fmt.Sprintf("从用户组 %s 移出 %d 名成员", group.Name, len(removedIDs)),
			Representation: map[string]any{
				"user_ids": removedIDs,
			},
		})
	}
	return &emptypb.Empty{}, nil
}

func (uc *GroupUsecase) GetGroupRoles(ctx context.Context, req *v1.GetGroupRolesRequest) (*v1.GetGroupRolesResponse, error) {
	if req.GroupId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	group, err := uc.group.FindByID(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	if uc.authz == nil || uc.role == nil {
		return &v1.GetGroupRolesResponse{}, nil
	}

	roleIDs, err := uc.authz.GetGroupRoles(ctx, group.TenantID, group.ID)
	if err != nil {
		return nil, err
	}
	allRoleIDSet := make(map[int64]struct{}, len(roleIDs))
	allRoleIDs := make([]int64, 0, len(roleIDs))
	directSet := make(map[int64]struct{}, len(roleIDs))
	for _, rid := range roleIDs {
		directSet[rid] = struct{}{}
		if _, ok := allRoleIDSet[rid]; !ok {
			allRoleIDSet[rid] = struct{}{}
			allRoleIDs = append(allRoleIDs, rid)
		}
	}

	type inheritedRef struct {
		roleID          int64
		sourceGroupID   int64
		sourceGroupName string
	}
	var inheritedRefs []inheritedRef
	if req.IncludeInherited && group.ParentID > 0 {
		allGroups, listErr := uc.group.ListAllGroups(ctx, group.TenantID)
		if listErr != nil {
			return nil, listErr
		}
		groupMap := make(map[int64]*ent.UserGroup, len(allGroups))
		for _, g := range allGroups {
			groupMap[g.ID] = g
		}
		visitedGroups := map[int64]struct{}{group.ID: {}}
		seenInheritedRole := make(map[int64]struct{})
		currParentID := group.ParentID
		for currParentID > 0 {
			if _, seen := visitedGroups[currParentID]; seen {
				break
			}
			visitedGroups[currParentID] = struct{}{}
			anc := groupMap[currParentID]
			if anc == nil {
				break
			}
			ancRoleIDs, ancErr := uc.authz.GetGroupRoles(ctx, group.TenantID, anc.ID)
			if ancErr != nil {
				return nil, ancErr
			}
			for _, rid := range ancRoleIDs {
				if _, isDirect := directSet[rid]; isDirect {
					continue
				}
				if _, already := seenInheritedRole[rid]; already {
					continue
				}
				seenInheritedRole[rid] = struct{}{}
				inheritedRefs = append(inheritedRefs, inheritedRef{
					roleID:          rid,
					sourceGroupID:   anc.ID,
					sourceGroupName: anc.Name,
				})
				if _, ok := allRoleIDSet[rid]; !ok {
					allRoleIDSet[rid] = struct{}{}
					allRoleIDs = append(allRoleIDs, rid)
				}
			}
			currParentID = anc.ParentID
		}
	}

	if len(allRoleIDs) == 0 {
		return &v1.GetGroupRolesResponse{}, nil
	}

	roles, err := uc.role.FindByIDs(ctx, allRoleIDs)
	if err != nil {
		return nil, err
	}
	roleMap := make(map[int64]*v1.Role, len(roles))
	for _, r := range roles {
		roleMap[r.ID] = ConvertRole(r)
	}

	items := make([]*v1.Role, 0, len(roleIDs))
	for _, rid := range roleIDs {
		if pr := roleMap[rid]; pr != nil {
			items = append(items, pr)
		}
	}
	inheritedItems := make([]*v1.GroupInheritedRole, 0, len(inheritedRefs))
	for _, ref := range inheritedRefs {
		if pr := roleMap[ref.roleID]; pr != nil {
			inheritedItems = append(inheritedItems, &v1.GroupInheritedRole{
				Role:            pr,
				SourceGroupId:   ref.sourceGroupID,
				SourceGroupName: ref.sourceGroupName,
			})
		}
	}
	return &v1.GetGroupRolesResponse{
		Items:          items,
		InheritedItems: inheritedItems,
	}, nil
}

func (uc *GroupUsecase) SetGroupRoles(ctx context.Context, req *v1.SetGroupRolesRequest) (*emptypb.Empty, error) {
	if req.GroupId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 不能为空")
	}
	group, err := uc.group.FindByID(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}

	targetIDs := uniquePositiveIDs(req.RoleIds)
	roleNameMap := make(map[int64]string, len(targetIDs))
	if len(targetIDs) > 0 && uc.role != nil {
		roles, findErr := uc.role.FindByIDs(ctx, targetIDs)
		if findErr != nil {
			return nil, findErr
		}
		if len(roles) != len(targetIDs) {
			return nil, ErrRoleNotFound
		}
		for _, r := range roles {
			roleNameMap[r.ID] = r.Name
		}
	}

	if uc.authz == nil {
		return &emptypb.Empty{}, nil
	}

	existingIDs, err := uc.authz.GetGroupRoles(ctx, group.TenantID, group.ID)
	if err != nil {
		return nil, err
	}

	existingSet := make(map[int64]struct{}, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id] = struct{}{}
	}
	targetSet := make(map[int64]struct{}, len(targetIDs))
	for _, id := range targetIDs {
		targetSet[id] = struct{}{}
	}

	var addedIDs, removedIDs []int64
	var toAdd []int64
	for _, id := range targetIDs {
		if _, ok := existingSet[id]; !ok {
			toAdd = append(toAdd, id)
		}
	}
	if err := ensureCallerCanGrantRoles(ctx, uc.role, nil, uc.authz, toAdd); err != nil {
		return nil, err
	}
	for _, id := range toAdd {
		if err := uc.authz.AssignGroupRole(ctx, group.TenantID, group.ID, id); err != nil {
			return nil, err
		}
		addedIDs = append(addedIDs, id)
	}
	for _, id := range existingIDs {
		if _, ok := targetSet[id]; !ok {
			if err := uc.authz.RevokeGroupRole(ctx, group.TenantID, group.ID, id); err != nil {
				return nil, err
			}
			removedIDs = append(removedIDs, id)
		}
	}

	if len(addedIDs) > 0 || len(removedIDs) > 0 {
		if len(removedIDs) > 0 && uc.role != nil {
			if removedRoles, rErr := uc.role.FindByIDs(ctx, removedIDs); rErr == nil {
				for _, r := range removedRoles {
					roleNameMap[r.ID] = r.Name
				}
			}
		}
		targets := make([]AuditTarget, 0, len(addedIDs)+len(removedIDs))
		for _, id := range addedIDs {
			targets = append(targets, auditTarget("role", id, roleNameMap[id]))
		}
		for _, id := range removedIDs {
			targets = append(targets, auditTarget("role", id, roleNameMap[id]))
		}
		RecordAdminEvent(ctx, AdminEventRecord{
			TenantID:      group.TenantID,
			EventType:     "group.role.updated",
			OperationType: AdminOperationUpdate,
			ResourceType:  AdminResourceGroupRoleMapping,
			TargetType:    "group",
			TargetID:      auditID(group.ID),
			TargetName:    group.Name,
			Targets:       targets,
			Summary:       fmt.Sprintf("变更用户组 %s 关联角色（新增 %d / 移除 %d）", group.Name, len(addedIDs), len(removedIDs)),
			Representation: map[string]any{
				"added_role_ids":   addedIDs,
				"removed_role_ids": removedIDs,
				"role_ids":         targetIDs,
			},
		})
	}
	return &emptypb.Empty{}, nil
}

// SetGroupMemberPrimary 将指定用户组设为成员的主归属组织/组。
func (uc *GroupUsecase) SetGroupMemberPrimary(ctx context.Context, req *v1.SetGroupMemberPrimaryRequest) (*emptypb.Empty, error) {
	if req.GroupId <= 0 || req.UserId <= 0 {
		return nil, errors.BadRequest("GROUP_INVALID", "用户组 ID 和用户 ID 不能为空")
	}
	group, err := uc.group.FindByID(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	acct, err := uc.account.FindByID(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if acct.TenantID != group.TenantID {
		return nil, ErrAccountNotFound
	}
	added, err := uc.group.SetMemberPrimary(ctx, group.TenantID, group.ID, acct.ID)
	if err != nil {
		return nil, err
	}
	if added && uc.authz != nil && group.Status == GroupStatusEnabled {
		if err := uc.authz.AddGroupMembers(ctx, group.TenantID, group.ID, []int64{acct.ID}); err != nil {
			return nil, err
		}
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      group.TenantID,
		EventType:     "group.member.primary_set",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceGroupMembership,
		TargetType:    "group",
		TargetID:      auditID(group.ID),
		TargetName:    group.Name,
		Targets:       []AuditTarget{auditTarget("user", acct.ID, acct.Username)},
		Summary:       fmt.Sprintf("将用户组 %s 设为成员 %s 的主归属", group.Name, acct.Username),
	})
	return &emptypb.Empty{}, nil
}
