package service

import (
	"context"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

type ArtifactService struct {
	v1.UnimplementedArtifactServiceServer
	uc *biz.ArtifactUsecase
}

func NewArtifactService(uc *biz.ArtifactUsecase) *ArtifactService { return &ArtifactService{uc: uc} }
func (s *ArtifactService) ListArtifacts(ctx context.Context, req *v1.ListArtifactsRequest) (*v1.ListArtifactsResponse, error) {
	return s.uc.ListArtifacts(ctx, req)
}
func (s *ArtifactService) BackfillArtifacts(ctx context.Context, req *v1.BackfillArtifactsRequest) (*v1.BackfillArtifactsResponse, error) {
	return s.uc.BackfillArtifacts(ctx, req)
}
func (s *ArtifactService) DownloadArtifact(ctx context.Context, req *v1.DownloadArtifactRequest) (*v1.DownloadArtifactResponse, error) {
	return s.uc.DownloadArtifact(ctx, req)
}
func (s *ArtifactService) DownloadArtifactHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	req := &v1.DownloadArtifactRequest{SessionId: q.Get("session_id"), Name: q.Get("name")}
	if raw := q.Get("id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			khttp.DefaultErrorEncoder(w, r, errors.BadRequest("ARTIFACT_INVALID", "制品 ID 无效"))
			return
		}
		req.Id = id
	}
	if raw := q.Get("version"); raw != "" {
		version, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || version < 0 {
			khttp.DefaultErrorEncoder(w, r, errors.BadRequest("ARTIFACT_INVALID", "制品版本无效"))
			return
		}
		v := int32(version)
		req.Version = &v
	}
	file, err := s.uc.DownloadArtifact(r.Context(), req)
	if err != nil {
		khttp.DefaultErrorEncoder(w, r, err)
		return
	}
	name := path.Base(strings.TrimPrefix(file.Name, "user:"))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	contentType, _, err := mime.ParseMediaType(file.MimeType)
	if err != nil {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	_, _ = w.Write(file.Data)
}

func (s *ArtifactService) ListArtifactVersions(ctx context.Context, req *v1.ListArtifactVersionsRequest) (*v1.ListArtifactVersionsResponse, error) {
	return s.uc.ListArtifactVersions(ctx, req)
}
func (s *ArtifactService) DeleteArtifact(ctx context.Context, req *v1.DeleteArtifactRequest) (*v1.DeleteArtifactResponse, error) {
	return s.uc.DeleteArtifact(ctx, req)
}
