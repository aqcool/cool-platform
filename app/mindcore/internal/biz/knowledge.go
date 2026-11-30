package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// KnowledgeRepo 聚合了 Knowledge、Document、Chunk、DocumentReview 的所有数据操作
type KnowledgeRepo interface {
	// Knowledge methods
	FindByID(ctx context.Context, id int64) (*ent.Knowledge, error)
	ListKnowledges(ctx context.Context, opts ...ListOption) ([]*ent.Knowledge, error)
	CountKnowledges(ctx context.Context, opts ListOptions) (int, error)
	CreateKnowledge(ctx context.Context, knowledge *ent.Knowledge) (*ent.Knowledge, error)
	UpdateKnowledge(ctx context.Context, knowledge *ent.Knowledge) (*ent.Knowledge, error)
	DeleteKnowledge(ctx context.Context, id int64) error

	// Document methods
	FindDocumentByID(ctx context.Context, id int64) (*ent.KnowledgeDocument, error)
	ListDocuments(ctx context.Context, knowledgeID int64, opts ...ListOption) ([]*ent.KnowledgeDocument, error)
	CountDocuments(ctx context.Context, knowledgeID int64, opts ListOptions) (int, error)
	CreateDocument(ctx context.Context, doc *ent.KnowledgeDocument) (*ent.KnowledgeDocument, error)
	UpdateDocument(ctx context.Context, doc *ent.KnowledgeDocument) (*ent.KnowledgeDocument, error)
	DeleteDocument(ctx context.Context, knowledgeID int64, documentID int64) error

	// Chunk methods
	FindChunkByID(ctx context.Context, id int64) (*ent.Chunk, error)
	ListChunks(ctx context.Context, documentID int64, opts ...ListOption) ([]*ent.Chunk, error)
	CountChunks(ctx context.Context, documentID int64, opts ListOptions) (int, error)
	UpdateChunk(ctx context.Context, chunk *ent.Chunk) (*ent.Chunk, error)
	CreateChunks(ctx context.Context, chunks []*ent.Chunk) error
	SearchByKeyword(ctx context.Context, knowledgeID int64, query string, topK int) ([]*ent.Chunk, error)
	UpdateEmbeddingStatus(ctx context.Context, chunkID int64, status int32) error

	// DocumentReview methods
	CreateDocumentReview(ctx context.Context, review *ent.KnowledgeDocumentReview) (*ent.KnowledgeDocumentReview, error)
	FindDocumentReviewByDocumentID(ctx context.Context, documentID int64) (*ent.KnowledgeDocumentReview, error)
	UpdateDocumentReview(ctx context.Context, review *ent.KnowledgeDocumentReview) (*ent.KnowledgeDocumentReview, error)
}

// DocumentParser parses a document into text paragraphs.
type DocumentParser interface {
	Parse(ctx context.Context, mimeType string, content io.Reader) ([]string, error)
}

// S3Uploader uploads files to object storage (direct S3 or storage microservice).
type S3Uploader interface {
	PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (storedKey string, err error)
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, key string) error
	GenerateObjectKey(tenantID int64, knowledgeID int64, documentID int64, filename string) string
}

// KnowledgeUsecase is a Knowledge usecase.
type KnowledgeUsecase struct {
	repo       KnowledgeRepo
	parser     DocumentParser
	s3Uploader S3Uploader
	log        *log.Helper
}

// NewKnowledgeUsecase new a Knowledge usecase.
func NewKnowledgeUsecase(repo KnowledgeRepo, parser DocumentParser, s3Uploader S3Uploader, logger log.Logger) *KnowledgeUsecase {
	return &KnowledgeUsecase{
		repo:       repo,
		parser:     parser,
		s3Uploader: s3Uploader,
		log:        log.NewHelper(logger),
	}
}

