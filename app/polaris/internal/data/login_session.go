package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/loginsession"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroup"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroupmember"
	"github.com/yitter/idgenerator-go/idgen"
)

// loginSessionRepo 会话数据仓库
type loginSessionRepo struct {
	data *Data
}

// NewLoginSessionRepo 创建会话仓库实例
func NewLoginSessionRepo(data *Data) biz.LoginSessionRepo {
	return &loginSessionRepo{data: data}
}

// Create 创建会话
func (r *loginSessionRepo) Create(ctx context.Context, session *ent.LoginSession) (*ent.LoginSession, error) {
	authMethods := session.AuthMethods
	if authMethods == nil {
		authMethods = []string{}
	}
	po, err := r.data.db.LoginSession.Create().
		SetID(idgen.NextId()).
		SetUserID(session.UserID).
		SetTenantID(session.TenantID).
		SetSessionToken(session.SessionToken).
		SetDeviceInfo(session.DeviceInfo).
		SetIPAddress(session.IPAddress).
		SetUserAgent(session.UserAgent).
		SetAuthMethods(authMethods).
		SetNillableAuthTime(session.AuthTime).
		SetExpiresAt(session.ExpiresAt).
		SetStatus(session.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// Get 根据会话令牌获取会话
func (r *loginSessionRepo) Get(ctx context.Context, sessionToken string) (*ent.LoginSession, error) {
	po, err := r.data.db.LoginSession.Query().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrSessionNotFound
		}
		return nil, err
	}

	// 检查会话状态
	if po.Status == biz.SessionStatusLoggedOut {
		return nil, biz.ErrSessionRevoked
	}

	// 检查是否过期
	if time.Now().After(po.ExpiresAt) {
		return nil, biz.ErrSessionExpired
	}

	return po, nil
}

// GetByID 根据 ID 获取会话
func (r *loginSessionRepo) GetByID(ctx context.Context, id int64) (*ent.LoginSession, error) {
	po, err := r.data.db.LoginSession.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrSessionNotFound
		}
		return nil, err
	}
	return po, nil
}

