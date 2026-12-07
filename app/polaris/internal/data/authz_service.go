package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthclient"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/permission"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/role"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/roleinclusion"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/tenant"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroup"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroupmember"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzOpenFGA "github.com/aqcool/cool-platform/pkg/authz/openfga"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
)

var (
	_ biz.AuthorizationService = (*openfgaAuthzService)(nil)
	_ pkgAuthz.Service         = (*openfgaAuthzService)(nil)
)

type openfgaAuthzService struct {
	client      *authzOpenFGA.Client
	db          *ent.Client
	catalogDB   *sql.Driver
	permissions *pkgAuthz.PermissionCatalog
	log         *slog.Logger
}

func newOpenFGAAuthz(
	driverName string,
	source string,
	fgaCfg *config.OpenFGA,
	db *ent.Client,
	logger *slog.Logger,
) (*openfgaAuthzService, error) {
	if logger != nil {
		logger = logger.With("module", "core.authz.openfga")
	}
	catalogDriver, err := sql.Open(driverName, source)
	if err != nil {
		return nil, fmt.Errorf("open core authz permission catalog db: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fgaClient, err := authzOpenFGA.NewClient(ctx, fgaCfg, logger)
	if err != nil {
		_ = catalogDriver.Close()
		return nil, err
	}

	svc := &openfgaAuthzService{
		client:      fgaClient,
		db:          db,
		catalogDB:   catalogDriver,
		permissions: pkgAuthz.NewPermissionCatalog(catalogDriver),
		log:         logger,
	}

	if err := svc.BootstrapAndSync(ctx); err != nil {
		_ = catalogDriver.Close()
		return nil, fmt.Errorf("bootstrap and sync openfga tuples: %w", err)
	}

	return svc, nil
}

// Close 释放权限目录只读数据库连接。
func (s *openfgaAuthzService) Close() {
	if s != nil && s.catalogDB != nil {
		_ = s.catalogDB.Close()
	}
}

func strPtr(v string) *string {
	return &v
}

// Authorize 使用 OpenFGA 裁决身份主体是否拥有目标权限码。
func (s *openfgaAuthzService) Authorize(ctx context.Context, request pkgAuthz.Request) (bool, error) {
	if request.Permission == "" || request.Claims.TenantID <= 0 {
		return false, nil
	}

	switch request.Claims.SubjectType {
	case authn.SubjectAPIKey, authn.SubjectOAuthClient:
		return pkgAuthz.ClaimsGrantPermission(request.Claims, request.Permission), nil
	case authn.SubjectService:
		return false, nil
	case authn.SubjectUser:
	default:
		return false, nil
	}

	if request.Claims.UserID <= 0 {
		return false, nil
	}
	if request.Claims.IsSuper {
		return true, nil
	}

	return s.client.Check(
		ctx,
		authzOpenFGA.UserObject(request.Claims.UserID),
		"execute",
		authzOpenFGA.PermissionObject(request.Claims.TenantID, request.Permission),
		authzOpenFGA.BuildTimeWindowContext(time.Now().UTC()),
	)
}

// FindPermissionByPathMethod 根据 HTTP 路径和方法解析权威权限编码。
func (s *openfgaAuthzService) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	return s.permissions.FindPermissionByPathMethod(ctx, path, method)
}

func (s *openfgaAuthzService) resolveContextTenantID(ctx context.Context) int64 {
	if tid := pkgMiddleware.GetTenantIDFromContext(ctx); tid > 0 {
		return tid
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.TenantID > 0 {
		return claims.TenantID
	}
	return 0
}

func (s *openfgaAuthzService) resolveTenantForRole(ctx context.Context, roleID int64) (int64, error) {
	if tid := s.resolveContextTenantID(ctx); tid > 0 {
		return tid, nil
	}
	if s.db != nil && roleID > 0 {
		po, err := s.db.Role.Query().Where(role.IDEQ(roleID)).Only(pkgMiddleware.SkipTenantScope(ctx))
		if err == nil && po.TenantID > 0 {
			return po.TenantID, nil
		}
	}
	return 0, fmt.Errorf("missing tenant scope for role %d", roleID)
}

func (s *openfgaAuthzService) resolveTenantForUser(ctx context.Context, userID int64) (int64, error) {
	if tid := s.resolveContextTenantID(ctx); tid > 0 {
		return tid, nil
	}
	if s.db != nil && userID > 0 {
		po, err := s.db.Account.Query().Where(account.IDEQ(userID)).Only(pkgMiddleware.SkipTenantScope(ctx))
		if err == nil && po.TenantID > 0 {
			return po.TenantID, nil
		}
	}
	return 0, fmt.Errorf("missing tenant scope for user %d", userID)
}

func (s *openfgaAuthzService) listAllTenantIDs(ctx context.Context) ([]int64, error) {
	if s.db == nil {
		return nil, nil
	}
	tenants, err := s.db.Tenant.Query().Select(tenant.FieldID).All(pkgMiddleware.SkipTenantScope(ctx))
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(tenants))
	ids := make([]int64, 0, len(tenants))
	for _, t := range tenants {
		if t.ID > 0 {
			seen[t.ID] = struct{}{}
			ids = append(ids, t.ID)
		}
	}
	return ids, nil
}

// ==================== 角色管理 ====================

func (s *openfgaAuthzService) EnsureRoleScope(ctx context.Context, roleID, appID int64) error {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	writes := []client.ClientTupleKey{
		{
			User:     authzOpenFGA.TenantObject(tenantID),
			Relation: "tenant",
			Object:   roleObj,
		},
	}
	if appID > 0 {
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.AppObject(tenantID, appID),
			Relation: "application",
			Object:   roleObj,
		})
	}
	return s.client.Write(ctx, writes, nil)
}

