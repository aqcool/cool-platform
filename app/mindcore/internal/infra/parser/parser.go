package parser

import (
	"context"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
)

// Service is MindCore's single parsing infrastructure facade. It owns input
// preparation and provider execution while knowledge ingestion remains
// responsible for persistence, chunking and indexing.
type Service struct {
	documents *Parser
	mediaPrep *FFmpegPreparer
	providers *ProcessorClient
	media     *MediaClient
}

func NewService(runtime *conf.KnowledgeRuntime, resolver CapabilityResolver, dependencies ...any) *Service {
	return &Service{
		documents: NewParser(runtime),
		mediaPrep: NewFFmpegPreparer(runtime),
		providers: NewProcessorClient(resolver),
		media:     NewMediaClient(resolver, dependencies...),
	}
}

func (s *Service) ParseDocument(ctx context.Context, request knowledgebiz.DocumentParseRequest) (*knowledgebiz.DocumentParseResult, error) {
	return s.documents.ParseDocument(ctx, request)
}

func (s *Service) Prepare(ctx context.Context, request knowledgebiz.MediaPrepareRequest) (*knowledgebiz.PreparedMedia, error) {
	return s.mediaPrep.Prepare(ctx, request)
}

func (s *Service) ParseBoundDocument(
	ctx context.Context,
	tenantID int64,
	binding, filename, mimeType string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	return s.providers.ParseDocument(ctx, tenantID, binding, filename, mimeType, payload)
}

func (s *Service) ParseImage(ctx context.Context, tenantID int64, binding string, payload []byte) (*knowledgebiz.DocumentParseResult, error) {
	return s.providers.ParseImage(ctx, tenantID, binding, payload)
}

func (s *Service) ParsePDF(ctx context.Context, tenantID int64, binding string, payload []byte) (*knowledgebiz.DocumentParseResult, error) {
	return s.providers.ParsePDF(ctx, tenantID, binding, payload)
}

func (s *Service) TranscribeFile(
	ctx context.Context,
	tenantID int64,
	binding, path string,
	options MediaASROptions,
) (MediaInferenceResult, error) {
	return s.media.TranscribeFile(ctx, tenantID, binding, path, options)
}

func (s *Service) DetectAudioEventsFile(
	ctx context.Context,
	tenantID int64,
	binding, path string,
	durationMS int64,
) (MediaInferenceResult, error) {
	return s.media.DetectAudioEventsFile(ctx, tenantID, binding, path, durationMS)
}

var (
	_ knowledgebiz.DocumentParser = (*Service)(nil)
	_ knowledgebiz.MediaPreparer  = (*Service)(nil)
)
