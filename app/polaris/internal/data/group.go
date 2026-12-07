package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroup"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroupmember"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type groupRepo struct {
	data *Data
}

// NewGroupRepo 创建用户组仓储实例。
func NewGroupRepo(data *Data) biz.GroupRepo {
	return &groupRepo{data: data}
}

func (r *groupRepo) FindByID(ctx context.Context, id int64) (*ent.UserGroup, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.UserGroup.Query().
		Where(usergroup.IDEQ(id), usergroup.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrGroupNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *groupRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.UserGroup, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	return r.data.db.UserGroup.Query().
		Where(usergroup.IDIn(ids...), usergroup.TenantIDEQ(tenantID)).
		All(ctx)
}

func (r *groupRepo) FindByCode(ctx context.Context, code string) (*ent.UserGroup, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.UserGroup.Query().
		Where(usergroup.CodeEQ(code), usergroup.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrGroupNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *groupRepo) ListGroups(ctx context.Context, opts ...biz.ListOption) ([]*ent.UserGroup, int, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, 0, middleware.ErrTenantNotFound
	}
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.UserGroup.Query().
		Where(usergroup.TenantIDEQ(tenantID), ents.ApplyFilter(o.Filter))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	q := query.Order(ents.ApplyOrderBy(o.OrderBy), ent.Asc(usergroup.FieldSort), ent.Asc(usergroup.FieldID))
	if o.Limit > 0 {
		q = q.Offset(o.Offset).Limit(o.Limit)
	}
	items, err := q.All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *groupRepo) ListAllGroups(ctx context.Context, tenantID int64) ([]*ent.UserGroup, error) {
	if tenantID <= 0 {
		tenantID = middleware.GetTenantIDFromContext(ctx)
	}
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	return r.data.db.UserGroup.Query().
		Where(usergroup.TenantIDEQ(tenantID)).
		Order(ent.Asc(usergroup.FieldSort), ent.Asc(usergroup.FieldID)).
		All(ctx)
}

func (r *groupRepo) HasChildren(ctx context.Context, groupID int64) (bool, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return false, middleware.ErrTenantNotFound
	}
	return r.data.db.UserGroup.Query().
		Where(usergroup.TenantIDEQ(tenantID), usergroup.ParentIDEQ(groupID)).
		Exist(ctx)
}

func (r *groupRepo) CountMembersByGroupIDs(ctx context.Context, groupIDs []int64) (map[int64]int32, error) {
	counts := make(map[int64]int32, len(groupIDs))
	if len(groupIDs) == 0 {
		return counts, nil
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}

	rows, err := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.GroupIDIn(groupIDs...)).
		Select(usergroupmember.FieldGroupID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.GroupID]++
	}
	return counts, nil
}

func (r *groupRepo) CreateGroup(ctx context.Context, g *ent.UserGroup) (*ent.UserGroup, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	return r.data.db.UserGroup.Create().
		SetID(idgen.NextId()).
		SetTenantID(tenantID).
		SetParentID(g.ParentID).
		SetType(g.Type).
		SetLeaderID(g.LeaderID).
		SetCode(g.Code).
		SetName(g.Name).
		SetDescription(g.Description).
		SetSort(g.Sort).
		SetStatus(g.Status).
		Save(ctx)
}

func (r *groupRepo) UpdateGroup(ctx context.Context, g *ent.UserGroup) (*ent.UserGroup, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.UserGroup.UpdateOneID(g.ID).
		Where(usergroup.TenantIDEQ(tenantID)).
		SetParentID(g.ParentID).
		SetType(g.Type).
		SetLeaderID(g.LeaderID).
		SetCode(g.Code).
		SetName(g.Name).
		SetDescription(g.Description).
		SetSort(g.Sort).
		SetStatus(g.Status).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrGroupNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *groupRepo) DeleteGroup(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.UserGroupMember.Delete().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.GroupIDEQ(id)).
		Exec(ctx); err != nil {
		return err
	}
	if err := tx.UserGroup.DeleteOneID(id).
		Where(usergroup.TenantIDEQ(tenantID)).
		Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrGroupNotFound
		}
		return err
	}
	return tx.Commit()
}