func (s *openfgaAuthzService) SyncRoleInclusions(ctx context.Context, roleID int64, addedIncludedIDs, removedIncludedIDs []int64) error {
	if len(addedIncludedIDs) == 0 && len(removedIncludedIDs) == 0 {
		return nil
	}
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	compositeRoleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	writes := make([]client.ClientTupleKey, 0, len(addedIncludedIDs))
	for _, incID := range addedIncludedIDs {
		writes = append(writes, client.ClientTupleKey{
			User:     compositeRoleObj,
			Relation: "included_by",
			Object:   authzOpenFGA.RoleObject(tenantID, incID),
		})
	}
	deletes := make([]client.ClientTupleKeyWithoutCondition, 0, len(removedIncludedIDs))
	for _, incID := range removedIncludedIDs {
		deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
			User:     compositeRoleObj,
			Relation: "included_by",
			Object:   authzOpenFGA.RoleObject(tenantID, incID),
		})
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) DeleteRole(ctx context.Context, roleID int64) error {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	roleUserset := authzOpenFGA.RoleUserset(tenantID, roleID)

	var allTuples []openfga.Tuple
	queries := []struct {
		user   *string
		object *string
	}{
		{user: nil, object: &roleObj},
		{user: &roleObj, object: strPtr("role:")},
		{user: &roleUserset, object: strPtr("permission:")},
		{user: &roleUserset, object: strPtr("application:")},
	}
	for _, q := range queries {
		tuples, readErr := s.client.ReadTuples(ctx, q.user, nil, q.object)
		if readErr != nil {
			return readErr
		}
		allTuples = append(allTuples, tuples...)
	}

	deletes := tuplesToDeleteKeys(allTuples)
	if len(deletes) == 0 {
		return nil
	}
	return s.client.Write(ctx, nil, deletes)
}

func (s *openfgaAuthzService) AssignRole(ctx context.Context, userID, roleID int64) error {
	return s.AssignRoleWithValidity(ctx, userID, roleID, nil, nil)
}

func (s *openfgaAuthzService) AssignRoleWithValidity(ctx context.Context, userID, roleID int64, validFrom, validUntil *time.Time) error {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	userObj := authzOpenFGA.UserObject(userID)
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)

	// OpenFGA 写入同一三元组但不同 Condition 时会报冲突，先删后写保证幂等更新有效期。
	deletes := []client.ClientTupleKeyWithoutCondition{
		{
			User:     userObj,
			Relation: "direct_assignee",
			Object:   roleObj,
		},
	}
	writes := []client.ClientTupleKey{
		{
			User:      userObj,
			Relation:  "direct_assignee",
			Object:    roleObj,
			Condition: authzOpenFGA.BuildTimeWindowCondition(validFrom, validUntil),
		},
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) SyncRoleValidity(ctx context.Context, roleID int64, validFrom, validUntil *time.Time) error {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	existing, err := s.client.ReadTuples(ctx, nil, strPtr("direct_assignee"), &roleObj)
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		return nil
	}

	cond := authzOpenFGA.BuildTimeWindowCondition(validFrom, validUntil)
	deletes := make([]client.ClientTupleKeyWithoutCondition, 0, len(existing))
	writes := make([]client.ClientTupleKey, 0, len(existing))
	for _, tp := range existing {
		if strings.HasPrefix(tp.Key.User, "department:") {
			continue
		}
		user := tp.Key.User
		if strings.HasPrefix(user, "group:") && strings.HasSuffix(user, "#member") {
			user = strings.TrimSuffix(user, "#member") + "#member_or_sub"
		} else {
			deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
				User:     tp.Key.User,
				Relation: tp.Key.Relation,
				Object:   tp.Key.Object,
			})
		}
		writes = append(writes, client.ClientTupleKey{
			User:      user,
			Relation:  tp.Key.Relation,
			Object:    tp.Key.Object,
			Condition: cond,
		})
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) RevokeRole(ctx context.Context, userID, roleID int64) error {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	return s.client.Write(ctx, nil, []client.ClientTupleKeyWithoutCondition{
		{
			User:     authzOpenFGA.UserObject(userID),
			Relation: "direct_assignee",
			Object:   authzOpenFGA.RoleObject(tenantID, roleID),
		},
	})
}

