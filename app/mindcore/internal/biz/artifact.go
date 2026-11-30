package biz

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
)

const ArtifactStorageStatusDeleted = "deleted"

type ArtifactSource struct {
	AgentName       string
	SourceSessionID string
}

type ArtifactLookup struct {
	ID        int64
	SessionID string
	Name      string
	Version   *int
}

type ArtifactRepo interface {
	List(context.Context, int64, int64, string, string, int, int) ([]*ent.Artifact, int, map[int64]*ArtifactSource, error)
	Find(context.Context, int64, int64, ArtifactLookup) (*ent.Artifact, error)
	Versions(context.Context, int64, int64, *ent.Artifact, int, int) ([]*ent.Artifact, int, error)
	Delete(context.Context, int64, int64, *ent.Artifact, bool) (int, error)
	MarkMissing(context.Context, int64, int64, int64) error
	Backfill(context.Context, int64, int64) (int, error)
}
type ArtifactUsecase struct {
	repo    ArtifactRepo
	storage artifact.Service
}

func NewArtifactUsecase(repo ArtifactRepo, storage artifact.Service) *ArtifactUsecase {
	return &ArtifactUsecase{repo: repo, storage: storage}
}
func (uc *ArtifactUsecase) ListArtifacts(ctx context.Context, req *v1.ListArtifactsRequest) (*v1.ListArtifactsResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	switch req.Kind {
	case "", "document", "spreadsheet", "presentation", "image", "audio", "video", "other":
	default:
		return nil, errors.BadRequest("ARTIFACT_KIND", "不支持的制品类型")
	}
	size, page := querybiz.DefaultPageSize(req.PageSize), querybiz.DefaultPage(req.Page)
	rows, total, sources, err := uc.repo.List(ctx, tenant, user, strings.TrimSpace(req.Keyword), req.Kind, (page-1)*size, size)
	if err != nil {
		return nil, err
	}
	out := &v1.ListArtifactsResponse{Items: []*v1.Artifact{}, Total: int32(total)}
	for _, row := range rows {
		item := artifactMessage(row)
		if origin := sources[row.ID]; origin != nil {
			item.AgentName, item.SourceSessionId = origin.AgentName, origin.SourceSessionID
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
func (uc *ArtifactUsecase) DownloadArtifact(ctx context.Context, req *v1.DownloadArtifactRequest) (*v1.DownloadArtifactResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Id <= 0 && (strings.TrimSpace(req.SessionId) == "" || strings.TrimSpace(req.Name) == "") {
		return nil, errors.BadRequest("ARTIFACT_INVALID", "需要制品 ID 或 session_id 与 name")
	}
	if req.Version != nil && req.GetVersion() < 0 {
		return nil, errors.BadRequest("ARTIFACT_INVALID", "版本不能为负数")
	}
	lookup := ArtifactLookup{ID: req.Id, SessionID: req.SessionId, Name: req.Name}
	if req.Version != nil {
		v := int(req.GetVersion())
		lookup.Version = &v
	}
	row, err := uc.repo.Find(ctx, tenant, user, lookup)
	if err != nil {
		return nil, err
	}
	if string(row.StorageStatus) == ArtifactStorageStatusDeleted {
		return nil, errors.NotFound("ARTIFACT", "制品已删除")
	}
	version := row.Version
	file, err := uc.storage.LoadArtifact(ctx, artifact.SessionInfo{AppName: row.AppName, UserID: fmt.Sprint(user), SessionID: row.SessionID}, row.Name, &version)
	if err != nil {
		return nil, err
	}
	if file == nil {
		if err := uc.repo.MarkMissing(ctx, tenant, user, row.ID); err != nil {
			return nil, err
		}
		return nil, errors.NotFound("ARTIFACT_MISSING", "制品文件已不存在")
	}
	return &v1.DownloadArtifactResponse{Data: file.Data, Name: row.Name, MimeType: file.MimeType}, nil
}
func (uc *ArtifactUsecase) BackfillArtifacts(ctx context.Context, _ *v1.BackfillArtifactsRequest) (*v1.BackfillArtifactsResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	count, err := uc.repo.Backfill(ctx, tenant, user)
	if err != nil {
		return nil, err
	}
	return &v1.BackfillArtifactsResponse{Indexed: int32(count)}, nil
}

func artifactMessage(row *ent.Artifact) *v1.Artifact {
	return &v1.Artifact{Id: row.ID, Name: row.Name, Version: int32(row.Version), MimeType: row.MimeType, SizeBytes: row.SizeBytes, SessionId: row.SessionID, AgentId: row.AgentID, RunId: row.RunID, StorageStatus: string(row.StorageStatus), CreatedAt: timestamppb.New(row.CreatedAt)}
}
func (uc *ArtifactUsecase) ListArtifactVersions(ctx context.Context, req *v1.ListArtifactVersionsRequest) (*v1.ListArtifactVersionsResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Id <= 0 {
		return nil, errors.BadRequest("ARTIFACT_INVALID", "制品 ID 无效")
	}
	row, err := uc.repo.Find(ctx, tenant, user, ArtifactLookup{ID: req.Id})
	if err != nil {
		return nil, err
	}
	page, size := querybiz.DefaultPage(req.Page), querybiz.DefaultPageSize(req.PageSize)
	rows, total, err := uc.repo.Versions(ctx, tenant, user, row, (page-1)*size, size)
	if err != nil {
		return nil, err
	}
	out := &v1.ListArtifactVersionsResponse{Items: []*v1.Artifact{}, Total: int32(total)}
	for _, version := range rows {
		out.Items = append(out.Items, artifactMessage(version))
	}
	return out, nil
}
func (uc *ArtifactUsecase) DeleteArtifact(ctx context.Context, req *v1.DeleteArtifactRequest) (*v1.DeleteArtifactResponse, error) {
	tenant, user, err := personalIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Id <= 0 {
		return nil, errors.BadRequest("ARTIFACT_INVALID", "制品 ID 无效")
	}
	row, err := uc.repo.Find(ctx, tenant, user, ArtifactLookup{ID: req.Id})
	if err != nil {
		return nil, err
	}
	count, err := uc.repo.Delete(ctx, tenant, user, row, req.AllVersions)
	if err != nil {
		return nil, err
	}
	return &v1.DeleteArtifactResponse{Deleted: int32(count)}, nil
}