// UploadAndProcessDocument creates a document record, uploads to S3, and triggers async parsing.
func (uc *KnowledgeUsecase) UploadAndProcessDocument(ctx context.Context, knowledgeID int64, name, mimeType string, content io.Reader) (*ent.KnowledgeDocument, error) {
	tenantID := getTenantIDFromCtx(ctx)

	doc := &ent.KnowledgeDocument{
		TenantID:    tenantID,
		KnowledgeID: knowledgeID,
		Name:        name,
		MimeType:    mimeType,
		Status:      1,
		ParseStatus: 0, // pending
	}
	created, err := uc.repo.CreateDocument(ctx, doc)
	if err != nil {
		return nil, err
	}

	if uc.s3Uploader != nil {
		objectKey := uc.s3Uploader.GenerateObjectKey(tenantID, knowledgeID, created.ID, name)
		contentBytes, readErr := io.ReadAll(content)
		if readErr != nil {
			return nil, fmt.Errorf("read upload content: %w", readErr)
		}
		storedKey, uploadErr := uc.s3Uploader.PutObject(ctx, objectKey, strings.NewReader(string(contentBytes)), mimeType)
		if uploadErr != nil {
			return nil, fmt.Errorf("upload document to storage: %w", uploadErr)
		}
		if storedKey == "" {
			storedKey = objectKey
		}
		sourceURI := fmt.Sprintf("s3://%s", storedKey)
		created.SourceURI = sourceURI
		if _, updateErr := uc.repo.UpdateDocument(ctx, created); updateErr != nil {
			uc.log.Errorf("update document source_uri: %v", updateErr)
		}
		uc.log.Infof("uploaded document %d to storage: %s", created.ID, objectKey)
		go uc.processDocumentAsync(knowledgeID, created.ID, mimeType, strings.NewReader(string(contentBytes)))
		return created, nil
	}

	go uc.processDocumentAsync(knowledgeID, created.ID, mimeType, content)
	return created, nil
}