func (s *openfgaAuthzService) GetUserRoles(ctx context.Context, userID int64) ([]int64, error) {
	tenantID, err := s.resolveTenantForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	tuples, err := s.client.ReadTuples(ctx, strPtr(authzOpenFGA.UserObject(userID)), strPtr("direct_assignee"), strPtr("role:"))
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(tuples))
	ids := make([]int64, 0, len(tuples))
	for _, tp := range tuples {
		if rid, ok := authzOpenFGA.ParseRoleObject(tenantID, tp.Key.Object); ok {
			if _, exists := seen[rid]; !exists {
				seen[rid] = struct{}{}
				ids = append(ids, rid)
			}
		}
	}
	return ids, nil
}

func (s *openfgaAuthzService) GetUserEffectiveRoles(ctx context.Context, userID int64) ([]int64, error) {
	tenantID, err := s.resolveTenantForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	objects, err := s.client.ListObjects(
		ctx,
		authzOpenFGA.UserObject(userID),
		"assignee",
		"role",
		authzOpenFGA.BuildTimeWindowContext(time.Now().UTC()),
	)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(objects))
	ids := make([]int64, 0, len(objects))
	for _, obj := range objects {
		if rid, ok := authzOpenFGA.ParseRoleObject(tenantID, obj); ok {
			if _, exists := seen[rid]; !exists {
				seen[rid] = struct{}{}
				ids = append(ids, rid)
			}
		}
	}
	return ids, nil
}

func (s *openfgaAuthzService) ListRoleMembers(ctx context.Context, roleID int64) ([]int64, error) {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	tuples, err := s.client.ReadTuples(ctx, nil, strPtr("direct_assignee"), &roleObj)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(tuples))
	ids := make([]int64, 0, len(tuples))
	for _, tp := range tuples {
		if uid, ok := authzOpenFGA.ParseUserObject(tp.Key.User); ok {
			if _, exists := seen[uid]; !exists {
				seen[uid] = struct{}{}
				ids = append(ids, uid)
			}
		}
	}
	return ids, nil
}

func (s *openfgaAuthzService) ListRoleGroups(ctx context.Context, roleID int64) ([]int64, error) {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)
	tuples, err := s.client.ReadTuples(ctx, nil, strPtr("direct_assignee"), &roleObj)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(tuples))
	ids := make([]int64, 0, len(tuples))
	for _, tp := range tuples {
		if gid, ok := authzOpenFGA.ParseGroupUserset(tenantID, tp.Key.User); ok {
			if _, exists := seen[gid]; !exists {
				seen[gid] = struct{}{}
				ids = append(ids, gid)
			}
		}
	}
	return ids, nil
}

// ==================== Action 权限 ====================

func (s *openfgaAuthzService) BatchWriteActionPermissions(ctx context.Context, roleID, appID int64, writes, deletes []string) error {
	if len(writes) == 0 && len(deletes) == 0 {
		return nil
	}
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return err
	}
	roleUserset := authzOpenFGA.RoleUserset(tenantID, roleID)
	tenantObj := authzOpenFGA.TenantObject(tenantID)

	writeTuples := make([]client.ClientTupleKey, 0, len(writes)*3)
	for _, code := range writes {
		if strings.TrimSpace(code) == "" {
			continue
		}
		permObj := authzOpenFGA.PermissionObject(tenantID, code)
		writeTuples = append(writeTuples,
			client.ClientTupleKey{
				User:     tenantObj,
				Relation: "tenant",
				Object:   permObj,
			},
			client.ClientTupleKey{
				User:     roleUserset,
				Relation: "grantee",
				Object:   permObj,
			},
		)
		if appID > 0 {
			writeTuples = append(writeTuples, client.ClientTupleKey{
				User:     authzOpenFGA.AppObject(tenantID, appID),
				Relation: "application",
				Object:   permObj,
			})
		}
	}

	deleteTuples := make([]client.ClientTupleKeyWithoutCondition, 0, len(deletes))
	for _, code := range deletes {
		if strings.TrimSpace(code) == "" {
			continue
		}
		deleteTuples = append(deleteTuples, client.ClientTupleKeyWithoutCondition{
			User:     roleUserset,
			Relation: "grantee",
			Object:   authzOpenFGA.PermissionObject(tenantID, code),
		})
	}

	return s.client.Write(ctx, writeTuples, deleteTuples)
}