// ListByUser 获取用户的所有活跃会话
func (r *loginSessionRepo) ListByUser(ctx context.Context, userID int64) ([]*ent.LoginSession, error) {
	pos, err := r.data.db.LoginSession.Query().
		Where(
			loginsession.UserIDEQ(userID),
			loginsession.StatusEQ(biz.SessionStatusActive),
		).
		Order(ent.Desc(loginsession.FieldLastActiveAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

// ListActive 获取租户内未过期且未超出空闲窗口的活跃会话，并批量关联用户与主属用户组信息
func (r *loginSessionRepo) ListActive(ctx context.Context, tenantID, groupID int64, keyword string, idleCutoff time.Time) ([]*biz.OnlineSessionRecord, error) {
	now := time.Now()
	query := r.data.db.LoginSession.Query().
		Where(
			loginsession.StatusEQ(biz.SessionStatusActive),
			loginsession.ExpiresAtGT(now),
		)
	if !idleCutoff.IsZero() {
		query = query.Where(loginsession.LastActiveAtGT(idleCutoff))
	}
	if tenantID > 0 {
		query = query.Where(loginsession.TenantIDEQ(tenantID))
	}

	sessions, err := query.
		Order(ent.Desc(loginsession.FieldLastActiveAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(sessions) == 0 {
		return []*biz.OnlineSessionRecord{}, nil
	}

	userIDSet := make(map[int64]struct{}, len(sessions))
	userIDs := make([]int64, 0, len(sessions))
	for _, s := range sessions {
		if _, exists := userIDSet[s.UserID]; !exists {
			userIDSet[s.UserID] = struct{}{}
			userIDs = append(userIDs, s.UserID)
		}
	}

	accounts, err := r.data.db.Account.Query().
		Where(account.IDIn(userIDs...)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	accountMap := make(map[int64]*ent.Account, len(accounts))
	for _, acc := range accounts {
		accountMap[acc.ID] = acc
	}

	// 加载目标租户或相关用户所属用户组，以解析主属用户组并支持按父级用户组（含子组）过滤。
	var filterGroupSet map[int64]struct{}
	groupQuery := r.data.db.UserGroup.Query()
	if tenantID > 0 {
		groupQuery = groupQuery.Where(usergroup.TenantIDEQ(tenantID))
	}
	allGroups, err := groupQuery.
		Select(usergroup.FieldID, usergroup.FieldParentID, usergroup.FieldName).
		Order(ent.Asc(usergroup.FieldSort), ent.Asc(usergroup.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	groupNameMap := make(map[int64]string, len(allGroups))
	childrenByParent := make(map[int64][]int64, len(allGroups))
	for _, g := range allGroups {
		groupNameMap[g.ID] = g.Name
		childrenByParent[g.ParentID] = append(childrenByParent[g.ParentID], g.ID)
	}
	if groupID > 0 {
		filterGroupSet = map[int64]struct{}{groupID: {}}
		queue := []int64{groupID}
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			for _, childID := range childrenByParent[curr] {
				if _, seen := filterGroupSet[childID]; !seen {
					filterGroupSet[childID] = struct{}{}
					queue = append(queue, childID)
				}
			}
		}
	}

	memberQuery := r.data.db.UserGroupMember.Query().
		Where(usergroupmember.AccountIDIn(userIDs...)).
		Order(ent.Desc(usergroupmember.FieldIsPrimary), ent.Asc(usergroupmember.FieldID))
	if tenantID > 0 {
		memberQuery = memberQuery.Where(usergroupmember.TenantIDEQ(tenantID))
	}
	memberships, err := memberQuery.
		Select(usergroupmember.FieldAccountID, usergroupmember.FieldGroupID, usergroupmember.FieldIsPrimary).
		All(ctx)
	if err != nil {
		return nil, err
	}

	primaryGroupByUser := make(map[int64]int64, len(userIDs))
	matchedUserByGroupFilter := make(map[int64]struct{}, len(userIDs))
	for _, m := range memberships {
		if _, hasPrimary := primaryGroupByUser[m.AccountID]; !hasPrimary {
			primaryGroupByUser[m.AccountID] = m.GroupID
		}
		if filterGroupSet != nil {
			if _, hit := filterGroupSet[m.GroupID]; hit {
				matchedUserByGroupFilter[m.AccountID] = struct{}{}
			}
		}
	}

	kw := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]*biz.OnlineSessionRecord, 0, len(sessions))
	for _, s := range sessions {
		if filterGroupSet != nil {
			if _, ok := matchedUserByGroupFilter[s.UserID]; !ok {
				continue
			}
		}
		rec := &biz.OnlineSessionRecord{Session: s}
		if acc, ok := accountMap[s.UserID]; ok {
			rec.Username = acc.Username
			rec.RealName = acc.RealName
			rec.Avatar = acc.Avatar
		}
		if pgID := primaryGroupByUser[s.UserID]; pgID > 0 {
			rec.PrimaryGroupID = pgID
			rec.PrimaryGroupName = groupNameMap[pgID]
		}
		if kw != "" {
			if !strings.Contains(strings.ToLower(rec.Username), kw) &&
				!strings.Contains(strings.ToLower(rec.RealName), kw) &&
				!strings.Contains(strings.ToLower(s.IPAddress), kw) &&
				!strings.Contains(strings.ToLower(s.DeviceInfo), kw) {
				continue
			}
		}
		filtered = append(filtered, rec)
	}

	return filtered, nil
}

// UpdateLastActive 更新会话最后活跃时间
func (r *loginSessionRepo) UpdateLastActive(ctx context.Context, sessionToken string) error {
	return r.data.db.LoginSession.Update().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		SetLastActiveAt(time.Now()).
		Exec(ctx)
}

// UpdateLastActiveByID 根据会话 ID 更新最后活跃时间
func (r *loginSessionRepo) UpdateLastActiveByID(ctx context.Context, id int64, lastActiveAt time.Time) error {
	if id <= 0 {
		return nil
	}
	return r.data.db.LoginSession.Update().
		Where(loginsession.IDEQ(id), loginsession.StatusEQ(biz.SessionStatusActive)).
		SetLastActiveAt(lastActiveAt).
		SetUpdatedAt(lastActiveAt).
		Exec(ctx)
}

// UpdateStatusByIDs 批量把活跃会话置为指定终态（已登出/已过期）
func (r *loginSessionRepo) UpdateStatusByIDs(ctx context.Context, ids []int64, status int) error {
	if len(ids) == 0 {
		return nil
	}
	return r.data.db.LoginSession.Update().
		Where(loginsession.IDIn(ids...), loginsession.StatusEQ(biz.SessionStatusActive)).
		SetStatus(status).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// Revoke 撤销会话
func (r *loginSessionRepo) Revoke(ctx context.Context, sessionToken string) error {
	return r.data.db.LoginSession.Update().
		Where(loginsession.SessionTokenEQ(sessionToken)).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// RevokeByID 根据 ID 撤销会话
func (r *loginSessionRepo) RevokeByID(ctx context.Context, id int64) error {
	return r.data.db.LoginSession.UpdateOneID(id).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// RevokeAllByUser 撤销用户的所有会话
func (r *loginSessionRepo) RevokeAllByUser(ctx context.Context, userID int64) error {
	return r.data.db.LoginSession.Update().
		Where(
			loginsession.UserIDEQ(userID),
			loginsession.StatusEQ(biz.SessionStatusActive),
		).
		SetStatus(biz.SessionStatusLoggedOut).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// DeleteExpired 删除过期的会话
func (r *loginSessionRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.data.db.LoginSession.Delete().
		Where(loginsession.ExpiresAtLT(time.Now())).
		Exec(ctx)
	return err
}