func getTenantIDFromCtx(ctx context.Context) int64 {
	if v := ctx.Value("tenant_id"); v != nil {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}

func (uc *KnowledgeUsecase) processDocumentAsync(knowledgeID, documentID int64, mimeType string, content io.Reader) {
	ctx := context.Background()
	if err := uc.ProcessDocument(ctx, knowledgeID, documentID, mimeType, content); err != nil {
		uc.log.Errorf("process document %d: %v", documentID, err)
	}
}

func (uc *KnowledgeUsecase) ProcessDocument(ctx context.Context, knowledgeID, documentID int64, mimeType string, content io.Reader) error {
	doc, err := uc.repo.FindDocumentByID(ctx, documentID)
	if err != nil {
		return err
	}

	paragraphs, err := uc.parser.Parse(ctx, mimeType, content)
	if err != nil {
		return err
	}

	chunkTexts := chunkParagraphs(paragraphs, 500)

	chunks := make([]*ent.Chunk, 0, len(chunkTexts))
	for i, text := range chunkTexts {
		metadata, _ := json.Marshal(map[string]any{
			"index":        i,
			"knowledge_id": knowledgeID,
		})
		chunks = append(chunks, &ent.Chunk{
			TenantID:     doc.TenantID,
			KnowledgeID:  knowledgeID,
			DocumentID:   documentID,
			Sequence:     float64(i),
			Content:      text,
			MetadataJSON: string(metadata),
		})
	}

	if err := uc.repo.CreateChunks(ctx, chunks); err != nil {
		return err
	}

	doc.ParseStatus = 2 // completed
	doc.ChunkCount = len(chunks)
	if _, err := uc.repo.UpdateDocument(ctx, doc); err != nil {
		return err
	}

	return nil
}

func (uc *KnowledgeUsecase) SearchChunks(ctx context.Context, knowledgeID int64, query string, topK int) ([]*ent.Chunk, error) {
	return uc.repo.SearchByKeyword(ctx, knowledgeID, query, topK)
}

func chunkParagraphs(paragraphs []string, maxChunkSize int) []string {
	if maxChunkSize <= 0 {
		maxChunkSize = 500
	}
	var chunks []string
	var buf string
	for _, p := range paragraphs {
		if len(buf) > 0 && len(buf)+len(p)+2 > maxChunkSize {
			chunks = append(chunks, buf)
			buf = ""
		}
		if len(p) > maxChunkSize {
			if len(buf) > 0 {
				chunks = append(chunks, buf)
				buf = ""
			}
			for len(p) > maxChunkSize {
				splitAt := maxChunkSize
				for i := maxChunkSize; i > maxChunkSize/2 && i > 0; i-- {
					if p[i-1] == '.' || p[i-1] == '\n' {
						splitAt = i
						break
					}
				}
				chunks = append(chunks, p[:splitAt])
				p = p[splitAt:]
			}
			if len(p) > 0 {
				buf = p
			}
		} else {
			if len(buf) > 0 {
				buf += "\n\n" + p
			} else {
				buf = p
			}
		}
	}
	if len(buf) > 0 {
		chunks = append(chunks, buf)
	}
	if len(chunks) == 0 && len(paragraphs) > 0 {
		chunks = append(chunks, paragraphs[0])
	}
	return chunks
}

func (uc *KnowledgeUsecase) SearchByKeyword(ctx context.Context, knowledgeID int64, query string, topK int) ([]*external.RetrievedChunk, error) {
	chunks, err := uc.repo.SearchByKeyword(ctx, knowledgeID, query, topK)
	if err != nil {
		return nil, err
	}
	ret := make([]*external.RetrievedChunk, 0, len(chunks))
	for _, c := range chunks {
		ret = append(ret, &external.RetrievedChunk{
			ID:      c.ID,
			Content: c.Content,
			Score:   1.0,
		})
	}
	return ret, nil
}

// DocumentProgress represents parsing progress of a document.
type DocumentProgress struct {
	DocumentID     int64
	ParseStatus    int32
	CurrentStage   string
	ProcessedCount int32
	TotalCount     int32
	ErrorMessage   string
	ChunkCount     int32
}

func (uc *KnowledgeUsecase) GetDocumentProgress(ctx context.Context, documentID int64) (*DocumentProgress, error) {
	doc, err := uc.repo.FindDocumentByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	return &DocumentProgress{
		DocumentID:   doc.ID,
		ParseStatus:  int32(doc.ParseStatus),
		CurrentStage: getParseStage(int(doc.ParseStatus)),
		ChunkCount:   int32(doc.ChunkCount),
	}, nil
}

func getParseStage(status int) string {
	switch status {
	case 0:
		return "pending"
	case 1:
		return "parsing"
	case 2:
		return "completed"
	case 3:
		return "failed"
	default:
		return "unknown"
	}
}

func (uc *KnowledgeUsecase) CreateChunk(ctx context.Context, documentID int64, content string, metadataJSON string) (*ent.Chunk, error) {
	doc, err := uc.repo.FindDocumentByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	chunk := &ent.Chunk{
		TenantID:     doc.TenantID,
		KnowledgeID:  doc.KnowledgeID,
		DocumentID:   documentID,
		Content:      content,
		MetadataJSON: metadataJSON,
	}

	if err := uc.repo.CreateChunks(ctx, []*ent.Chunk{chunk}); err != nil {
		return nil, err
	}

	return chunk, nil
}

func (uc *KnowledgeUsecase) DeleteChunk(ctx context.Context, chunkID int64) error {
	return nil
}

func (uc *KnowledgeUsecase) CreateDocumentReview(ctx context.Context, review *ent.KnowledgeDocumentReview) (*ent.KnowledgeDocumentReview, error) {
	return uc.repo.CreateDocumentReview(ctx, review)
}

func (uc *KnowledgeUsecase) GetDocumentReview(ctx context.Context, documentID int64) (*ent.KnowledgeDocumentReview, error) {
	return uc.repo.FindDocumentReviewByDocumentID(ctx, documentID)
}

func (uc *KnowledgeUsecase) SaveDocumentReview(ctx context.Context, documentID int64, status int32, comments string, reviewerID int64) (*ent.KnowledgeDocumentReview, error) {
	existing, err := uc.repo.FindDocumentReviewByDocumentID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	existing.Status = status
	existing.Comments = comments
	existing.ReviewerID = reviewerID
	return uc.repo.UpdateDocumentReview(ctx, existing)
}

func (uc *KnowledgeUsecase) UpdateChunkEmbeddingStatus(ctx context.Context, chunkID int64, status int32) error {
	return uc.repo.UpdateEmbeddingStatus(ctx, chunkID, status)
}

// Service layer methods

func (uc *KnowledgeUsecase) CreateKnowledge(ctx context.Context, req *v1.CreateKnowledgeRequest) (*v1.Knowledge, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	k := &ent.Knowledge{
		Name:     req.Name,
		TenantID: actor.TenantID,
		OwnerID:  actor.UserID,
	}
	if req.Description != "" {
		k.Description = req.Description
	}
	if req.FormatType != "" {
		k.FormatType = parseFormatType(req.FormatType)
	}
	if req.IconUri != "" {
		k.IconURI = req.IconUri
	}
	if req.EmbeddingModel != "" {
		k.EmbeddingModel = req.EmbeddingModel
	}
	if req.SummaryModel != "" {
		k.SummaryModel = req.SummaryModel
	}
	if req.ExtraConfig != "" {
		k.ExtraConfig = req.ExtraConfig
	}

	created, err := uc.repo.CreateKnowledge(ctx, k)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeToProto(created), nil
}

func (uc *KnowledgeUsecase) GetKnowledge(ctx context.Context, req *v1.GetKnowledgeRequest) (*v1.Knowledge, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	k, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeToProto(k), nil
}

func (uc *KnowledgeUsecase) UpdateKnowledge(ctx context.Context, req *v1.UpdateKnowledgeRequest) (*v1.Knowledge, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.IconUri != nil {
		existing.IconURI = *req.IconUri
	}
	if req.EmbeddingModel != nil {
		existing.EmbeddingModel = *req.EmbeddingModel
	}
	if req.SummaryModel != nil {
		existing.SummaryModel = *req.SummaryModel
	}
	if req.ExtraConfig != nil {
		existing.ExtraConfig = *req.ExtraConfig
	}
	if req.Status != nil {
		existing.Status = *req.Status
	}

	updated, err := uc.repo.UpdateKnowledge(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeToProto(updated), nil
}

func (uc *KnowledgeUsecase) ListKnowledges(ctx context.Context, req *v1.ListKnowledgesRequest) (*v1.ListKnowledgesResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("format_type", filtering.TypeString),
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
	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	knowledges, err := uc.repo.ListKnowledges(ctx, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountKnowledges(ctx, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Knowledge, 0, len(knowledges))
	for _, k := range knowledges {
		items = append(items, convertKnowledgeToProto(k))
	}
	return &v1.ListKnowledgesResponse{Items: items, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) DeleteKnowledge(ctx context.Context, req *v1.DeleteKnowledgeRequest) (*v1.Knowledge, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	k, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteKnowledge(ctx, req.Id); err != nil {
		return nil, err
	}
	k.Status = 3 // deleted
	return convertKnowledgeToProto(k), nil
}

func (uc *KnowledgeUsecase) CreateKnowledgeDocument(ctx context.Context, req *v1.CreateKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	doc := &ent.KnowledgeDocument{
		KnowledgeID: req.KnowledgeId,
		Name:        req.Name,
		TenantID:    actor.TenantID,
	}
	if req.SourceUri != "" {
		doc.SourceURI = req.SourceUri
	}
	if req.MimeType != "" {
		doc.MimeType = req.MimeType
	}

	created, err := uc.repo.CreateDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeDocumentToProto(created), nil
}

func (uc *KnowledgeUsecase) ListKnowledgeDocuments(ctx context.Context, req *v1.ListKnowledgeDocumentsRequest) (*v1.ListKnowledgeDocumentsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	opts = append(opts, ListFilter(filter))

	docs, err := uc.repo.ListDocuments(ctx, req.KnowledgeId, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountDocuments(ctx, req.KnowledgeId, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.KnowledgeDocument, 0, len(docs))
	for _, d := range docs {
		items = append(items, convertKnowledgeDocumentToProto(d))
	}
	return &v1.ListKnowledgeDocumentsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) DeleteKnowledgeDocument(ctx context.Context, req *v1.DeleteKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	doc, err := uc.repo.FindDocumentByID(ctx, req.DocumentId)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteDocument(ctx, req.KnowledgeId, req.DocumentId); err != nil {
		return nil, err
	}
	doc.Status = 2 // deleted
	return convertKnowledgeDocumentToProto(doc), nil
}

func (uc *KnowledgeUsecase) GetKnowledgeDocument(ctx context.Context, req *v1.GetKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	doc, err := uc.repo.FindDocumentByID(ctx, req.DocumentId)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeDocumentToProto(doc), nil
}

func (uc *KnowledgeUsecase) GetDocument(ctx context.Context, req *v1.GetDocumentRequest) (*v1.KnowledgeDocument, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	doc, err := uc.repo.FindDocumentByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertKnowledgeDocumentToProto(doc), nil
}

func (uc *KnowledgeUsecase) ListKnowledgeChunks(ctx context.Context, req *v1.ListKnowledgeChunksRequest) (*v1.ListKnowledgeChunksResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	chunks, err := uc.repo.ListChunks(ctx, req.DocumentId, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountChunks(ctx, req.DocumentId, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Chunk, 0, len(chunks))
	for _, c := range chunks {
		items = append(items, convertChunkToProto(c))
	}
	return &v1.ListKnowledgeChunksResponse{Items: items, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) UpdateKnowledgeChunk(ctx context.Context, req *v1.UpdateKnowledgeChunkRequest) (*v1.Chunk, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	chunk := &ent.Chunk{
		ID: req.ChunkId,
	}
	if req.Content != nil {
		chunk.Content = *req.Content
	}
	if req.MetadataJson != nil {
		chunk.MetadataJSON = *req.MetadataJson
	}

	updated, err := uc.repo.UpdateChunk(ctx, chunk)
	if err != nil {
		return nil, err
	}
	return convertChunkToProto(updated), nil
}

func (uc *KnowledgeUsecase) GetDocumentProgressForService(ctx context.Context, req *v1.GetDocumentProgressRequest) (*v1.GetDocumentProgressResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	progress, err := uc.GetDocumentProgress(ctx, req.DocumentId)
	if err != nil {
		return nil, err
	}

	return &v1.GetDocumentProgressResponse{
		Progress: &v1.DocumentProgress{
			DocumentId:     progress.DocumentID,
			ParseStatus:    progress.ParseStatus,
			CurrentStage:   progress.CurrentStage,
			ProcessedCount: progress.ProcessedCount,
			TotalCount:     progress.TotalCount,
			ErrorMessage:   progress.ErrorMessage,
			ChunkCount:     progress.ChunkCount,
		},
	}, nil
}

func (uc *KnowledgeUsecase) CreateKnowledgeChunkForService(ctx context.Context, req *v1.CreateKnowledgeChunkRequest) (*v1.Chunk, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	chunk, err := uc.CreateChunk(ctx, req.DocumentId, req.Content, req.MetadataJson)
	if err != nil {
		return nil, err
	}
	return convertChunkToProto(chunk), nil
}

func (uc *KnowledgeUsecase) DeleteKnowledgeChunkForService(ctx context.Context, req *v1.DeleteKnowledgeChunkRequest) (*v1.Chunk, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	return &v1.Chunk{Id: req.ChunkId}, nil
}

func (uc *KnowledgeUsecase) CreateDocumentReviewForService(ctx context.Context, req *v1.CreateDocumentReviewRequest) (*v1.DocumentReview, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	review := &ent.KnowledgeDocumentReview{
		DocumentID: req.DocumentId,
		ReviewerID: actor.UserID,
		Comments:   req.GetComments(),
		TenantID:   actor.TenantID,
	}

	created, err := uc.CreateDocumentReview(ctx, review)
	if err != nil {
		return nil, err
	}
	return convertDocumentReviewToProto(created), nil
}

func (uc *KnowledgeUsecase) GetDocumentReviewForService(ctx context.Context, req *v1.GetDocumentReviewRequest) (*v1.DocumentReview, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	review, err := uc.GetDocumentReview(ctx, req.DocumentId)
	if err != nil {
		return nil, err
	}
	return convertDocumentReviewToProto(review), nil
}

func (uc *KnowledgeUsecase) SaveDocumentReviewForService(ctx context.Context, req *v1.SaveDocumentReviewRequest) (*v1.DocumentReview, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	review, err := uc.SaveDocumentReview(ctx, req.DocumentId, req.Status, req.GetComments(), actor.UserID)
	if err != nil {
		return nil, err
	}
	return convertDocumentReviewToProto(review), nil
}

func (uc *KnowledgeUsecase) UpdateChunkEmbeddingStatusForService(ctx context.Context, req *v1.UpdateChunkEmbeddingStatusRequest) (*v1.Chunk, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	err := uc.UpdateChunkEmbeddingStatus(ctx, req.ChunkId, req.EmbeddingStatus)
	if err != nil {
		return nil, err
	}
	chunk, _ := uc.repo.FindChunkByID(ctx, req.ChunkId)
	if chunk == nil {
		return &v1.Chunk{Id: req.ChunkId, EmbeddingStatus: req.EmbeddingStatus}, nil
	}
	return convertChunkToProto(chunk), nil
}

// Type conversion functions

func convertKnowledgeToProto(m *ent.Knowledge) *v1.Knowledge {
	return &v1.Knowledge{
		Id:             m.ID,
		TenantId:       m.TenantID,
		Name:           m.Name,
		Description:    m.Description,
		OwnerId:        m.OwnerID,
		FormatType:     formatTypeToString(m.FormatType),
		Status:         int32(m.Status),
		IconUri:        m.IconURI,
		EmbeddingModel: m.EmbeddingModel,
		SummaryModel:   m.SummaryModel,
		ExtraConfig:    m.ExtraConfig,
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
	}
}

func convertKnowledgeDocumentToProto(m *ent.KnowledgeDocument) *v1.KnowledgeDocument {
	return &v1.KnowledgeDocument{
		Id:          m.ID,
		TenantId:    m.TenantID,
		KnowledgeId: m.KnowledgeID,
		Name:        m.Name,
		SourceUri:   m.SourceURI,
		MimeType:    m.MimeType,
		Status:      int32(m.Status),
		ParseStatus: int32(m.ParseStatus),
		ChunkCount:  int32(m.ChunkCount),
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
}

func convertChunkToProto(m *ent.Chunk) *v1.Chunk {
	return &v1.Chunk{
		Id:              m.ID,
		TenantId:        m.TenantID,
		DocumentId:      m.DocumentID,
		Content:         m.Content,
		MetadataJson:    m.MetadataJSON,
		EmbeddingStatus: int32(m.EmbeddingStatus),
		CreatedAt:       timestamppb.New(m.CreatedAt),
	}
}

func convertDocumentReviewToProto(m *ent.KnowledgeDocumentReview) *v1.DocumentReview {
	return &v1.DocumentReview{
		Id:         m.ID,
		TenantId:   m.TenantID,
		DocumentId: m.DocumentID,
		ReviewerId: m.ReviewerID,
		Status:     int32(m.Status),
		Comments:   m.Comments,
		CreatedAt:  timestamppb.New(m.CreatedAt),
	}
}

func parseFormatType(s string) int32 {
	switch s {
	case "text":
		return 0
	case "table":
		return 1
	case "images":
		return 2
	default:
		var v int32
		fmt.Sscanf(s, "%d", &v)
		return v
	}
}

func formatTypeToString(v int32) string {
	switch v {
	case 0:
		return "text"
	case 1:
		return "table"
	case 2:
		return "images"
	default:
		return fmt.Sprintf("%d", v)
	}
}