func (s *openfgaAuthzService) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	tenantID, err := s.resolveTenantForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 平台超管返回当前租户可见的已启用权限码全集，避免新创建的权限因尚未建立 Tuple 而漏出。
	if s.db != nil {
		acc, err := s.db.Account.Query().Where(account.IDEQ(userID)).Only(pkgMiddleware.SkipTenantScope(ctx))
		if err == nil && acc.IsSuper {
			perms, listErr := s.db.Permission.Query().
				Where(permission.StatusEQ(biz.PermissionStatusEnabled), permission.TenantIDIn(0, tenantID)).
				Select(permission.FieldCode).
				All(pkgMiddleware.SkipTenantScope(ctx))
			if listErr != nil {
				return nil, listErr
			}
			codes := make([]string, 0, len(perms))
			for _, p := range perms {
				codes = append(codes, p.Code)
			}
			return codes, nil
		}
	}

	objects, err := s.client.ListObjects(
		ctx,
		authzOpenFGA.UserObject(userID),
		"execute",
		"permission",
		authzOpenFGA.BuildTimeWindowContext(time.Now().UTC()),
	)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(objects))
	codes := make([]string, 0, len(objects))
	for _, obj := range objects {
		if code, ok := authzOpenFGA.ParsePermissionObject(tenantID, obj); ok {
			if _, exists := seen[code]; !exists {
				seen[code] = struct{}{}
				codes = append(codes, code)
			}
		}
	}
	return codes, nil
}

func (s *openfgaAuthzService) GetRoleActions(ctx context.Context, roleID int64) ([]string, error) {
	tenantID, err := s.resolveTenantForRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	roleUserset := authzOpenFGA.RoleUserset(tenantID, roleID)
	tuples, err := s.client.ReadTuples(ctx, &roleUserset, strPtr("grantee"), strPtr("permission:"))
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(tuples))
	codes := make([]string, 0, len(tuples))
	for _, tp := range tuples {
		if code, ok := authzOpenFGA.ParsePermissionObject(tenantID, tp.Key.Object); ok {
			if _, exists := seen[code]; !exists {
				seen[code] = struct{}{}
				codes = append(codes, code)
			}
		}
	}
	return codes, nil
}

func (s *openfgaAuthzService) RenameActionResource(ctx context.Context, oldCode, newCode string) error {
	if oldCode == "" || newCode == "" || oldCode == newCode {
		return nil
	}

	var tenantIDs []int64
	if tid := s.resolveContextTenantID(ctx); tid > 0 {
		tenantIDs = []int64{tid}
	} else {
		var err error
		tenantIDs, err = s.listAllTenantIDs(ctx)
		if err != nil {
			return err
		}
	}

	var deletes []client.ClientTupleKeyWithoutCondition
	var writes []client.ClientTupleKey
	for _, tid := range tenantIDs {
		oldObj := authzOpenFGA.PermissionObject(tid, oldCode)
		newObj := authzOpenFGA.PermissionObject(tid, newCode)
		tuples, err := s.client.ReadTuples(ctx, nil, nil, &oldObj)
		if err != nil {
			return err
		}
		for _, tp := range tuples {
			deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
				User:     tp.Key.User,
				Relation: tp.Key.Relation,
				Object:   tp.Key.Object,
			})
			writes = append(writes, client.ClientTupleKey{
				User:      tp.Key.User,
				Relation:  tp.Key.Relation,
				Object:    newObj,
				Condition: tp.Key.Condition,
			})
		}
	}

	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) DeleteActionResource(ctx context.Context, code string) (*biz.ActionPolicySnapshot, error) {
	if code == "" {
		return &biz.ActionPolicySnapshot{}, nil
	}

	var tenantIDs []int64
	if tid := s.resolveContextTenantID(ctx); tid > 0 {
		tenantIDs = []int64{tid}
	} else {
		var err error
		tenantIDs, err = s.listAllTenantIDs(ctx)
		if err != nil {
			return nil, err
		}
	}

	var snapshot []openfga.Tuple
	for _, tid := range tenantIDs {
		permObj := authzOpenFGA.PermissionObject(tid, code)
		tuples, err := s.client.ReadTuples(ctx, nil, nil, &permObj)
		if err != nil {
			return nil, err
		}
		snapshot = append(snapshot, tuples...)
	}

	deletes := tuplesToDeleteKeys(snapshot)
	if len(deletes) > 0 {
		if err := s.client.Write(ctx, nil, deletes); err != nil {
			return nil, err
		}
	}
	return &biz.ActionPolicySnapshot{Tuples: snapshot}, nil
}

func (s *openfgaAuthzService) RestoreActionResource(ctx context.Context, snapshot *biz.ActionPolicySnapshot) error {
	if snapshot == nil || len(snapshot.Tuples) == 0 {
		return nil
	}
	writes := make([]client.ClientTupleKey, 0, len(snapshot.Tuples))
	for _, tp := range snapshot.Tuples {
		writes = append(writes, client.ClientTupleKey{
			User:      tp.Key.User,
			Relation:  tp.Key.Relation,
			Object:    tp.Key.Object,
			Condition: tp.Key.Condition,
		})
	}
	return s.client.Write(ctx, writes, nil)
}

