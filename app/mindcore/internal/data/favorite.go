package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/favorite"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/prompttemplate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/skill"
	"github.com/yitter/idgenerator-go/idgen"
)

type favoriteRepo struct{ data *Data }

func NewFavoriteRepo(data *Data) biz.FavoriteRepo { return &favoriteRepo{data: data} }
func (r *favoriteRepo) Set(ctx context.Context, tenant, user int64, kind string, id int64, on bool) error {
	if !on {
		_, err := r.data.db.Favorite.Delete().Where(favorite.TenantIDEQ(tenant), favorite.UserIDEQ(user), favorite.ResourceTypeEQ(favorite.ResourceType(kind)), favorite.ResourceIDEQ(id)).Exec(ctx)
		return err
	}
	// 唯一关系保证重复收藏幂等；约束冲突必须确认相同关系已存在，不能吞掉其他存储错误。
	_, err := r.data.db.Favorite.Create().SetID(idgen.NextId()).SetTenantID(tenant).SetUserID(user).SetResourceType(favorite.ResourceType(kind)).SetResourceID(id).Save(ctx)
	if ent.IsConstraintError(err) {
		exists, checkErr := r.Exists(ctx, tenant, user, kind, id)
		if checkErr != nil {
			return checkErr
		}
		if exists {
			return nil
		}
	}
	return err
}
func (r *favoriteRepo) Exists(ctx context.Context, tenant, user int64, kind string, id int64) (bool, error) {
	return r.data.db.Favorite.Query().Where(favorite.TenantIDEQ(tenant), favorite.UserIDEQ(user), favorite.ResourceTypeEQ(favorite.ResourceType(kind)), favorite.ResourceIDEQ(id)).Exist(ctx)
}
func (r *favoriteRepo) List(ctx context.Context, tenant, user int64, kind, keyword string, offset, limit int) ([]*ent.Favorite, int, error) {
	q := r.data.db.Favorite.Query().Where(favorite.TenantIDEQ(tenant), favorite.UserIDEQ(user))
	if kind != "" {
		q.Where(favorite.ResourceTypeEQ(favorite.ResourceType(kind)))
	}
	if keyword != "" {
		// 先批量搜索当前租户资源，再约束收藏关系；不逐卡片查详情，也不缓存过期名称。
		agents, err := r.data.db.Agent.Query().Where(agent.TenantIDEQ(tenant), agent.DeletedAtIsNil(), agent.StatusNEQ(3), agent.NameContainsFold(keyword)).IDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		prompts, err := r.data.db.PromptTemplate.Query().Where(prompttemplate.TenantIDEQ(tenant), prompttemplate.DeletedAtIsNil(), prompttemplate.StatusNEQ(3), prompttemplate.NameContainsFold(keyword)).IDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		skills, err := r.data.db.Skill.Query().Where(skill.TenantIDEQ(tenant), skill.DeletedAtIsNil(), skill.StatusNEQ(3), skill.NameContainsFold(keyword)).IDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		knowledges, err := r.data.db.Knowledge.Query().Where(knowledge.TenantIDEQ(tenant), knowledge.DeletedAtIsNil(), knowledge.NameContainsFold(keyword)).IDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		q.Where(favorite.Or(
			favorite.And(favorite.ResourceTypeEQ(favorite.ResourceTypeAgent), favorite.ResourceIDIn(agents...)),
			favorite.And(favorite.ResourceTypeEQ(favorite.ResourceTypePromptTemplate), favorite.ResourceIDIn(prompts...)),
			favorite.And(favorite.ResourceTypeEQ(favorite.ResourceTypeSkill), favorite.ResourceIDIn(skills...)),
			favorite.And(favorite.ResourceTypeEQ(favorite.ResourceTypeKnowledge), favorite.ResourceIDIn(knowledges...)),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(ent.Desc(favorite.FieldCreatedAt), ent.Desc(favorite.FieldID)).Offset(offset).Limit(limit).All(ctx)
	return rows, total, err
}
func (r *favoriteRepo) Resolve(ctx context.Context, tenant int64, rows []biz.FavoriteRef) (map[int64]*biz.FavoriteResource, error) {
	grouped := map[favorite.ResourceType][]int64{}
	for _, row := range rows {
		grouped[favorite.ResourceType(row.ResourceType)] = append(grouped[favorite.ResourceType(row.ResourceType)], row.ResourceID)
	}
	resources := map[favorite.ResourceType]map[int64]*biz.FavoriteResource{}
	if ids := grouped[favorite.ResourceTypeAgent]; len(ids) > 0 {
		items, err := r.data.db.Agent.Query().Where(agent.TenantIDEQ(tenant), agent.IDIn(ids...), agent.DeletedAtIsNil(), agent.StatusNEQ(3)).All(ctx)
		if err != nil {
			return nil, err
		}
		resources[favorite.ResourceTypeAgent] = map[int64]*biz.FavoriteResource{}
		for _, item := range items {
			resources[favorite.ResourceTypeAgent][item.ID] = &biz.FavoriteResource{Name: item.Name, Description: item.Description, Available: item.Status == 1 && item.Published}
		}
	}
	if ids := grouped[favorite.ResourceTypePromptTemplate]; len(ids) > 0 {
		items, err := r.data.db.PromptTemplate.Query().Where(prompttemplate.TenantIDEQ(tenant), prompttemplate.IDIn(ids...), prompttemplate.DeletedAtIsNil(), prompttemplate.StatusNEQ(3)).All(ctx)
		if err != nil {
			return nil, err
		}
		resources[favorite.ResourceTypePromptTemplate] = map[int64]*biz.FavoriteResource{}
		for _, item := range items {
			resources[favorite.ResourceTypePromptTemplate][item.ID] = &biz.FavoriteResource{Name: item.Name, Available: item.Status == 1}
		}
	}
	if ids := grouped[favorite.ResourceTypeSkill]; len(ids) > 0 {
		items, err := r.data.db.Skill.Query().Where(skill.TenantIDEQ(tenant), skill.IDIn(ids...), skill.DeletedAtIsNil(), skill.StatusNEQ(3)).All(ctx)
		if err != nil {
			return nil, err
		}
		resources[favorite.ResourceTypeSkill] = map[int64]*biz.FavoriteResource{}
		for _, item := range items {
			resources[favorite.ResourceTypeSkill][item.ID] = &biz.FavoriteResource{Name: item.Name, Description: item.Description, Available: item.Status == 1}
		}
	}
	if ids := grouped[favorite.ResourceTypeKnowledge]; len(ids) > 0 {
		items, err := r.data.db.Knowledge.Query().Where(knowledge.TenantIDEQ(tenant), knowledge.IDIn(ids...), knowledge.DeletedAtIsNil()).All(ctx)
		if err != nil {
			return nil, err
		}
		resources[favorite.ResourceTypeKnowledge] = map[int64]*biz.FavoriteResource{}
		for _, item := range items {
			resources[favorite.ResourceTypeKnowledge][item.ID] = &biz.FavoriteResource{Name: item.Name, Available: item.Status == knowledge.StatusActive}
		}
	}
	out := map[int64]*biz.FavoriteResource{}
	for _, row := range rows {
		if item := resources[favorite.ResourceType(row.ResourceType)][row.ResourceID]; item != nil {
			out[row.ID] = &biz.FavoriteResource{Name: item.Name, Description: item.Description, Available: item.Available}
		}
	}
	return out, nil
}