func (r *groupRepo) ListMembers(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]*biz.GroupMemberRecord, int, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, 0, middleware.ErrTenantNotFound
	}

	links, err := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.GroupIDEQ(groupID)).
		Order(ent.Desc(usergroupmember.FieldCreatedAt), ent.Desc(usergroupmember.FieldID)).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(links) == 0 {
		return nil, 0, nil
	}

	joinedAtMap := make(map[int64]time.Time, len(links))
	isPrimaryMap := make(map[int64]bool, len(links))
	accountIDs := make([]int64, 0, len(links))
	for _, l := range links {
		joinedAtMap[l.AccountID] = l.CreatedAt
		isPrimaryMap[l.AccountID] = l.IsPrimary
		accountIDs = append(accountIDs, l.AccountID)
	}

	acctQuery := r.data.db.Account.Query().
		Where(account.TenantIDEQ(tenantID), account.IDIn(accountIDs...))
	if kw := strings.TrimSpace(keyword); kw != "" {
		acctQuery = acctQuery.Where(account.Or(
			account.UsernameContainsFold(kw),
			account.RealNameContainsFold(kw),
			account.EmailContainsFold(kw),
			account.MobileContainsFold(kw),
		))
	}

	total, err := acctQuery.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		acctQuery = acctQuery.Offset(offset).Limit(limit)
	}
	accounts, err := acctQuery.Order(ent.Asc(account.FieldID)).All(ctx)
	if err != nil {
		return nil, 0, err
	}

	records := make([]*biz.GroupMemberRecord, 0, len(accounts))
	for _, a := range accounts {
		records = append(records, &biz.GroupMemberRecord{
			Account:   a,
			IsPrimary: isPrimaryMap[a.ID],
			JoinedAt:  joinedAtMap[a.ID],
		})
	}
	return records, total, nil
}