// ==================== 租户 / 部门 / 应用同步与清理 ====================

func (s *openfgaAuthzService) SyncTenantMember(ctx context.Context, tenantID, userID int64, isSuper bool) error {
	if tenantID <= 0 || userID <= 0 {
		return nil
	}
	userObj := authzOpenFGA.UserObject(userID)
	tenantObj := authzOpenFGA.TenantObject(tenantID)
	writes := []client.ClientTupleKey{
		{
			User:     userObj,
			Relation: "member",
			Object:   tenantObj,
		},
	}
	var deletes []client.ClientTupleKeyWithoutCondition
	if isSuper {
		writes = append(writes, client.ClientTupleKey{
			User:     userObj,
			Relation: "super_admin",
			Object:   tenantObj,
		})
	} else {
		deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
			User:     userObj,
			Relation: "super_admin",
			Object:   tenantObj,
		})
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) EnsureGroupScope(ctx context.Context, tenantID, groupID int64) error {
	if tenantID <= 0 || groupID <= 0 {
		return nil
	}
	return s.client.Write(ctx, []client.ClientTupleKey{
		{
			User:     authzOpenFGA.TenantObject(tenantID),
			Relation: "tenant",
			Object:   authzOpenFGA.GroupObject(tenantID, groupID),
		},
	}, nil)
}

func (s *openfgaAuthzService) SyncGroupParent(ctx context.Context, tenantID, groupID, oldParentID, newParentID int64) error {
	if tenantID <= 0 || groupID <= 0 {
		return nil
	}
	groupObj := authzOpenFGA.GroupObject(tenantID, groupID)
	writes := []client.ClientTupleKey{
		{
			User:     authzOpenFGA.TenantObject(tenantID),
			Relation: "tenant",
			Object:   groupObj,
		},
	}
	var deletes []client.ClientTupleKeyWithoutCondition
	if oldParentID > 0 && oldParentID != newParentID {
		deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
			User:     groupObj,
			Relation: "child",
			Object:   authzOpenFGA.GroupObject(tenantID, oldParentID),
		})
	}
	if newParentID > 0 {
		writes = append(writes, client.ClientTupleKey{
			User:     groupObj,
			Relation: "child",
			Object:   authzOpenFGA.GroupObject(tenantID, newParentID),
		})
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) AddGroupMembers(ctx context.Context, tenantID, groupID int64, userIDs []int64) error {
	if tenantID <= 0 || groupID <= 0 || len(userIDs) == 0 {
		return nil
	}
	groupObj := authzOpenFGA.GroupObject(tenantID, groupID)
	writes := make([]client.ClientTupleKey, 0, len(userIDs)+1)
	writes = append(writes, client.ClientTupleKey{
		User:     authzOpenFGA.TenantObject(tenantID),
		Relation: "tenant",
		Object:   groupObj,
	})
	for _, uid := range userIDs {
		if uid > 0 {
			writes = append(writes, client.ClientTupleKey{
				User:     authzOpenFGA.UserObject(uid),
				Relation: "member",
				Object:   groupObj,
			})
		}
	}
	return s.client.Write(ctx, writes, nil)
}

func (s *openfgaAuthzService) RemoveGroupMembers(ctx context.Context, tenantID, groupID int64, userIDs []int64) error {
	if tenantID <= 0 || groupID <= 0 || len(userIDs) == 0 {
		return nil
	}
	groupObj := authzOpenFGA.GroupObject(tenantID, groupID)
	deletes := make([]client.ClientTupleKeyWithoutCondition, 0, len(userIDs))
	for _, uid := range userIDs {
		if uid > 0 {
			deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
				User:     authzOpenFGA.UserObject(uid),
				Relation: "member",
				Object:   groupObj,
			})
		}
	}
	if len(deletes) == 0 {
		return nil
	}
	return s.client.Write(ctx, nil, deletes)
}

func (s *openfgaAuthzService) DeleteGroup(ctx context.Context, tenantID, groupID int64) error {
	if tenantID <= 0 || groupID <= 0 {
		return nil
	}
	groupObj := authzOpenFGA.GroupObject(tenantID, groupID)
	groupUserset := authzOpenFGA.GroupUserset(tenantID, groupID, "member_or_sub")

	var allTuples []openfga.Tuple
	queries := []struct {
		user   *string
		object *string
	}{
		{user: nil, object: &groupObj},
		{user: &groupObj, object: strPtr("group:")},
		{user: &groupUserset, object: strPtr("application:")},
		{user: &groupUserset, object: strPtr("role:")},
	}
	for _, q := range queries {
		tuples, err := s.client.ReadTuples(ctx, q.user, nil, q.object)
		if err != nil {
			return err
		}
		allTuples = append(allTuples, tuples...)
	}

	deletes := tuplesToDeleteKeys(allTuples)
	if len(deletes) == 0 {
		return nil
	}
	return s.client.Write(ctx, nil, deletes)
}

