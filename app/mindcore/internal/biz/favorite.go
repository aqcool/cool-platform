package biz

import (
	"context"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// 收藏归当前登录用户，不能通过请求参数或管理员身份读取另一个用户的关系。
func personalIdentity(ctx context.Context) (int64, int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.SubjectType != authn.SubjectUser || claims.TenantID <= 0 || claims.UserID <= 0 {
		return 0, 0, authn.ErrUnauthorized
	}
	return claims.TenantID, claims.UserID, nil
}

type FavoriteRef struct {
	ID           int64
	ResourceType string
	ResourceID   int64
}

type FavoriteResource struct {
	Name        string
	Description string
	Available   bool
}

type FavoriteRepo interface {
	Set(context.Context, int64, int64, string, int64, bool) error
	Exists(context.Context, int64, int64, string, int64) (bool, error)
	List(context.Context, int64, int64, string, string, int, int) ([]*ent.Favorite, int, error)
	Resolve(context.Context, int64, []FavoriteRef) (map[int64]*FavoriteResource, error)
}
type FavoriteUsecase struct{ repo FavoriteRepo }

func NewFavoriteUsecase(repo FavoriteRepo) *FavoriteUsecase { return &FavoriteUsecase{repo: repo} }
func validateFavoriteResource(kind string, id int64) error {
	switch kind {
	case "agent", "prompt_template", "skill", "knowledge":
	default:
		return errors.BadRequest("FAVORITE_INVALID", "不支持的收藏资源类型")
	}
	if id <= 0 {
		return errors.BadRequest("FAVORITE_INVALID", "资源 ID 必须为正数")
	}
	return nil
}
func (uc *FavoriteUsecase) SetFavorite(ctx context.Context, req *v1.SetFavoriteRequest) (*v1.SetFavoriteResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateFavoriteResource(req.ResourceType, req.ResourceId); err != nil {
		return nil, err
	}
	if req.Favorited {
		refs := []FavoriteRef{{ID: 1, ResourceID: req.ResourceId, ResourceType: req.ResourceType}}
		resources, err := uc.repo.Resolve(ctx, tenant, refs)
		if err != nil {
			return nil, err
		}
		if resources[1] == nil || !resources[1].Available {
			return nil, errors.NotFound("FAVORITE_RESOURCE", "资源不存在或已不可用")
		}
	}
	if err := uc.repo.Set(ctx, tenant, user, req.ResourceType, req.ResourceId, req.Favorited); err != nil {
		return nil, err
	}
	return &v1.SetFavoriteResponse{Favorited: req.Favorited}, nil
}
func (uc *FavoriteUsecase) GetFavorite(ctx context.Context, req *v1.GetFavoriteRequest) (*v1.GetFavoriteResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateFavoriteResource(req.ResourceType, req.ResourceId); err != nil {
		return nil, err
	}
	exists, err := uc.repo.Exists(ctx, tenant, user, req.ResourceType, req.ResourceId)
	if err != nil {
		return nil, err
	}
	return &v1.GetFavoriteResponse{Favorited: exists}, nil
}
func (uc *FavoriteUsecase) ListFavorites(ctx context.Context, req *v1.ListFavoritesRequest) (*v1.ListFavoritesResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if req.ResourceType != "" {
		if err := validateFavoriteResource(req.ResourceType, 1); err != nil {
			return nil, err
		}
	}
	page, size := querybiz.DefaultPage(req.Page), querybiz.DefaultPageSize(req.PageSize)
	rows, total, err := uc.repo.List(ctx, tenant, user, req.ResourceType, strings.TrimSpace(req.Keyword), (page-1)*size, size)
	if err != nil {
		return nil, err
	}
	refs := make([]FavoriteRef, 0, len(rows))
	for _, row := range rows {
		refs = append(refs, FavoriteRef{ID: row.ID, ResourceType: string(row.ResourceType), ResourceID: row.ResourceID})
	}
	resources, err := uc.repo.Resolve(ctx, tenant, refs)
	if err != nil {
		return nil, err
	}
	out := &v1.ListFavoritesResponse{Total: int32(total), Items: []*v1.Favorite{}}
	for _, row := range rows {
		item := &v1.Favorite{
			Name:         "已失效的资源",
			ResourceId:   row.ResourceID,
			ResourceType: string(row.ResourceType),
			CreatedAt:    timestamppb.New(row.CreatedAt),
		}
		if res := resources[row.ID]; res != nil {
			item.Name = res.Name
			item.Description = res.Description
			item.Available = res.Available
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