func (r *groupRepo) AddMembers(ctx context.Context, tenantID, groupID int64, accountIDs []int64) ([]int64, error) {
	if tenantID <= 0 || groupID <= 0 || len(accountIDs) == 0 {
		return nil, nil
	}
	existing, err := r.data.db.UserGroupMember.Query().
		Where(
			usergroupmember.TenantIDEQ(tenantID),
			usergroupmember.GroupIDEQ(groupID),
			usergroupmember.AccountIDIn(accountIDs...),
		).
		Select(usergroupmember.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	existSet := make(map[int64]struct{}, len(existing))
	for _, row := range existing {
		existSet[row.AccountID] = struct{}{}
	}

	var added []int64
	creates := make([]*ent.UserGroupMemberCreate, 0, len(accountIDs))
	for _, aid := range accountIDs {
		if aid <= 0 {
			continue
		}
		if _, ok := existSet[aid]; ok {
			continue
		}
		existSet[aid] = struct{}{}
		added = append(added, aid)
		creates = append(creates, r.data.db.UserGroupMember.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetGroupID(groupID).
			SetAccountID(aid))
	}
	if len(creates) == 0 {
		return nil, nil
	}
	if err := r.data.db.UserGroupMember.CreateBulk(creates...).Exec(ctx); err != nil {
		return nil, err
	}
	return added, nil
}

func (r *groupRepo) RemoveMembers(ctx context.Context, tenantID, groupID int64, accountIDs []int64) ([]int64, error) {
	if tenantID <= 0 || groupID <= 0 || len(accountIDs) == 0 {
		return nil, nil
	}
	existing, err := r.data.db.UserGroupMember.Query().
		Where(
			usergroupmember.TenantIDEQ(tenantID),
			usergroupmember.GroupIDEQ(groupID),
			usergroupmember.AccountIDIn(accountIDs...),
		).
		Select(usergroupmember.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(existing) == 0 {
		return nil, nil
	}

	removed := make([]int64, 0, len(existing))
	for _, row := range existing {
		removed = append(removed, row.AccountID)
	}
	if _, err := r.data.db.UserGroupMember.Delete().
		Where(
			usergroupmember.TenantIDEQ(tenantID),
			usergroupmember.GroupIDEQ(groupID),
			usergroupmember.AccountIDIn(removed...),
		).
		Exec(ctx); err != nil {
		return nil, err
	}
	return removed, nil
}

func (r *groupRepo) SetMemberPrimary(ctx context.Context, tenantID, groupID, accountID int64) (bool, error) {
	if tenantID <= 0 || groupID <= 0 || accountID <= 0 {
		return false, nil
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.UserGroupMember.Update().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.AccountIDEQ(accountID)).
		SetIsPrimary(false).
		Save(ctx); err != nil {
		return false, err
	}

	exists, err := tx.UserGroupMember.Query().
		Where(
			usergroupmember.TenantIDEQ(tenantID),
			usergroupmember.GroupIDEQ(groupID),
			usergroupmember.AccountIDEQ(accountID),
		).
		Exist(ctx)
	if err != nil {
		return false, err
	}

	added := false
	if exists {
		if _, err := tx.UserGroupMember.Update().
			Where(
				usergroupmember.TenantIDEQ(tenantID),
				usergroupmember.GroupIDEQ(groupID),
				usergroupmember.AccountIDEQ(accountID),
			).
			SetIsPrimary(true).
			Save(ctx); err != nil {
			return false, err
		}
	} else {
		added = true
		if err := tx.UserGroupMember.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetGroupID(groupID).
			SetAccountID(accountID).
			SetIsPrimary(true).
			Exec(ctx); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return added, nil
}

func (r *groupRepo) GetAccountGroupIDs(ctx context.Context, accountID int64) ([]int64, error) {
	q := r.data.db.UserGroupMember.Query().Where(usergroupmember.AccountIDEQ(accountID))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	rows, err := q.Select(usergroupmember.FieldGroupID).All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.GroupID)
	}
	return ids, nil
}

func (r *groupRepo) GetAccountGroupIDsMap(ctx context.Context, accountIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	q := r.data.db.UserGroupMember.Query().Where(usergroupmember.AccountIDIn(accountIDs...))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	rows, err := q.Select(usergroupmember.FieldAccountID, usergroupmember.FieldGroupID).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AccountID] = append(result[row.AccountID], row.GroupID)
	}
	return result, nil
}

func (r *groupRepo) GetAccountPrimaryGroupID(ctx context.Context, accountID int64) (int64, error) {
	q := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.AccountIDEQ(accountID), usergroupmember.IsPrimaryEQ(true))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	row, err := q.Select(usergroupmember.FieldGroupID).First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return row.GroupID, nil
}

func (r *groupRepo) GetAccountPrimaryGroupMap(ctx context.Context, accountIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	q := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.AccountIDIn(accountIDs...), usergroupmember.IsPrimaryEQ(true))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	rows, err := q.Select(usergroupmember.FieldAccountID, usergroupmember.FieldGroupID).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AccountID] = row.GroupID
	}
	return result, nil
}

func (r *groupRepo) ListAllMemberIDs(ctx context.Context, tenantID, groupID int64) ([]int64, error) {
	if groupID <= 0 {
		return nil, nil
	}
	if tenantID <= 0 {
		tenantID = middleware.GetTenantIDFromContext(ctx)
	}
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	rows, err := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.GroupIDEQ(groupID)).
		Select(usergroupmember.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AccountID)
	}
	return ids, nil
}

func (r *groupRepo) ListMemberIDsByGroupIDs(ctx context.Context, tenantID int64, groupIDs []int64) ([]int64, error) {
	if len(groupIDs) == 0 {
		return nil, nil
	}
	if tenantID <= 0 {
		tenantID = middleware.GetTenantIDFromContext(ctx)
	}
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	rows, err := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.GroupIDIn(groupIDs...)).
		Select(usergroupmember.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.AccountID]; !ok {
			seen[row.AccountID] = struct{}{}
			ids = append(ids, row.AccountID)
		}
	}
	return ids, nil
}