func (s *openfgaAuthzService) GetGroupRoles(ctx context.Context, tenantID, groupID int64) ([]int64, error) {
	if tenantID <= 0 || groupID <= 0 {
		return []int64{}, nil
	}
	groupUserset := authzOpenFGA.GroupUserset(tenantID, groupID, "member_or_sub")
	tuples, err := s.client.ReadTuples(ctx, &groupUserset, strPtr("direct_assignee"), strPtr("role:"))
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(tuples))
	ids := make([]int64, 0, len(tuples))
	for _, tp := range tuples {
		if rid, ok := authzOpenFGA.ParseRoleObject(tenantID, tp.Key.Object); ok {
			if _, exists := seen[rid]; !exists {
				seen[rid] = struct{}{}
				ids = append(ids, rid)
			}
		}
	}
	return ids, nil
}

func (s *openfgaAuthzService) AssignGroupRole(ctx context.Context, tenantID, groupID, roleID int64) error {
	if tenantID <= 0 || groupID <= 0 || roleID <= 0 {
		return nil
	}
	var validFrom, validUntil *time.Time
	if s.db != nil {
		if po, err := s.db.Role.Query().
			Where(role.IDEQ(roleID), role.TenantIDEQ(tenantID)).
			Select(role.FieldValidFrom, role.FieldValidUntil).
			Only(pkgMiddleware.SkipTenantScope(ctx)); err == nil {
			validFrom = po.ValidFrom
			validUntil = po.ValidUntil
		}
	}
	groupUserset := authzOpenFGA.GroupUserset(tenantID, groupID, "member_or_sub")
	roleObj := authzOpenFGA.RoleObject(tenantID, roleID)

	deletes := []client.ClientTupleKeyWithoutCondition{
		{
			User:     groupUserset,
			Relation: "direct_assignee",
			Object:   roleObj,
		},
	}
	writes := []client.ClientTupleKey{
		{
			User:      groupUserset,
			Relation:  "direct_assignee",
			Object:    roleObj,
			Condition: authzOpenFGA.BuildTimeWindowCondition(validFrom, validUntil),
		},
	}
	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) RevokeGroupRole(ctx context.Context, tenantID, groupID, roleID int64) error {
	if tenantID <= 0 || groupID <= 0 || roleID <= 0 {
		return nil
	}
	return s.client.Write(ctx, nil, []client.ClientTupleKeyWithoutCondition{
		{
			User:     authzOpenFGA.GroupUserset(tenantID, groupID, "member_or_sub"),
			Relation: "direct_assignee",
			Object:   authzOpenFGA.RoleObject(tenantID, roleID),
		},
	})
}

