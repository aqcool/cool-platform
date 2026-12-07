package knowledge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	KnowledgeStatusActive   = "active"
	KnowledgeStatusDisabled = "disabled"

	KnowledgeItemStatusPending    = "pending"
	KnowledgeItemStatusProcessing = "processing"
	KnowledgeItemStatusReady      = "ready"
	KnowledgeItemStatusFailed     = "failed"
	KnowledgeItemStatusDisabled   = "disabled"

	ChunkStatusPending = "pending"
	ChunkStatusReady   = "ready"
	ChunkStatusFailed  = "failed"

	defaultMaxKnowledgeUploadBytes int64 = 50 << 20
)

func knowledgeMaxUploadBytes() int64 {
	raw := strings.TrimSpace(os.Getenv("MINDCORE_MAX_DOCUMENT_BYTES"))
	if raw == "" {
		return defaultMaxKnowledgeUploadBytes
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return defaultMaxKnowledgeUploadBytes
	}
	return value
}

var (
	ErrKnowledgeNotFound = errors.NotFound("KNOWLEDGE", "知识库不存在")

	ErrKnowledgeNotRunnable = errors.BadRequest("KNOWLEDGE_NOT_RUNNABLE", "知识库不可运行")

	ErrKnowledgeItemNotFound = errors.NotFound("KNOWLEDGE_ITEM", "知识条目不存在")

	ErrKnowledgeRetrievalUnavailable = errors.ServiceUnavailable("KNOWLEDGE_RETRIEVAL", "知识库向量检索未配置")

	ErrChunkNotFound = errors.NotFound("CHUNK", "分块不存在")

	ErrUnsupportedMimeType = errors.BadRequest("MIME_TYPE", "不支持的 MIME 类型")
)

var metadataKeyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,63}$`)

type KnowledgeListQuery struct {
	OwnerID                                int64
	Page, PageSize                         int
	Filter, OrderBy, Keyword, Type, Status string
}

type KnowledgeItemListQuery struct {
	KnowledgeID                            int64
	Page, PageSize                         int
	Filter, OrderBy, Keyword, Kind, Status string
	ParentID                               *int64
	RootOnly                               bool
}

type KnowledgeChunkListQuery struct {
	KnowledgeID, ItemID int64
	Page, PageSize      int
	OrderBy             string
	ParentID            *int64
	RootOnly            bool
}

type KnowledgeRepo interface {
	FindByID(context.Context, int64) (*ent.Knowledge, error)
	ListKnowledges(context.Context, KnowledgeListQuery) ([]*ent.Knowledge, int, error)
	CreateKnowledge(context.Context, *ent.Knowledge) (*ent.Knowledge, error)
	UpdateKnowledge(context.Context, *ent.Knowledge) (*ent.Knowledge, error)
	DeleteKnowledge(context.Context, int64) error
	CountItems(context.Context, int64) (int, error)
	CountChunks(context.Context, int64) (int, error)

	FindItemByID(context.Context, int64, int64) (*ent.KnowledgeItem, error)
	ListItems(context.Context, KnowledgeItemListQuery) ([]*ent.KnowledgeItem, int, error)
	CreateItem(context.Context, *ent.KnowledgeItem) (*ent.KnowledgeItem, error)
	UpdateItem(context.Context, *ent.KnowledgeItem) (*ent.KnowledgeItem, error)
	DeleteItem(context.Context, int64, int64) error
	CountItemChunks(context.Context, int64) (int, error)

	FindChunkByID(context.Context, int64, int64) (*ent.Chunk, error)
	ListChunks(context.Context, KnowledgeChunkListQuery) ([]*ent.Chunk, int, error)
	CreateChunk(context.Context, *ent.Chunk) (*ent.Chunk, error)
	CreateChunks(context.Context, []*ent.Chunk) error
	UpdateChunk(context.Context, *ent.Chunk) (*ent.Chunk, error)
	DeleteChunk(context.Context, int64, int64) error
}

// KnowledgeCapabilityRepo resolves tenant-scoped Integration capabilities used
// by a knowledge base. Keeping this interface narrow prevents Knowledge from
// depending on Integration's management operations.
type KnowledgeCapabilityRepo interface {
	FindByID(context.Context, int64) (*ent.Integration, error)
	FindCapabilityByID(context.Context, int64) (*ent.IntegrationCapability, error)
}

// KnowledgeRetriever is implemented by the vector/graph retrieval layer. It
// is deliberately separate from KnowledgeRepo so PostgreSQL never becomes a
// fallback search engine.
type KnowledgeRetriever interface {
	Retrieve(context.Context, external.KnowledgeSearchRequest) ([]*external.RetrievedChunk, error)
}

type KnowledgeIngestionOperation string

const (
	KnowledgeIngestionIndexKnowledge  KnowledgeIngestionOperation = "index_knowledge"
	KnowledgeIngestionIndexItem       KnowledgeIngestionOperation = "index_item"
	KnowledgeIngestionIndexChunk      KnowledgeIngestionOperation = "index_chunk"
	KnowledgeIngestionDeleteKnowledge KnowledgeIngestionOperation = "delete_knowledge"
	KnowledgeIngestionDeleteItem      KnowledgeIngestionOperation = "delete_item"
	KnowledgeIngestionDeleteChunk     KnowledgeIngestionOperation = "delete_chunk"
)

type KnowledgeIngestionPayload struct {
	Operation   KnowledgeIngestionOperation `json:"operation"`
	TenantID    int64                       `json:"tenant_id,omitempty"`
	KnowledgeID int64                       `json:"knowledge_id,omitempty"`
	ItemID      int64                       `json:"item_id,omitempty"`
	ChunkID     int64                       `json:"chunk_id,omitempty"`
	Kind        string                      `json:"kind,omitempty"`
	ObjectKey   string                      `json:"object_key,omitempty"`
	MimeType    string                      `json:"mime_type,omitempty"`
}

// KnowledgeIngestionDispatcher is backed by Hatchet. Hatchet owns retries and
// execution history; no task table is maintained by MindCore.
type KnowledgeIngestionDispatcher interface {
	EnqueueKnowledgeIngestion(context.Context, KnowledgeIngestionPayload) (string, error)
}

type S3Uploader interface {
	PutObject(context.Context, string, io.Reader, string) (string, error)
	GetObject(context.Context, string) (io.ReadCloser, error)
	DeleteObject(context.Context, string) error
	GenerateObjectKey(tenantID, knowledgeID, itemID int64, filename string) string
}

type KnowledgeUsecase struct {
	repo         KnowledgeRepo
	capabilities KnowledgeCapabilityRepo
	s3Uploader   S3Uploader
	dispatcher   KnowledgeIngestionDispatcher
	log          *slog.Logger
}

func NewKnowledgeUsecase(repo KnowledgeRepo, capabilities KnowledgeCapabilityRepo, s3Uploader S3Uploader, dispatcher KnowledgeIngestionDispatcher, logger *slog.Logger) *KnowledgeUsecase {
	return &KnowledgeUsecase{repo: repo, capabilities: capabilities, s3Uploader: s3Uploader, dispatcher: dispatcher, log: logger}
}

func requireKnowledgeClaims(ctx context.Context) (tenantID, userID int64, err error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, 0, authn.ErrUnauthorized
	}
	tenantID = claims.TenantID
	userID = claims.UserID
	return tenantID, userID, nil
}

func setKnowledgeType(po *ent.Knowledge, value string) bool {
	switch value {
	case "corpus":
		po.Type = "corpus"
	case "faq":
		po.Type = "faq"
	case "wiki":
		po.Type = "wiki"
	default:
		return false
	}
	return true
}

func setKnowledgeStatus(po *ent.Knowledge, value string) bool {
	switch value {
	case KnowledgeStatusActive:
		po.Status = KnowledgeStatusActive
	case KnowledgeStatusDisabled:
		po.Status = KnowledgeStatusDisabled
	default:
		return false
	}
	return true
}

func setKnowledgeItemKind(po *ent.KnowledgeItem, value string) bool {
	switch value {
	case "document":
		po.Kind = "document"
	case "web":
		po.Kind = "web"
	case "manual":
		po.Kind = "manual"
	case "faq":
		po.Kind = "faq"
	case "wiki":
		po.Kind = "wiki"
	case "image":
		po.Kind = "image"
	case "audio":
		po.Kind = "audio"
	case "video":
		po.Kind = "video"
	default:
		return false
	}
	return true
}

func setKnowledgeItemStatus(po *ent.KnowledgeItem, value string) bool {
	switch value {
	case KnowledgeItemStatusPending:
		po.Status = KnowledgeItemStatusPending
	case KnowledgeItemStatusProcessing:
		po.Status = KnowledgeItemStatusProcessing
	case KnowledgeItemStatusReady:
		po.Status = KnowledgeItemStatusReady
	case KnowledgeItemStatusFailed:
		po.Status = KnowledgeItemStatusFailed
	case KnowledgeItemStatusDisabled:
		po.Status = KnowledgeItemStatusDisabled
	default:
		return false
	}
	return true
}

func setChunkKind(po *ent.Chunk, value string) bool {
	switch value {
	case "text":
		po.Kind = "text"
	case "parent":
		po.Kind = "parent"
	case "table":
		po.Kind = "table"
	case "image":
		po.Kind = "image"
	case "image_region":
		po.Kind = "image_region"
	case "audio_segment":
		po.Kind = "audio_segment"
	case "video_scene":
		po.Kind = "video_scene"
	case "keyframe":
		po.Kind = "keyframe"
	case "faq_canonical":
		po.Kind = "faq_canonical"
	case "faq_similar":
		po.Kind = "faq_similar"
	case "faq_negative":
		po.Kind = "faq_negative"
	case "wiki":
		po.Kind = "wiki"
	default:
		return false
	}
	return true
}

func setChunkStatus(po *ent.Chunk, value string) bool {
	switch value {
	case ChunkStatusPending:
		po.Status = ChunkStatusPending
	case ChunkStatusReady:
		po.Status = ChunkStatusReady
	case ChunkStatusFailed:
		po.Status = ChunkStatusFailed
	default:
		return false
	}
	return true
}

func (uc *KnowledgeUsecase) CreateKnowledge(ctx context.Context, req *v1.CreateKnowledgeRequest) (*v1.Knowledge, error) {
	tenantID, userID, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	name, kind := strings.TrimSpace(req.GetName()), strings.TrimSpace(req.GetType())
	po := &ent.Knowledge{
		TenantID: tenantID, Name: name, Status: KnowledgeStatusActive,
		OwnerID: userID, CreatorID: userID, IconURI: strings.TrimSpace(req.GetIconUri()),
	}
	if name == "" || !setKnowledgeType(po, kind) {
		return nil, biz.ErrInvalidInput
	}
	metadataSchema, err := metadataFieldsToMaps(req.GetMetadataSchema())
	if err != nil {
		return nil, err
	}
	processingConfig, err := knowledgeProcessingConfigToMap(req.GetProcessingConfig())
	if err != nil {
		return nil, err
	}
	modelBindings, err := knowledgeModelBindingsToMap(req.GetModelBindings())
	if err != nil {
		return nil, err
	}
	if err := uc.validateKnowledgeModelBindings(ctx, tenantID, kind, processingConfig, modelBindings); err != nil {
		return nil, err
	}
	po.ProcessingConfig = processingConfig
	po.ModelBindings = modelBindings
	po.MetadataSchema = metadataSchema
	created, err := uc.repo.CreateKnowledge(ctx, po)
	if err != nil {
		return nil, err
	}
	return uc.knowledgeProto(ctx, created), nil
}

func (uc *KnowledgeUsecase) GetKnowledge(ctx context.Context, req *v1.GetKnowledgeRequest) (*v1.Knowledge, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return uc.knowledgeProto(ctx, po), nil
}

func (uc *KnowledgeUsecase) UpdateKnowledge(ctx context.Context, req *v1.UpdateKnowledgeRequest) (*v1.Knowledge, error) {
	tenantID, _, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	po, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		if v := strings.TrimSpace(req.GetName()); v != "" {
			po.Name = v
		} else {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.Type != nil {
		if !setKnowledgeType(po, req.GetType()) {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.Status != nil {
		if !setKnowledgeStatus(po, req.GetStatus()) {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.IconUri != nil {
		po.IconURI = strings.TrimSpace(req.GetIconUri())
	}
	reindex := false
	if req.ProcessingConfig != nil {
		processingConfig, err := knowledgeProcessingConfigToMap(req.GetProcessingConfig())
		if err != nil {
			return nil, err
		}
		po.ProcessingConfig = processingConfig
		reindex = true
	}
	if req.ModelBindings != nil {
		modelBindings, err := knowledgeModelBindingsToMap(req.GetModelBindings())
		if err != nil {
			return nil, err
		}
		po.ModelBindings = modelBindings
		reindex = true
	}
	if req.GetReplaceMetadataSchema() {
		metadataSchema, err := metadataFieldsToMaps(req.GetMetadataSchema())
		if err != nil {
			return nil, err
		}
		po.MetadataSchema = metadataSchema
		reindex = true
	}
	if err := uc.validateKnowledgeModelBindings(ctx, tenantID, string(po.Type), po.ProcessingConfig, po.ModelBindings); err != nil {
		return nil, err
	}
	updated, err := uc.repo.UpdateKnowledge(ctx, po)
	if err != nil {
		return nil, err
	}
	if reindex {
		uc.enqueue(ctx, KnowledgeIngestionPayload{
			Operation: KnowledgeIngestionIndexKnowledge, TenantID: updated.TenantID, KnowledgeID: updated.ID,
		})
	}
	return uc.knowledgeProto(ctx, updated), nil
}

func (uc *KnowledgeUsecase) ListKnowledges(ctx context.Context, req *v1.ListKnowledgesRequest) (*v1.ListKnowledgesResponse, error) {
	_, userID, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	var ownerID int64
	if req.GetMineOnly() {
		claims, _ := authn.FromContext(ctx)
		if claims.SubjectType != authn.SubjectUser || userID <= 0 || claims.TenantID <= 0 {
			return nil, authn.ErrUnauthorized
		}
		ownerID = userID
	}
	items, total, err := uc.repo.ListKnowledges(ctx, KnowledgeListQuery{
		OwnerID: ownerID, Page: int(req.GetPage()), PageSize: int(req.GetPageSize()), Filter: req.GetFilter(), OrderBy: req.GetOrderBy(),
		Keyword: req.GetKeyword(), Type: req.GetType(), Status: req.GetStatus(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Knowledge, 0, len(items))
	for _, item := range items {
		out = append(out, uc.knowledgeProto(ctx, item))
	}
	return &v1.ListKnowledgesResponse{Items: out, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) DeleteKnowledge(ctx context.Context, req *v1.DeleteKnowledgeRequest) (*v1.Knowledge, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	// 在软删数据库前收集名下所有条目的原始文件及衍生产物 key，删除 DB 后级联清理对象存储。
	storageKeys := uc.collectKnowledgeStorageKeys(ctx, po.ID)
	if err := uc.repo.DeleteKnowledge(ctx, po.ID); err != nil {
		return nil, err
	}
	uc.deleteStorageObjects(ctx, storageKeys, po.ID, 0)
	uc.enqueue(ctx, KnowledgeIngestionPayload{
		Operation: KnowledgeIngestionDeleteKnowledge, TenantID: po.TenantID, KnowledgeID: po.ID,
	})
	return uc.knowledgeProto(ctx, po), nil
}

func (uc *KnowledgeUsecase) CreateKnowledgeItem(ctx context.Context, req *v1.CreateKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	tenantID, userID, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	knowledgePO, err := uc.repo.FindByID(ctx, req.GetKnowledgeId())
	if err != nil {
		return nil, err
	}
	kind, title := strings.TrimSpace(req.GetKind()), strings.TrimSpace(req.GetTitle())
	po := &ent.KnowledgeItem{
		TenantID: tenantID, KnowledgeID: req.GetKnowledgeId(), Title: title,
		Content: req.GetContent(), Slug: strings.TrimSpace(req.GetSlug()), SortOrder: int(req.GetSortOrder()),
		SourceURI: strings.TrimSpace(req.GetSourceUri()), MimeType: strings.TrimSpace(req.GetMimeType()),
		SourceRefs: structsToMaps(req.GetSourceRefs()),
		Status:     KnowledgeItemStatusPending, CreatorID: userID,
	}
	if !setKnowledgeItemKind(po, kind) || title == "" {
		return nil, biz.ErrInvalidInput
	}
	customMetadata := pbStructMap(req.GetCustomMetadata())
	if err := validateCustomMetadata(knowledgePO.MetadataSchema, customMetadata); err != nil {
		return nil, err
	}
	if err := uc.validateItemParent(ctx, req.GetKnowledgeId(), 0, req.ParentId); err != nil {
		return nil, err
	}
	po.CustomMetadata = customMetadata
	if req.ParentId != nil {
		po.ParentID = req.ParentId
	}
	if po.Content != "" {
		po.ContentHash = hashBytes([]byte(po.Content))
	}
	created, err := uc.repo.CreateItem(ctx, po)
	if err != nil {
		return nil, err
	}
	uc.enqueueItem(ctx, created)
	return uc.itemProto(ctx, created), nil
}

func (uc *KnowledgeUsecase) GetKnowledgeItem(ctx context.Context, req *v1.GetKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindItemByID(ctx, req.GetKnowledgeId(), req.GetItemId())
	if err != nil {
		return nil, err
	}
	return uc.itemProto(ctx, po), nil
}

func (uc *KnowledgeUsecase) UpdateKnowledgeItem(ctx context.Context, req *v1.UpdateKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindItemByID(ctx, req.GetKnowledgeId(), req.GetItemId())
	if err != nil {
		return nil, err
	}
	knowledgePO, err := uc.repo.FindByID(ctx, req.GetKnowledgeId())
	if err != nil {
		return nil, err
	}
	if req.GetClearParent() {
		po.ParentID = nil
	} else if req.ParentId != nil {
		if err := uc.validateItemParent(ctx, req.GetKnowledgeId(), po.ID, req.ParentId); err != nil {
			return nil, err
		}
		po.ParentID = req.ParentId
	}
	if req.Title != nil {
		if v := strings.TrimSpace(req.GetTitle()); v != "" {
			po.Title = v
		} else {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.Content != nil {
		po.Content = req.GetContent()
		po.ContentHash = hashBytes([]byte(po.Content))
	}
	if req.Slug != nil {
		po.Slug = strings.TrimSpace(req.GetSlug())
	}
	if req.SortOrder != nil {
		po.SortOrder = int(req.GetSortOrder())
	}
	if req.SourceUri != nil {
		po.SourceURI = strings.TrimSpace(req.GetSourceUri())
	}
	if req.CustomMetadata != nil {
		customMetadata := req.CustomMetadata.AsMap()
		if err := validateCustomMetadata(knowledgePO.MetadataSchema, customMetadata); err != nil {
			return nil, err
		}
		po.CustomMetadata = customMetadata
	}
	if req.GetReplaceSourceRefs() {
		po.SourceRefs = structsToMaps(req.GetSourceRefs())
	}
	if req.Status != nil {
		if !setKnowledgeItemStatus(po, req.GetStatus()) {
			return nil, biz.ErrInvalidInput
		}
	}
	updated, err := uc.repo.UpdateItem(ctx, po)
	if err != nil {
		return nil, err
	}
	if string(updated.Status) == KnowledgeItemStatusDisabled {
		uc.enqueue(ctx, KnowledgeIngestionPayload{
			Operation: KnowledgeIngestionDeleteItem, TenantID: updated.TenantID,
			KnowledgeID: updated.KnowledgeID, ItemID: updated.ID,
		})
	} else {
		uc.enqueueItem(ctx, updated)
	}
	return uc.itemProto(ctx, updated), nil
}

func (uc *KnowledgeUsecase) ListKnowledgeItems(ctx context.Context, req *v1.ListKnowledgeItemsRequest) (*v1.ListKnowledgeItemsResponse, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListItems(ctx, KnowledgeItemListQuery{
		KnowledgeID: req.GetKnowledgeId(), Page: int(req.GetPage()), PageSize: int(req.GetPageSize()),
		Filter: req.GetFilter(), OrderBy: req.GetOrderBy(), Keyword: req.GetKeyword(), Kind: req.GetKind(), Status: req.GetStatus(),
		ParentID: req.ParentId, RootOnly: req.GetRootOnly(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*v1.KnowledgeItem, 0, len(items))
	for _, item := range items {
		out = append(out, uc.itemProto(ctx, item))
	}
	return &v1.ListKnowledgeItemsResponse{Items: out, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) DeleteKnowledgeItem(ctx context.Context, req *v1.DeleteKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindItemByID(ctx, req.GetKnowledgeId(), req.GetItemId())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteItem(ctx, req.GetKnowledgeId(), req.GetItemId()); err != nil {
		return nil, err
	}
	uc.deleteStorageObjects(ctx, collectItemStorageKeys(po), po.KnowledgeID, po.ID)
	uc.enqueue(ctx, KnowledgeIngestionPayload{
		Operation: KnowledgeIngestionDeleteItem, TenantID: po.TenantID,
		KnowledgeID: po.KnowledgeID, ItemID: po.ID,
	})
	return uc.itemProto(ctx, po), nil
}

func (uc *KnowledgeUsecase) collectKnowledgeStorageKeys(ctx context.Context, knowledgeID int64) []string {
	if uc.s3Uploader == nil {
		return nil
	}
	const pageSize = 200
	seen := make(map[string]struct{})
	keys := make([]string, 0)
	for page := 1; ; page++ {
		items, _, err := uc.repo.ListItems(ctx, KnowledgeItemListQuery{
			KnowledgeID: knowledgeID, Page: page, PageSize: pageSize,
		})
		if err != nil {
			if uc.log != nil {
				uc.log.Warn("list knowledge items before delete storage cleanup", "knowledge_id", knowledgeID, "page", page, "err", err)
			}
			break
		}
		for _, item := range items {
			for _, key := range collectItemStorageKeys(item) {
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				keys = append(keys, key)
			}
		}
		if len(items) < pageSize {
			break
		}
	}
	return keys
}

func collectItemStorageKeys(po *ent.KnowledgeItem) []string {
	if po == nil {
		return nil
	}
	seen := make(map[string]struct{})
	keys := make([]string, 0, len(po.Artifacts)+1)
	add := func(raw string) {
		key := strings.TrimSpace(raw)
		if key == "" {
			return
		}
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	add(po.ObjectKey)
	for _, artifact := range po.Artifacts {
		add(knowledgeStringValue(artifact["object_key"]))
	}
	return keys
}

func (uc *KnowledgeUsecase) deleteStorageObjects(ctx context.Context, keys []string, knowledgeID, itemID int64) {
	if uc.s3Uploader == nil || len(keys) == 0 {
		return
	}
	for _, key := range keys {
		if err := uc.s3Uploader.DeleteObject(ctx, key); err != nil && uc.log != nil {
			uc.log.Warn("delete knowledge storage object failed",
				"knowledge_id", knowledgeID, "item_id", itemID, "object_key", key, "err", err)
		}
	}
}

func (uc *KnowledgeUsecase) UploadKnowledgeItem(ctx context.Context, req *v1.UploadKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	tenantID, userID, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	knowledgePO, err := uc.repo.FindByID(ctx, req.GetKnowledgeId())
	if err != nil {
		return nil, err
	}
	kind, title := strings.TrimSpace(req.GetKind()), strings.TrimSpace(req.GetTitle())
	po := &ent.KnowledgeItem{
		TenantID: tenantID, KnowledgeID: req.GetKnowledgeId(), Title: title,
		MimeType: strings.TrimSpace(req.GetMimeType()), SizeBytes: int64(len(req.GetContent())), ContentHash: hashBytes(req.GetContent()),
		Status: KnowledgeItemStatusPending, CreatorID: userID,
	}
	if !setKnowledgeItemKind(po, kind) || title == "" || len(req.GetContent()) == 0 {
		return nil, biz.ErrInvalidInput
	}
	if maxBytes := knowledgeMaxUploadBytes(); int64(len(req.GetContent())) > maxBytes {
		return nil, knowledgeInvalid("上传文件大小不能超过 %d 字节", maxBytes)
	}
	customMetadata := pbStructMap(req.GetCustomMetadata())
	if err := validateCustomMetadata(knowledgePO.MetadataSchema, customMetadata); err != nil {
		return nil, err
	}
	po.CustomMetadata = customMetadata
	created, err := uc.repo.CreateItem(ctx, po)
	if err != nil {
		return nil, err
	}
	key := uc.s3Uploader.GenerateObjectKey(tenantID, created.KnowledgeID, created.ID, created.Title)
	storedKey, err := uc.s3Uploader.PutObject(ctx, key, bytes.NewReader(req.GetContent()), created.MimeType)
	if err != nil {
		created.Status = KnowledgeItemStatusFailed
		created.FailReason = err.Error()
		if _, updateErr := uc.repo.UpdateItem(ctx, created); updateErr != nil {
			return nil, fmt.Errorf("upload knowledge source: %v; persist failed status: %w", err, updateErr)
		}
		return nil, err
	}
	if storedKey == "" {
		storedKey = key
	}
	created.ObjectKey, created.SourceURI = storedKey, "s3://"+storedKey
	created, err = uc.repo.UpdateItem(ctx, created)
	if err != nil {
		return nil, err
	}
	uc.enqueueItem(ctx, created)
	return uc.itemProto(ctx, created), nil
}

func (uc *KnowledgeUsecase) enqueueItem(ctx context.Context, item *ent.KnowledgeItem) {
	if uc.dispatcher == nil {
		return
	}
	runID, err := uc.dispatcher.EnqueueKnowledgeIngestion(ctx, KnowledgeIngestionPayload{
		Operation: KnowledgeIngestionIndexItem,
		TenantID:  item.TenantID, KnowledgeID: item.KnowledgeID, ItemID: item.ID,
		Kind: string(item.Kind), ObjectKey: item.ObjectKey, MimeType: item.MimeType,
	})
	if err != nil {
		item.Status, item.FailReason = KnowledgeItemStatusFailed, err.Error()
		if _, updateErr := uc.repo.UpdateItem(ctx, item); updateErr != nil {
			if uc.log != nil {
				uc.log.Error("persist knowledge ingestion failure", "item_id", item.ID, "err", updateErr)
			}
		}
		if uc.log != nil {
			uc.log.Error("enqueue knowledge ingestion", "item_id", item.ID, "err", err)
		}
		return
	}
	item.HatchetRunID = runID
	if _, err := uc.repo.UpdateItem(ctx, item); err != nil && uc.log != nil {
		uc.log.Error("persist knowledge ingestion run", "item_id", item.ID, "run_id", runID, "err", err)
	}
}

func (uc *KnowledgeUsecase) enqueue(ctx context.Context, payload KnowledgeIngestionPayload) {
	if uc.dispatcher == nil {
		return
	}
	if _, err := uc.dispatcher.EnqueueKnowledgeIngestion(ctx, payload); err != nil {
		uc.log.Error("enqueue knowledge ingestion", "operation", payload.Operation, "knowledge_id", payload.KnowledgeID,
			"item_id", payload.ItemID, "chunk_id", payload.ChunkID, "err", err)
	}
}

func (uc *KnowledgeUsecase) CreateKnowledgeChunk(ctx context.Context, req *v1.CreateKnowledgeChunkRequest) (*v1.Chunk, error) {
	tenantID, userID, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = uc.repo.FindItemByID(ctx, req.GetKnowledgeId(), req.GetItemId()); err != nil {
		return nil, err
	}
	kind := strings.TrimSpace(req.GetKind())
	if kind == "" {
		kind = "text"
	}
	enabled := true
	if req.Enabled != nil {
		enabled = req.GetEnabled()
	}
	po := &ent.Chunk{
		TenantID: tenantID, KnowledgeID: req.GetKnowledgeId(), ItemID: req.GetItemId(),
		Sequence: int(req.GetSequence()), Content: req.GetContent(), EmbeddingContent: req.GetEmbeddingContent(),
		TokenCount: int(req.GetTokenCount()), ContentHash: hashBytes([]byte(req.GetContent())),
		Locator: pbStructMap(req.GetLocator()), Metadata: pbStructMap(req.GetMetadata()), Artifacts: structsToMaps(req.GetArtifacts()),
		Enabled: enabled, Status: ChunkStatusPending, CreatorID: userID,
	}
	if !setChunkKind(po, kind) || strings.TrimSpace(req.GetContent()) == "" {
		return nil, biz.ErrInvalidInput
	}
	if err := uc.validateChunkParent(ctx, req.GetKnowledgeId(), req.GetItemId(), 0, req.ParentId); err != nil {
		return nil, err
	}
	if req.ParentId != nil {
		po.ParentID = req.ParentId
	}
	created, err := uc.repo.CreateChunk(ctx, po)
	if err != nil {
		return nil, err
	}
	uc.enqueue(ctx, KnowledgeIngestionPayload{
		Operation: KnowledgeIngestionIndexChunk, TenantID: created.TenantID, KnowledgeID: created.KnowledgeID,
		ItemID: created.ItemID, ChunkID: created.ID,
	})
	return chunkProto(created), nil
}

func (uc *KnowledgeUsecase) GetKnowledgeChunk(ctx context.Context, req *v1.GetKnowledgeChunkRequest) (*v1.Chunk, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindChunkByID(ctx, req.GetKnowledgeId(), req.GetChunkId())
	if err != nil {
		return nil, err
	}
	return chunkProto(po), nil
}

func (uc *KnowledgeUsecase) UpdateKnowledgeChunk(ctx context.Context, req *v1.UpdateKnowledgeChunkRequest) (*v1.Chunk, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindChunkByID(ctx, req.GetKnowledgeId(), req.GetChunkId())
	if err != nil {
		return nil, err
	}
	if req.GetClearParent() {
		po.ParentID = nil
	} else if req.ParentId != nil {
		if err := uc.validateChunkParent(ctx, req.GetKnowledgeId(), po.ItemID, po.ID, req.ParentId); err != nil {
			return nil, err
		}
		po.ParentID = req.ParentId
	}
	if req.Kind != nil {
		if !setChunkKind(po, req.GetKind()) {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.Sequence != nil {
		po.Sequence = int(req.GetSequence())
	}
	if req.Content != nil {
		po.Content = req.GetContent()
		po.ContentHash = hashBytes([]byte(po.Content))
	}
	if req.EmbeddingContent != nil {
		po.EmbeddingContent = req.GetEmbeddingContent()
	}
	if req.TokenCount != nil {
		po.TokenCount = int(req.GetTokenCount())
	}
	if req.Locator != nil {
		po.Locator = req.Locator.AsMap()
	}
	if req.Metadata != nil {
		po.Metadata = req.Metadata.AsMap()
	}
	if req.GetReplaceArtifacts() {
		po.Artifacts = structsToMaps(req.GetArtifacts())
	}
	if req.Enabled != nil {
		po.Enabled = req.GetEnabled()
	}
	if req.Status != nil {
		if !setChunkStatus(po, req.GetStatus()) {
			return nil, biz.ErrInvalidInput
		}
	}
	if req.FailReason != nil {
		po.FailReason = req.GetFailReason()
	}
	updated, err := uc.repo.UpdateChunk(ctx, po)
	if err != nil {
		return nil, err
	}
	operation := KnowledgeIngestionIndexChunk
	if !updated.Enabled {
		operation = KnowledgeIngestionDeleteChunk
	}
	uc.enqueue(ctx, KnowledgeIngestionPayload{
		Operation: operation, TenantID: updated.TenantID, KnowledgeID: updated.KnowledgeID,
		ItemID: updated.ItemID, ChunkID: updated.ID,
	})
	return chunkProto(updated), nil
}

func (uc *KnowledgeUsecase) ListKnowledgeChunks(ctx context.Context, req *v1.ListKnowledgeChunksRequest) (*v1.ListKnowledgeChunksResponse, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListChunks(ctx, KnowledgeChunkListQuery{
		KnowledgeID: req.GetKnowledgeId(), ItemID: req.GetItemId(), Page: int(req.GetPage()), PageSize: int(req.GetPageSize()),
		OrderBy: req.GetOrderBy(), ParentID: req.ParentId, RootOnly: req.GetRootOnly(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Chunk, 0, len(items))
	for _, item := range items {
		out = append(out, chunkProto(item))
	}
	return &v1.ListKnowledgeChunksResponse{Items: out, Total: int32(total)}, nil
}

func (uc *KnowledgeUsecase) DeleteKnowledgeChunk(ctx context.Context, req *v1.DeleteKnowledgeChunkRequest) (*v1.Chunk, error) {
	if _, _, err := requireKnowledgeClaims(ctx); err != nil {
		return nil, err
	}
	po, err := uc.repo.FindChunkByID(ctx, req.GetKnowledgeId(), req.GetChunkId())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteChunk(ctx, req.GetKnowledgeId(), req.GetChunkId()); err != nil {
		return nil, err
	}
	uc.enqueue(ctx, KnowledgeIngestionPayload{
		Operation: KnowledgeIngestionDeleteChunk, TenantID: po.TenantID, KnowledgeID: po.KnowledgeID,
		ItemID: po.ItemID, ChunkID: po.ID,
	})
	return chunkProto(po), nil
}

func (uc *KnowledgeUsecase) validateItemParent(ctx context.Context, knowledgeID, itemID int64, parentID *int64) error {
	if parentID == nil || *parentID == 0 {
		return nil
	}
	currentID := *parentID
	visited := map[int64]struct{}{}
	for currentID > 0 {
		if currentID == itemID {
			return knowledgeInvalid("知识条目父级会形成循环")
		}
		if _, exists := visited[currentID]; exists {
			return knowledgeInvalid("知识条目父级链中存在循环")
		}
		visited[currentID] = struct{}{}
		parent, err := uc.repo.FindItemByID(ctx, knowledgeID, currentID)
		if err != nil {
			return err
		}
		if parent.ParentID == nil {
			return nil
		}
		currentID = *parent.ParentID
	}
	return nil
}

func (uc *KnowledgeUsecase) validateChunkParent(ctx context.Context, knowledgeID, itemID, chunkID int64, parentID *int64) error {
	if parentID == nil || *parentID == 0 {
		return nil
	}
	currentID := *parentID
	visited := map[int64]struct{}{}
	for currentID > 0 {
		if currentID == chunkID {
			return knowledgeInvalid("分块父级会形成循环")
		}
		if _, exists := visited[currentID]; exists {
			return knowledgeInvalid("分块父级链中存在循环")
		}
		visited[currentID] = struct{}{}
		parent, err := uc.repo.FindChunkByID(ctx, knowledgeID, currentID)
		if err != nil {
			return err
		}
		if parent.ItemID != itemID {
			return knowledgeInvalid("分块父级必须属于同一知识条目")
		}
		if parent.ParentID == nil {
			return nil
		}
		currentID = *parent.ParentID
	}
	return nil
}

func knowledgeProcessingConfigToMap(value *v1.KnowledgeProcessingConfig) (map[string]any, error) {
	if value == nil {
		value = &v1.KnowledgeProcessingConfig{ParentChild: true, ChunkSize: 800, ChunkOverlap: 120, ParentChunkSize: 2400}
	}
	chunkSize := value.GetChunkSize()
	if chunkSize == 0 {
		chunkSize = 800
	}
	overlap := value.GetChunkOverlap()
	parentSize := value.GetParentChunkSize()
	if parentSize == 0 {
		parentSize = 2400
	}
	if chunkSize < 100 || chunkSize > 8000 {
		return nil, knowledgeInvalid("processing_config.chunk_size 必须在 100 到 8000 之间")
	}
	if overlap < 0 || overlap > chunkSize/2 {
		return nil, knowledgeInvalid("processing_config.chunk_overlap 必须在 0 到 chunk_size 一半之间")
	}
	if value.GetParentChild() && (parentSize <= chunkSize || parentSize > 16000) {
		return nil, knowledgeInvalid("processing_config.parent_chunk_size 必须大于 chunk_size 且不超过 16000")
	}
	result := map[string]any{
		"parent_child":      value.GetParentChild(),
		"chunk_size":        chunkSize,
		"chunk_overlap":     overlap,
		"parent_chunk_size": parentSize,
	}
	if value.GetGraph() != nil {
		graph, err := knowledgeGraphConfigToMap(value.GetGraph())
		if err != nil {
			return nil, err
		}
		result["graph"] = graph
	}
	if value.GetMedia() != nil {
		media, err := knowledgeMediaProcessingConfigToMap(value.GetMedia())
		if err != nil {
			return nil, err
		}
		result["media"] = media
	}
	return result, nil
}

func knowledgeProcessingConfigFromMap(value map[string]any) *v1.KnowledgeProcessingConfig {
	result := &v1.KnowledgeProcessingConfig{
		ParentChild:     boolValue(value["parent_child"]),
		ChunkSize:       int32(numberValue(value["chunk_size"], 800)),
		ChunkOverlap:    int32(numberValue(value["chunk_overlap"], 120)),
		ParentChunkSize: int32(numberValue(value["parent_chunk_size"], 2400)),
	}
	if graph, ok := value["graph"].(map[string]any); ok {
		result.Graph = knowledgeGraphConfigFromMap(graph)
	}
	if media, ok := value["media"].(map[string]any); ok {
		result.Media = knowledgeMediaProcessingConfigFromMap(media)
	}
	return result
}

func knowledgeMediaProcessingConfigToMap(value *v1.KnowledgeMediaProcessingConfig) (map[string]any, error) {
	if value == nil {
		return map[string]any{}, nil
	}
	maxShard := value.GetMaxShardDurationMs()
	overlap := value.GetShardOverlapMs()
	if maxShard != 0 && (maxShard < 10_000 || maxShard > 3_600_000) {
		return nil, knowledgeInvalid("processing_config.media.max_shard_duration_ms 必须为 0 或在 10000 到 3600000 之间")
	}
	if overlap < 0 || (maxShard == 0 && overlap != 0) || (maxShard > 0 && overlap >= maxShard) || overlap > 60_000 {
		return nil, knowledgeInvalid("processing_config.media.shard_overlap_ms 无效")
	}
	threshold := value.GetSceneThreshold()
	if threshold == 0 {
		threshold = .3
	}
	if threshold <= 0 || threshold > 1 {
		return nil, knowledgeInvalid("processing_config.media.scene_threshold 必须大于 0 且不超过 1")
	}
	keyframes := value.GetMaxKeyframesPerScene()
	if keyframes == 0 {
		keyframes = 1
	}
	if keyframes < 1 || keyframes > 5 {
		return nil, knowledgeInvalid("processing_config.media.max_keyframes_per_scene 必须在 1 到 5 之间")
	}
	window := value.GetRetrievalWindowMs()
	if window == 0 {
		window = 30_000
	}
	if window < 1_000 || window > 600_000 {
		return nil, knowledgeInvalid("processing_config.media.retrieval_window_ms 必须在 1000 到 600000 之间")
	}
	language := strings.TrimSpace(value.GetLanguage())
	if len(language) > 32 {
		return nil, knowledgeInvalid("processing_config.media.language 过长")
	}
	if !value.GetEnabled() && (value.GetVisionCaption() || value.GetAudioEvents() || value.GetMultimodalIndex()) {
		return nil, knowledgeInvalid("启用 processing_config.media 增强功能前必须启用媒体摄取")
	}
	if value.GetVisionCaption() && !value.GetSceneDetection() {
		return nil, knowledgeInvalid("processing_config.media.vision_caption 需要启用 scene_detection")
	}
	return map[string]any{
		"enabled": value.GetEnabled(), "language": language, "diarization": value.GetDiarization(),
		"max_shard_duration_ms": maxShard, "shard_overlap_ms": overlap,
		"scene_detection": value.GetSceneDetection(), "scene_threshold": threshold,
		"max_keyframes_per_scene": keyframes, "vision_caption": value.GetVisionCaption(),
		"audio_events": value.GetAudioEvents(), "multimodal_index": value.GetMultimodalIndex(),
		"retrieval_window_ms": window,
	}, nil
}

func knowledgeMediaProcessingConfigFromMap(value map[string]any) *v1.KnowledgeMediaProcessingConfig {
	return &v1.KnowledgeMediaProcessingConfig{
		Enabled: boolValue(value["enabled"]), Language: knowledgeStringValue(value["language"]),
		Diarization:        boolValue(value["diarization"]),
		MaxShardDurationMs: knowledgeNumberInt64(value["max_shard_duration_ms"]),
		ShardOverlapMs:     knowledgeNumberInt64(value["shard_overlap_ms"]),
		SceneDetection:     boolValue(value["scene_detection"]), SceneThreshold: knowledgeFloatValue(value["scene_threshold"]),
		MaxKeyframesPerScene: int32(numberValue(value["max_keyframes_per_scene"], 1)),
		VisionCaption:        valueBool(value["vision_caption"]), AudioEvents: valueBool(value["audio_events"]),
		MultimodalIndex:   valueBool(value["multimodal_index"]),
		RetrievalWindowMs: knowledgeNumberInt64WithFallback(value["retrieval_window_ms"], 30_000),
	}
}

func valueBool(value any) bool { return boolValue(value) }

func knowledgeNumberInt64(value any) int64 {
	return int64(numberValue(value, 0))
}

func knowledgeNumberInt64WithFallback(value any, fallback int64) int64 {
	if value == nil {
		return fallback
	}
	return knowledgeNumberInt64(value)
}

func knowledgeGraphConfigToMap(value *v1.KnowledgeGraphConfig) (map[string]any, error) {
	if value == nil {
		return map[string]any{}, nil
	}
	entityTypes := make([]map[string]any, 0, len(value.GetEntityTypes()))
	entityKeys := make(map[string]struct{}, len(value.GetEntityTypes()))
	for i, entity := range value.GetEntityTypes() {
		if entity == nil {
			return nil, knowledgeInvalid("processing_config.graph.entity_types[%d] 不能为空", i)
		}
		key, name := strings.TrimSpace(entity.GetKey()), strings.TrimSpace(entity.GetName())
		if !metadataKeyPattern.MatchString(key) {
			return nil, knowledgeInvalid("processing_config.graph.entity_types[%d].key 无效", i)
		}
		if name == "" {
			return nil, knowledgeInvalid("processing_config.graph.entity_types[%d].name 不能为空", i)
		}
		if _, exists := entityKeys[key]; exists {
			return nil, knowledgeInvalid("processing_config.graph.entity_types 包含重复的 key %q", key)
		}
		entityKeys[key] = struct{}{}
		properties, err := knowledgeGraphPropertiesToMaps(entity.GetProperties(), fmt.Sprintf("processing_config.graph.entity_types[%d].properties", i))
		if err != nil {
			return nil, err
		}
		entityTypes = append(entityTypes, map[string]any{
			"key": key, "name": name, "description": strings.TrimSpace(entity.GetDescription()), "properties": properties,
		})
	}

	relationTypes := make([]map[string]any, 0, len(value.GetRelationTypes()))
	relationKeys := make(map[string]struct{}, len(value.GetRelationTypes()))
	for i, relation := range value.GetRelationTypes() {
		if relation == nil {
			return nil, knowledgeInvalid("processing_config.graph.relation_types[%d] 不能为空", i)
		}
		key, name := strings.TrimSpace(relation.GetKey()), strings.TrimSpace(relation.GetName())
		if !metadataKeyPattern.MatchString(key) {
			return nil, knowledgeInvalid("processing_config.graph.relation_types[%d].key 无效", i)
		}
		if name == "" {
			return nil, knowledgeInvalid("processing_config.graph.relation_types[%d].name 不能为空", i)
		}
		if _, exists := relationKeys[key]; exists {
			return nil, knowledgeInvalid("processing_config.graph.relation_types 包含重复的 key %q", key)
		}
		relationKeys[key] = struct{}{}
		if len(relation.GetSourceEntityTypes()) == 0 || len(relation.GetTargetEntityTypes()) == 0 {
			return nil, knowledgeInvalid("processing_config.graph.relation_types[%d] 需要 source_entity_types 和 target_entity_types", i)
		}
		for _, endpoint := range append(append([]string{}, relation.GetSourceEntityTypes()...), relation.GetTargetEntityTypes()...) {
			if _, exists := entityKeys[strings.TrimSpace(endpoint)]; !exists {
				return nil, knowledgeInvalid("processing_config.graph.relation_types[%d] 引用了未知的实体类型 %q", i, endpoint)
			}
		}
		if relation.GetPriorWeight() < 0 || relation.GetPriorWeight() > 10 {
			return nil, knowledgeInvalid("processing_config.graph.relation_types[%d].prior_weight 必须在 0 到 10 之间", i)
		}
		properties, err := knowledgeGraphPropertiesToMaps(relation.GetProperties(), fmt.Sprintf("processing_config.graph.relation_types[%d].properties", i))
		if err != nil {
			return nil, err
		}
		relationTypes = append(relationTypes, map[string]any{
			"key": key, "name": name, "description": strings.TrimSpace(relation.GetDescription()),
			"source_entity_types": append([]string(nil), relation.GetSourceEntityTypes()...),
			"target_entity_types": append([]string(nil), relation.GetTargetEntityTypes()...),
			"directed":            relation.GetDirected(), "prior_weight": relation.GetPriorWeight(), "properties": properties,
		})
	}

	examples := make([]map[string]any, 0, len(value.GetExamples()))
	for i, example := range value.GetExamples() {
		if example == nil || strings.TrimSpace(example.GetText()) == "" {
			return nil, knowledgeInvalid("processing_config.graph.examples[%d].text 不能为空", i)
		}
		examples = append(examples, map[string]any{
			"text": strings.TrimSpace(example.GetText()), "entities": structsToMaps(example.GetEntities()), "relations": structsToMaps(example.GetRelations()),
		})
	}
	return map[string]any{
		"enabled": value.GetEnabled(), "entity_types": entityTypes, "relation_types": relationTypes,
		"instructions": strings.TrimSpace(value.GetInstructions()), "examples": examples,
	}, nil
}

func knowledgeGraphPropertiesToMaps(values []*v1.KnowledgeGraphPropertySchema, path string) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for i, property := range values {
		if property == nil {
			return nil, knowledgeInvalid("%s[%d] 不能为空", path, i)
		}
		key, name := strings.TrimSpace(property.GetKey()), strings.TrimSpace(property.GetName())
		if !metadataKeyPattern.MatchString(key) {
			return nil, knowledgeInvalid("%s[%d].key 无效", path, i)
		}
		if name == "" {
			return nil, knowledgeInvalid("%s[%d].name 不能为空", path, i)
		}
		if property.GetType() == v1.KnowledgeGraphPropertyType_KNOWLEDGE_GRAPH_PROPERTY_TYPE_UNSPECIFIED {
			return nil, knowledgeInvalid("%s[%d].type 不能为空", path, i)
		}
		if _, exists := seen[key]; exists {
			return nil, knowledgeInvalid("%s 包含重复的 key %q", path, key)
		}
		seen[key] = struct{}{}
		out = append(out, map[string]any{
			"key": key, "name": name, "type": int32(property.GetType()), "required": property.GetRequired(),
			"multiple": property.GetMultiple(), "enum_values": append([]string(nil), property.GetEnumValues()...),
			"description": strings.TrimSpace(property.GetDescription()),
		})
	}
	return out, nil
}

func knowledgeGraphConfigFromMap(value map[string]any) *v1.KnowledgeGraphConfig {
	result := &v1.KnowledgeGraphConfig{
		Enabled: boolValue(value["enabled"]), Instructions: knowledgeStringValue(value["instructions"]),
	}
	for _, raw := range knowledgeMapSlice(value["entity_types"]) {
		result.EntityTypes = append(result.EntityTypes, &v1.KnowledgeGraphEntitySchema{
			Key: knowledgeStringValue(raw["key"]), Name: knowledgeStringValue(raw["name"]), Description: knowledgeStringValue(raw["description"]),
			Properties: knowledgeGraphPropertiesFromMaps(knowledgeMapSlice(raw["properties"])),
		})
	}
	for _, raw := range knowledgeMapSlice(value["relation_types"]) {
		result.RelationTypes = append(result.RelationTypes, &v1.KnowledgeGraphRelationSchema{
			Key: knowledgeStringValue(raw["key"]), Name: knowledgeStringValue(raw["name"]), Description: knowledgeStringValue(raw["description"]),
			SourceEntityTypes: knowledgeStringSlice(raw["source_entity_types"]), TargetEntityTypes: knowledgeStringSlice(raw["target_entity_types"]),
			Directed: boolValue(raw["directed"]), PriorWeight: knowledgeFloatValue(raw["prior_weight"]),
			Properties: knowledgeGraphPropertiesFromMaps(knowledgeMapSlice(raw["properties"])),
		})
	}
	for _, raw := range knowledgeMapSlice(value["examples"]) {
		result.Examples = append(result.Examples, &v1.KnowledgeGraphExtractionExample{
			Text: knowledgeStringValue(raw["text"]), Entities: mapsToStructs(knowledgeMapSlice(raw["entities"])), Relations: mapsToStructs(knowledgeMapSlice(raw["relations"])),
		})
	}
	return result
}

func knowledgeGraphPropertiesFromMaps(values []map[string]any) []*v1.KnowledgeGraphPropertySchema {
	out := make([]*v1.KnowledgeGraphPropertySchema, 0, len(values))
	for _, raw := range values {
		out = append(out, &v1.KnowledgeGraphPropertySchema{
			Key: knowledgeStringValue(raw["key"]), Name: knowledgeStringValue(raw["name"]),
			Type: v1.KnowledgeGraphPropertyType(numberValue(raw["type"], 0)), Required: boolValue(raw["required"]), Multiple: boolValue(raw["multiple"]),
			EnumValues: knowledgeStringSlice(raw["enum_values"]), Description: knowledgeStringValue(raw["description"]),
		})
	}
	return out
}

func knowledgeMapSlice(value any) []map[string]any {
	switch items := value.(type) {
	case []map[string]any:
		return items
	case []any:
		out := make([]map[string]any, 0, len(items))
		for _, item := range items {
			if mapped, ok := item.(map[string]any); ok {
				out = append(out, mapped)
			}
		}
		return out
	default:
		return nil
	}
}

func knowledgeStringSlice(value any) []string {
	switch items := value.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func knowledgeFloatValue(value any) float64 {
	switch number := value.(type) {
	case float64:
		return number
	case float32:
		return float64(number)
	case int:
		return float64(number)
	case int32:
		return float64(number)
	case int64:
		return float64(number)
	default:
		return 0
	}
}

func knowledgeModelBindingsToMap(value *v1.KnowledgeModelBindings) (map[string]any, error) {
	if value == nil {
		return map[string]any{}, nil
	}
	bindings := map[string]any{}
	for key, modelRef := range map[string]string{
		"embedding": value.GetEmbedding(), "vision": value.GetVision(), "asr": value.GetAsr(),
		"ocr": value.GetOcr(), "graph_extract": value.GetGraphExtract(),
		"document_parse": value.GetDocumentParse(), "audio_event": value.GetAudioEvent(),
		"multimodal_embedding": value.GetMultimodalEmbedding(),
	} {
		if normalized := strings.TrimSpace(modelRef); normalized != "" {
			if _, err := workflowruntime.ParseModelReference(normalized); err != nil {
				return nil, knowledgeInvalid("model_bindings.%s 必须引用当前租户的集成能力", key)
			}
			bindings[key] = normalized
		}
	}
	return bindings, nil
}

type knowledgeBindingRule struct {
	category       string
	capabilityType string
	modality       string
	feature        string
}

var knowledgeBindingRules = map[string]knowledgeBindingRule{
	"embedding":            {category: integrationbiz.CapabilityCategoryModel, capabilityType: "embedding"},
	"vision":               {category: integrationbiz.CapabilityCategoryModel, capabilityType: "chat", modality: "image", feature: "vision"},
	"asr":                  {category: integrationbiz.CapabilityCategoryProcessor, capabilityType: "asr"},
	"ocr":                  {category: integrationbiz.CapabilityCategoryProcessor, capabilityType: "ocr"},
	"graph_extract":        {category: integrationbiz.CapabilityCategoryModel, capabilityType: "chat"},
	"document_parse":       {category: integrationbiz.CapabilityCategoryProcessor, capabilityType: "document_parse"},
	"audio_event":          {category: integrationbiz.CapabilityCategoryProcessor, capabilityType: "audio_event"},
	"multimodal_embedding": {category: integrationbiz.CapabilityCategoryModel, capabilityType: "embedding", modality: "text"},
}

var knowledgeBindingsByType = map[string]map[string]struct{}{
	"corpus": knowledgeBindingSet("embedding", "vision", "asr", "ocr", "graph_extract", "document_parse", "audio_event", "multimodal_embedding"),
	"faq":    knowledgeBindingSet("embedding", "graph_extract"),
	"wiki":   knowledgeBindingSet("embedding", "graph_extract"),
}

func knowledgeBindingSet(keys ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		result[key] = struct{}{}
	}
	return result
}

func (uc *KnowledgeUsecase) validateKnowledgeModelBindings(
	ctx context.Context,
	tenantID int64,
	knowledgeType string,
	processingConfig map[string]any,
	bindings map[string]any,
) error {
	allowed, ok := knowledgeBindingsByType[knowledgeType]
	if !ok {
		return knowledgeInvalid("类型无效")
	}
	if knowledgeStringValue(bindings["embedding"]) == "" {
		return knowledgeInvalid("model_bindings.embedding 不能为空")
	}
	graphEnabled := knowledgeGraphEnabled(processingConfig)
	graphBinding := knowledgeStringValue(bindings["graph_extract"])
	if graphEnabled && graphBinding == "" {
		return knowledgeInvalid("启用知识图谱时，model_bindings.graph_extract 不能为空")
	}
	if !graphEnabled && graphBinding != "" {
		return knowledgeInvalid("禁用知识图谱时，model_bindings.graph_extract 必须为空")
	}
	mediaConfig := knowledgeMapValue(processingConfig["media"])
	mediaEnabled := boolValue(mediaConfig["enabled"])
	if mediaEnabled && knowledgeStringValue(bindings["asr"]) == "" {
		return knowledgeInvalid("启用媒体摄取时，model_bindings.asr 不能为空")
	}
	if boolValue(mediaConfig["vision_caption"]) && knowledgeStringValue(bindings["vision"]) == "" {
		return knowledgeInvalid("启用媒体视觉描述时，model_bindings.vision 不能为空")
	}
	if boolValue(mediaConfig["audio_events"]) && knowledgeStringValue(bindings["audio_event"]) == "" {
		return knowledgeInvalid("启用媒体音频事件时，model_bindings.audio_event 不能为空")
	}
	if boolValue(mediaConfig["multimodal_index"]) && knowledgeStringValue(bindings["multimodal_embedding"]) == "" {
		return knowledgeInvalid("启用媒体多模态索引时，model_bindings.multimodal_embedding 不能为空")
	}
	if knowledgeType != "corpus" && mediaEnabled {
		return knowledgeInvalid("只有语料知识库支持 processing_config.media")
	}
	for key := range knowledgeBindingRules {
		raw := knowledgeStringValue(bindings[key])
		if raw == "" {
			continue
		}
		if _, supported := allowed[key]; !supported {
			return knowledgeInvalid("%s 类型的知识库不支持 model_bindings.%s", knowledgeType, key)
		}
		if err := uc.validateKnowledgeCapability(ctx, tenantID, key, raw, knowledgeBindingRules[key]); err != nil {
			return err
		}
		if key == "multimodal_embedding" {
			reference, _ := workflowruntime.ParseModelReference(raw)
			capability, capabilityErr := uc.capabilities.FindCapabilityByID(ctx, reference.CapabilityID)
			if capabilityErr != nil {
				return capabilityErr
			}
			if boolValue(mediaConfig["multimodal_index"]) &&
				(!containsKnowledgeCapabilityValue(capability.InputModalities, "text") ||
					!containsKnowledgeCapabilityValue(capability.InputModalities, "audio") ||
					!containsKnowledgeCapabilityValue(capability.InputModalities, "image")) {
				return knowledgeInvalid("model_bindings.multimodal_embedding 需要文本、音频和图像输入模态")
			}
		}
	}
	return nil
}

func (uc *KnowledgeUsecase) validateKnowledgeCapability(
	ctx context.Context,
	tenantID int64,
	field, raw string,
	rule knowledgeBindingRule,
) error {
	if uc.capabilities == nil {
		return errors.ServiceUnavailable("KNOWLEDGE_CAPABILITY_VALIDATION", "知识库能力验证未配置")
	}
	reference, err := workflowruntime.ParseModelReference(raw)
	if err != nil {
		return knowledgeInvalid("model_bindings.%s 必须引用当前租户的集成能力", field)
	}
	instance, err := uc.capabilities.FindByID(ctx, reference.IntegrationID)
	if err != nil {
		if err == integrationbiz.ErrIntegrationNotFound {
			return knowledgeInvalid("model_bindings.%s 引用的集成不存在", field)
		}
		return err
	}
	if instance.TenantID != tenantID {
		return knowledgeInvalid("model_bindings.%s 引用了其他租户的资源", field)
	}
	if string(instance.Status) != integrationbiz.IntegrationStatusActive || !integrationbiz.IntegrationHealthy(instance) {
		return knowledgeInvalid("model_bindings.%s 引用的集成尚未就绪", field)
	}
	capability, err := uc.capabilities.FindCapabilityByID(ctx, reference.CapabilityID)
	if err != nil {
		if err == integrationbiz.ErrIntegrationCapabilityNotFound {
			return knowledgeInvalid("model_bindings.%s 引用的能力不存在", field)
		}
		return err
	}
	if capability.TenantID != tenantID || capability.IntegrationID != instance.ID {
		return knowledgeInvalid("model_bindings.%s 引用的能力不属于所选集成", field)
	}
	if string(capability.Status) != integrationbiz.CapabilityStatusActive {
		return knowledgeInvalid("model_bindings.%s 引用的能力未启用", field)
	}
	if string(capability.Category) != rule.category || capability.CapabilityType != rule.capabilityType {
		return knowledgeInvalid("model_bindings.%s 需要已启用的 %s/%s 能力", field, rule.category, rule.capabilityType)
	}
	if rule.modality != "" && !containsKnowledgeCapabilityValue(capability.InputModalities, rule.modality) && !containsKnowledgeCapabilityValue(capability.Features, rule.feature) {
		return knowledgeInvalid("model_bindings.%s 引用的能力不支持 %s 输入", field, rule.modality)
	}
	return nil
}

func knowledgeGraphEnabled(config map[string]any) bool {
	graph, ok := config["graph"].(map[string]any)
	return ok && boolValue(graph["enabled"])
}

func containsKnowledgeCapabilityValue(values []string, expected string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), expected) {
			return true
		}
	}
	return false
}

func knowledgeModelBindingsFromMap(value map[string]any) *v1.KnowledgeModelBindings {
	return &v1.KnowledgeModelBindings{
		Embedding:           knowledgeStringValue(value["embedding"]),
		Vision:              knowledgeStringValue(value["vision"]),
		Asr:                 knowledgeStringValue(value["asr"]),
		Ocr:                 knowledgeStringValue(value["ocr"]),
		GraphExtract:        knowledgeStringValue(value["graph_extract"]),
		DocumentParse:       knowledgeStringValue(value["document_parse"]),
		AudioEvent:          knowledgeStringValue(value["audio_event"]),
		MultimodalEmbedding: knowledgeStringValue(value["multimodal_embedding"]),
	}
}

func knowledgeMapValue(value any) map[string]any {
	result, _ := value.(map[string]any)
	if result == nil {
		return map[string]any{}
	}
	return result
}

func numberValue(value any, fallback int) int {
	switch v := value.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return fallback
	}
}

func knowledgeStringValue(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func (uc *KnowledgeUsecase) knowledgeProto(ctx context.Context, po *ent.Knowledge) *v1.Knowledge {
	itemCount, err := uc.repo.CountItems(ctx, po.ID)
	if err != nil && uc.log != nil {
		uc.log.Error("count knowledge items", "knowledge_id", po.ID, "err", err)
	}
	chunkCount, err := uc.repo.CountChunks(ctx, po.ID)
	if err != nil && uc.log != nil {
		uc.log.Error("count knowledge chunks", "knowledge_id", po.ID, "err", err)
	}
	return &v1.Knowledge{
		Id: po.ID, TenantId: po.TenantID, Name: po.Name, Type: string(po.Type), Status: string(po.Status), IconUri: po.IconURI,
		ProcessingConfig: knowledgeProcessingConfigFromMap(po.ProcessingConfig), ModelBindings: knowledgeModelBindingsFromMap(po.ModelBindings),
		MetadataSchema: mapsToMetadataFields(po.MetadataSchema), OwnerId: po.OwnerID, CreatorId: po.CreatorID,
		ItemCount: int32(itemCount), ChunkCount: int32(chunkCount), CreatedAt: timestamppb.New(po.CreatedAt), UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
}

func (uc *KnowledgeUsecase) itemProto(ctx context.Context, po *ent.KnowledgeItem) *v1.KnowledgeItem {
	count, err := uc.repo.CountItemChunks(ctx, po.ID)
	if err != nil && uc.log != nil {
		uc.log.Error("count knowledge item chunks", "knowledge_id", po.KnowledgeID, "item_id", po.ID, "err", err)
	}
	out := &v1.KnowledgeItem{
		Id: po.ID, TenantId: po.TenantID, KnowledgeId: po.KnowledgeID, Kind: string(po.Kind), Title: po.Title, Content: po.Content,
		Slug: po.Slug, SortOrder: int32(po.SortOrder), SourceUri: po.SourceURI, ObjectKey: po.ObjectKey, MimeType: po.MimeType,
		SizeBytes: po.SizeBytes, ContentHash: po.ContentHash, MediaInfo: mapStruct(po.MediaInfo), Artifacts: mapsToStructs(po.Artifacts),
		CustomMetadata: mapStruct(po.CustomMetadata), SourceRefs: mapsToStructs(po.SourceRefs), Status: string(po.Status),
		HatchetRunId: po.HatchetRunID, FailReason: po.FailReason, CreatorId: po.CreatorID, ChunkCount: int32(count),
		CreatedAt: timestamppb.New(po.CreatedAt), UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.ParentID != nil {
		out.ParentId = po.ParentID
	}
	return out
}

func chunkProto(po *ent.Chunk) *v1.Chunk {
	out := &v1.Chunk{
		Id: po.ID, TenantId: po.TenantID, KnowledgeId: po.KnowledgeID, ItemId: po.ItemID, Kind: string(po.Kind),
		Sequence: int32(po.Sequence), Content: po.Content, EmbeddingContent: po.EmbeddingContent, TokenCount: int32(po.TokenCount),
		ContentHash: po.ContentHash, Locator: mapStruct(po.Locator), Metadata: mapStruct(po.Metadata), Artifacts: mapsToStructs(po.Artifacts),
		Enabled: po.Enabled, Status: string(po.Status), FailReason: po.FailReason, HitCount: po.HitCount, CreatorId: po.CreatorID,
		CreatedAt: timestamppb.New(po.CreatedAt), UpdatedAt: timestamppb.New(po.UpdatedAt),
	}
	if po.ParentID != nil {
		out.ParentId = po.ParentID
	}
	return out
}

func pbStructMap(value *structpb.Struct) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value.AsMap()
}

func mapStruct(value map[string]any) *structpb.Struct {
	out, _ := structpb.NewStruct(value)
	return out
}

func structsToMaps(values []*structpb.Struct) []map[string]any {
	out := make([]map[string]any, 0, len(values))
	for _, v := range values {
		if v != nil {
			out = append(out, v.AsMap())
		}
	}
	return out
}

func mapsToStructs(values []map[string]any) []*structpb.Struct {
	out := make([]*structpb.Struct, 0, len(values))
	for _, v := range values {
		if item, err := structpb.NewStruct(v); err == nil {
			out = append(out, item)
		}
	}
	return out
}

func metadataFieldsToMaps(values []*v1.KnowledgeMetadataField) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for index, field := range values {
		if field == nil {
			return nil, knowledgeInvalid("metadata_schema[%d] 不能为空", index)
		}
		key := strings.TrimSpace(field.GetKey())
		name := strings.TrimSpace(field.GetName())
		kind := strings.TrimSpace(field.GetType())
		if !metadataKeyPattern.MatchString(key) {
			return nil, knowledgeInvalid("metadata_schema[%d].key 无效", index)
		}
		if name == "" {
			return nil, knowledgeInvalid("metadata_schema[%d].name 不能为空", index)
		}
		if !validMetadataType(kind) {
			return nil, knowledgeInvalid("metadata_schema[%d].type 无效", index)
		}
		if _, exists := seen[key]; exists {
			return nil, knowledgeInvalid("metadata_schema 包含重复的 key %q", key)
		}
		seen[key] = struct{}{}
		item := map[string]any{"key": key, "name": name, "type": kind, "required": field.GetRequired(), "filterable": field.GetFilterable(), "multiple": field.GetMultiple()}
		if field.DefaultValue != nil {
			defaultValue := field.DefaultValue.AsInterface()
			if !matchesMetadataType(defaultValue, kind) {
				return nil, knowledgeInvalid("metadata_schema[%d].default_value 与类型 %s 不匹配", index, kind)
			}
			item["default_value"] = defaultValue
		}
		out = append(out, item)
	}
	return out, nil
}

func validMetadataType(value string) bool {
	switch value {
	case "string", "number", "boolean", "date", "datetime", "string_array":
		return true
	default:
		return false
	}
}

func matchesMetadataType(value any, kind string) bool {
	switch kind {
	case "string", "date", "datetime":
		_, ok := value.(string)
		return ok
	case "number":
		_, ok := value.(float64)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "string_array":
		values, ok := value.([]any)
		if !ok {
			return false
		}
		for _, item := range values {
			if _, ok := item.(string); !ok {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func validateCustomMetadata(schema []map[string]any, values map[string]any) error {
	definitions := make(map[string]map[string]any, len(schema))
	for _, field := range schema {
		key := strings.TrimSpace(fmt.Sprint(field["key"]))
		if key != "" {
			definitions[key] = field
		}
	}
	for key, value := range values {
		field, ok := definitions[key]
		if !ok {
			return knowledgeInvalid("custom_metadata.%s 未定义", key)
		}
		if !matchesMetadataType(value, fmt.Sprint(field["type"])) {
			return knowledgeInvalid("custom_metadata.%s 与类型 %s 不匹配", key, field["type"])
		}
	}
	for key, field := range definitions {
		if boolValue(field["required"]) {
			if value, ok := values[key]; !ok || value == nil || value == "" {
				return knowledgeInvalid("custom_metadata.%s 不能为空", key)
			}
		}
	}
	return nil
}

func knowledgeInvalid(format string, args ...any) error {
	return errors.BadRequest("KNOWLEDGE_INVALID", fmt.Sprintf(format, args...))
}

func mapsToMetadataFields(values []map[string]any) []*v1.KnowledgeMetadataField {
	out := make([]*v1.KnowledgeMetadataField, 0, len(values))
	for _, item := range values {
		field := &v1.KnowledgeMetadataField{Key: fmt.Sprint(item["key"]), Name: fmt.Sprint(item["name"]), Type: fmt.Sprint(item["type"]), Required: boolValue(item["required"]), Filterable: boolValue(item["filterable"]), Multiple: boolValue(item["multiple"])}
		if value, ok := item["default_value"]; ok {
			field.DefaultValue, _ = structpb.NewValue(value)
		}
		out = append(out, field)
	}
	return out
}

func boolValue(value any) bool { result, _ := value.(bool); return result }

func hashBytes(value []byte) string { sum := sha256.Sum256(value); return hex.EncodeToString(sum[:]) }

// GetKnowledgeObject 按当前租户前缀校验并读取知识库对象流，替代对独立存储微服务的预签名依赖。
func (uc *KnowledgeUsecase) GetKnowledgeObject(ctx context.Context, objectKey string) (io.ReadCloser, string, error) {
	tenantID, _, err := requireKnowledgeClaims(ctx)
	if err != nil {
		return nil, "", err
	}
	if tenantID <= 0 {
		return nil, "", errors.Forbidden("TENANT_REQUIRED", "缺少租户身份")
	}
	cleanKey := strings.TrimPrefix(strings.TrimSpace(objectKey), "/")
	if cleanKey == "" || strings.Contains(cleanKey, "..") || strings.Contains(cleanKey, "\\") {
		return nil, "", errors.BadRequest("OBJECT_KEY_INVALID", "对象路径无效")
	}
	tenantPrefix := fmt.Sprintf("%d/", tenantID)
	if !strings.HasPrefix(cleanKey, tenantPrefix) {
		return nil, "", errors.Forbidden("OBJECT_FORBIDDEN", "无权访问该知识库对象")
	}
	if uc.s3Uploader == nil {
		return nil, "", errors.InternalServer("STORAGE_UNAVAILABLE", "对象存储未配置")
	}
	rc, err := uc.s3Uploader.GetObject(ctx, cleanKey)
	if err != nil {
		return nil, "", errors.NotFound("OBJECT_NOT_FOUND", "知识库对象不存在或暂无法读取")
	}
	contentType := mime.TypeByExtension(filepath.Ext(cleanKey))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return rc, contentType, nil
}