func (r *groupRepo) GetAccountGroupCodes(ctx context.Context, accountID int64) ([]string, error) {
	groupIDs, err := r.GetAccountGroupIDs(ctx, accountID)
	if err != nil || len(groupIDs) == 0 {
		return nil, err
	}
	q := r.data.db.UserGroup.Query().
		Where(usergroup.IDIn(groupIDs...), usergroup.StatusEQ(biz.GroupStatusEnabled)).
		Order(ent.Asc(usergroup.FieldSort), ent.Asc(usergroup.FieldID)).
		Select(usergroup.FieldCode)
	rows, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, len(rows))
	for _, g := range rows {
		if g.Code != "" {
			codes = append(codes, g.Code)
		}
	}
	return codes, nil
}

func (r *groupRepo) SyncAccountGroups(ctx context.Context, tenantID, accountID int64, groupIDs []int64, primaryGroupID int64) ([]int64, []int64, error) {
	if tenantID <= 0 || accountID <= 0 {
		return nil, nil, nil
	}
	existingRows, err := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.AccountIDEQ(accountID)).
		Select(usergroupmember.FieldGroupID, usergroupmember.FieldIsPrimary).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}

	existingSet := make(map[int64]struct{}, len(existingRows))
	for _, row := range existingRows {
		existingSet[row.GroupID] = struct{}{}
	}
	targetSet := make(map[int64]struct{}, len(groupIDs)+1)
	for _, gid := range groupIDs {
		if gid > 0 {
			targetSet[gid] = struct{}{}
		}
	}
	if primaryGroupID > 0 {
		targetSet[primaryGroupID] = struct{}{}
	}

	var added, removed []int64
	for gid := range targetSet {
		if _, ok := existingSet[gid]; !ok {
			added = append(added, gid)
		}
	}
	for gid := range existingSet {
		if _, ok := targetSet[gid]; !ok {
			removed = append(removed, gid)
		}
	}

	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if len(removed) > 0 {
		if _, err := tx.UserGroupMember.Delete().
			Where(
				usergroupmember.TenantIDEQ(tenantID),
				usergroupmember.AccountIDEQ(accountID),
				usergroupmember.GroupIDIn(removed...),
			).
			Exec(ctx); err != nil {
			return nil, nil, err
		}
	}
	if len(added) > 0 {
		creates := make([]*ent.UserGroupMemberCreate, 0, len(added))
		for _, gid := range added {
			creates = append(creates, tx.UserGroupMember.Create().
				SetID(idgen.NextId()).
				SetTenantID(tenantID).
				SetGroupID(gid).
				SetAccountID(accountID).
				SetIsPrimary(primaryGroupID > 0 && gid == primaryGroupID))
		}
		if err := tx.UserGroupMember.CreateBulk(creates...).Exec(ctx); err != nil {
			return nil, nil, err
		}
	}
	if _, err := tx.UserGroupMember.Update().
		Where(usergroupmember.TenantIDEQ(tenantID), usergroupmember.AccountIDEQ(accountID)).
		SetIsPrimary(false).
		Save(ctx); err != nil {
		return nil, nil, err
	}
	if primaryGroupID > 0 {
		if _, err := tx.UserGroupMember.Update().
			Where(
				usergroupmember.TenantIDEQ(tenantID),
				usergroupmember.AccountIDEQ(accountID),
				usergroupmember.GroupIDEQ(primaryGroupID),
			).
			SetIsPrimary(true).
			Save(ctx); err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return added, removed, nil
}

func (r *groupRepo) RemoveAccountFromAllGroups(ctx context.Context, tenantID, accountID int64) error {
	q := r.data.db.UserGroupMember.Delete().Where(usergroupmember.AccountIDEQ(accountID))
	if tenantID > 0 {
		q = q.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	_, err := q.Exec(ctx)
	return err
}