func (s *openfgaAuthzService) SyncAppAccessPolicy(ctx context.Context, tenantID, appID int64, mode string, roleIDs, groupIDs, userIDs []int64) error {
	if tenantID <= 0 || appID <= 0 {
		return nil
	}
	appObj := authzOpenFGA.AppObject(tenantID, appID)

	existing, err := s.client.ReadTuples(ctx, nil, strPtr("allowed_subject"), &appObj)
	if err != nil {
		return err
	}
	deletes := tuplesToDeleteKeys(existing)

	writes := []client.ClientTupleKey{
		{
			User:     authzOpenFGA.TenantObject(tenantID),
			Relation: "tenant",
			Object:   appObj,
		},
	}

	if mode != "restricted" {
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.TenantUserset(tenantID, "member"),
			Relation: "allowed_subject",
			Object:   appObj,
		})
	} else {
		for _, rid := range roleIDs {
			if rid > 0 {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.RoleUserset(tenantID, rid),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
		}
		for _, gid := range groupIDs {
			if gid > 0 {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.GroupUserset(tenantID, gid, "member_or_sub"),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
		}
		for _, uid := range userIDs {
			if uid > 0 {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.UserObject(uid),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
		}
	}

	return s.client.Write(ctx, writes, deletes)
}

func (s *openfgaAuthzService) CheckAppAccess(ctx context.Context, tenantID, userID, appID int64) (bool, error) {
	if tenantID <= 0 || userID <= 0 || appID <= 0 {
		return false, nil
	}
	return s.client.Check(
		ctx,
		authzOpenFGA.UserObject(userID),
		"can_access",
		authzOpenFGA.AppObject(tenantID, appID),
		authzOpenFGA.BuildTimeWindowContext(time.Now().UTC()),
	)
}

func (s *openfgaAuthzService) DeleteUserPolicies(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return nil
	}
	userObj := authzOpenFGA.UserObject(userID)
	prefixes := []string{"tenant:", "group:", "application:", "role:", "permission:"}
	var allTuples []openfga.Tuple
	for _, prefix := range prefixes {
		tuples, err := s.client.ReadTuples(ctx, &userObj, nil, strPtr(prefix))
		if err != nil {
			return err
		}
		allTuples = append(allTuples, tuples...)
	}
	deletes := tuplesToDeleteKeys(allTuples)
	if len(deletes) == 0 {
		return nil
	}
	return s.client.Write(ctx, nil, deletes)
}

// BootstrapAndSync 在 Core 启动时将数据库存量的租户成员、层级用户组、角色作用域以及应用访问策略幂等写入 OpenFGA。
func (s *openfgaAuthzService) BootstrapAndSync(ctx context.Context) error {
	if s.db == nil {
		return nil
	}
	syncCtx := pkgMiddleware.SkipTenantScope(ctx)

	var writes []client.ClientTupleKey

	accounts, err := s.db.Account.Query().
		Select(account.FieldID, account.FieldTenantID, account.FieldIsSuper).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query accounts for openfga sync: %w", err)
	}
	tenantSet := make(map[int64]struct{})
	for _, a := range accounts {
		if a.TenantID <= 0 {
			continue
		}
		tenantSet[a.TenantID] = struct{}{}
		userObj := authzOpenFGA.UserObject(a.ID)
		tenantObj := authzOpenFGA.TenantObject(a.TenantID)
		writes = append(writes, client.ClientTupleKey{
			User:     userObj,
			Relation: "member",
			Object:   tenantObj,
		})
		if a.IsSuper {
			writes = append(writes, client.ClientTupleKey{
				User:     userObj,
				Relation: "super_admin",
				Object:   tenantObj,
			})
		}
	}

	groups, err := s.db.UserGroup.Query().
		Select(usergroup.FieldID, usergroup.FieldTenantID, usergroup.FieldParentID, usergroup.FieldStatus).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query user groups for openfga sync: %w", err)
	}
	enabledGroupSet := make(map[int64]struct{}, len(groups))
	for _, g := range groups {
		if g.TenantID <= 0 {
			continue
		}
		tenantSet[g.TenantID] = struct{}{}
		if g.Status == biz.GroupStatusEnabled {
			enabledGroupSet[g.ID] = struct{}{}
		}
	}
	for _, g := range groups {
		if g.TenantID <= 0 {
			continue
		}
		groupObj := authzOpenFGA.GroupObject(g.TenantID, g.ID)
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.TenantObject(g.TenantID),
			Relation: "tenant",
			Object:   groupObj,
		})
		if g.Status == biz.GroupStatusEnabled && g.ParentID > 0 {
			if _, parentEnabled := enabledGroupSet[g.ParentID]; parentEnabled {
				writes = append(writes, client.ClientTupleKey{
					User:     groupObj,
					Relation: "child",
					Object:   authzOpenFGA.GroupObject(g.TenantID, g.ParentID),
				})
			}
		}
	}

	groupMembers, err := s.db.UserGroupMember.Query().
		Select(usergroupmember.FieldTenantID, usergroupmember.FieldGroupID, usergroupmember.FieldAccountID).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query user group members for openfga sync: %w", err)
	}
	for _, gm := range groupMembers {
		if gm.TenantID <= 0 || gm.GroupID <= 0 || gm.AccountID <= 0 {
			continue
		}
		if _, ok := enabledGroupSet[gm.GroupID]; !ok {
			continue
		}
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.UserObject(gm.AccountID),
			Relation: "member",
			Object:   authzOpenFGA.GroupObject(gm.TenantID, gm.GroupID),
		})
	}

	roles, err := s.db.Role.Query().
		Select(role.FieldID, role.FieldTenantID, role.FieldAppID).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query roles for openfga sync: %w", err)
	}
	for _, r := range roles {
		if r.TenantID <= 0 {
			continue
		}
		tenantSet[r.TenantID] = struct{}{}
		roleObj := authzOpenFGA.RoleObject(r.TenantID, r.ID)
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.TenantObject(r.TenantID),
			Relation: "tenant",
			Object:   roleObj,
		})
		if r.AppID > 0 {
			writes = append(writes, client.ClientTupleKey{
				User:     authzOpenFGA.AppObject(r.TenantID, r.AppID),
				Relation: "application",
				Object:   roleObj,
			})
		}
	}

	inclusions, err := s.db.RoleInclusion.Query().
		Select(roleinclusion.FieldTenantID, roleinclusion.FieldRoleID, roleinclusion.FieldIncludedRoleID).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query role inclusions for openfga sync: %w", err)
	}
	for _, ri := range inclusions {
		if ri.TenantID <= 0 || ri.RoleID <= 0 || ri.IncludedRoleID <= 0 {
			continue
		}
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.RoleObject(ri.TenantID, ri.RoleID),
			Relation: "included_by",
			Object:   authzOpenFGA.RoleObject(ri.TenantID, ri.IncludedRoleID),
		})
	}

	clients, err := s.db.OAuthClient.Query().
		Where(oauthclient.TenantIDGT(0)).
		Select(oauthclient.FieldID, oauthclient.FieldTenantID, oauthclient.FieldAccessPolicy).
		All(syncCtx)
	if err != nil {
		return fmt.Errorf("query oauth clients for openfga sync: %w", err)
	}
	for _, c := range clients {
		if c.TenantID == nil || *c.TenantID <= 0 {
			continue
		}
		tid := *c.TenantID
		tenantSet[tid] = struct{}{}
		appObj := authzOpenFGA.AppObject(tid, c.ID)
		writes = append(writes, client.ClientTupleKey{
			User:     authzOpenFGA.TenantObject(tid),
			Relation: "tenant",
			Object:   appObj,
		})
		mode, roleIDs, groupIDs, userIDs := parseAccessPolicyForSync(c.AccessPolicy)
		if mode != "restricted" {
			writes = append(writes, client.ClientTupleKey{
				User:     authzOpenFGA.TenantUserset(tid, "member"),
				Relation: "allowed_subject",
				Object:   appObj,
			})
		} else {
			for _, rid := range roleIDs {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.RoleUserset(tid, rid),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
			for _, gid := range groupIDs {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.GroupUserset(tid, gid, "member_or_sub"),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
			for _, uid := range userIDs {
				writes = append(writes, client.ClientTupleKey{
					User:     authzOpenFGA.UserObject(uid),
					Relation: "allowed_subject",
					Object:   appObj,
				})
			}
		}
	}

	// 同步权限所属租户（供超管在 OpenFGA ListObjects/Check 中继承 super_admin from tenant）。
	if len(tenantSet) > 0 {
		perms, err := s.db.Permission.Query().
			Where(permission.StatusEQ(biz.PermissionStatusEnabled)).
			Select(permission.FieldCode, permission.FieldTenantID, permission.FieldAppID).
			All(syncCtx)
		if err != nil {
			return fmt.Errorf("query permissions for openfga sync: %w", err)
		}
		for tid := range tenantSet {
			tenantObj := authzOpenFGA.TenantObject(tid)
			for _, p := range perms {
				if p.TenantID != 0 && p.TenantID != tid {
					continue
				}
				permObj := authzOpenFGA.PermissionObject(tid, p.Code)
				writes = append(writes, client.ClientTupleKey{
					User:     tenantObj,
					Relation: "tenant",
					Object:   permObj,
				})
				if p.AppID > 0 {
					writes = append(writes, client.ClientTupleKey{
						User:     authzOpenFGA.AppObject(tid, p.AppID),
						Relation: "application",
						Object:   permObj,
					})
				}
			}
		}
	}

	if len(writes) > 0 {
		if err := s.client.Write(ctx, writes, nil); err != nil {
			return err
		}
	}
	if s.log != nil {
		s.log.Info("openfga bootstrap sync completed", "tuples_written", len(writes))
	}
	return nil
}

func tuplesToDeleteKeys(tuples []openfga.Tuple) []client.ClientTupleKeyWithoutCondition {
	if len(tuples) == 0 {
		return nil
	}
	deletes := make([]client.ClientTupleKeyWithoutCondition, 0, len(tuples))
	seen := make(map[string]struct{}, len(tuples))
	for _, tp := range tuples {
		// 跳过已废弃的 department 类型或旧 #member 集合元组，避免在新模型下写入删除批次报错。
		if strings.HasPrefix(tp.Key.User, "department:") || strings.HasPrefix(tp.Key.Object, "department:") {
			continue
		}
		if strings.HasPrefix(tp.Key.User, "group:") && strings.HasSuffix(tp.Key.User, "#member") {
			continue
		}
		k := tp.Key.User + "|" + tp.Key.Relation + "|" + tp.Key.Object
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		deletes = append(deletes, client.ClientTupleKeyWithoutCondition{
			User:     tp.Key.User,
			Relation: tp.Key.Relation,
			Object:   tp.Key.Object,
		})
	}
	return deletes
}

func parseAccessPolicyForSync(raw string) (string, []int64, []int64, []int64) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "allow_all", nil, nil, nil
	}
	var payload struct {
		Mode     string `json:"mode"`
		RoleIDs  []any  `json:"role_ids"`
		GroupIDs []any  `json:"group_ids"`
		UserIDs  []any  `json:"user_ids"`
	}
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return "allow_all", nil, nil, nil
	}
	mode := "allow_all"
	if payload.Mode == "restricted" {
		mode = "restricted"
	}
	return mode, parseAnyInt64List(payload.RoleIDs), parseAnyInt64List(payload.GroupIDs), parseAnyInt64List(payload.UserIDs)
}

func parseAnyInt64List(items []any) []int64 {
	if len(items) == 0 {
		return nil
	}
	res := make([]int64, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			if id, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && id > 0 {
				res = append(res, id)
			}
		case float64:
			if int64(v) > 0 {
				res = append(res, int64(v))
			}
		}
	}
	return res
}
