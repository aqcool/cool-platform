package data

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgeitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	knowledgeIndexStateArtifact      = "knowledge_index_state"
	maxKnowledgeTextBytes            = 50 << 20
	defaultMaxKnowledgeDocumentBytes = 50 << 20
	knowledgeStatusWriteTimeout      = 5 * time.Second
)

// knowledgeDocumentReadLimit 限制单文档读入内存的上限，默认 50MB，可通过 MINDCORE_MAX_DOCUMENT_BYTES 覆盖防 OOM。
func knowledgeDocumentReadLimit() int64 {
	raw := strings.TrimSpace(os.Getenv("MINDCORE_MAX_DOCUMENT_BYTES"))
	if raw == "" {
		return defaultMaxKnowledgeDocumentBytes
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return defaultMaxKnowledgeDocumentBytes
	}
	return value
}

type knowledgeVectorWriter interface {
	Upsert(context.Context, int64, int64, []knowledgeinfra.VectorPoint) error
	DeleteScope(context.Context, knowledgeinfra.IndexScope) error
}

type knowledgeGraphWriter interface {
	UpsertChunk(context.Context, int64, int64, int64, int64, []knowledgeinfra.GraphEntity, []knowledgeinfra.GraphRelation) error
	DeleteScope(context.Context, knowledgeinfra.IndexScope) error
}

type knowledgeGraphExtractor interface {
	ExtractGraph(context.Context, int64, int64, int64, string, map[string]any, string) (knowledgeinfra.GraphExtraction, error)
}

type knowledgeDocumentProcessor interface {
	ParseImage(context.Context, int64, string, []byte) (*knowledgebiz.DocumentParseResult, error)
	ParsePDF(context.Context, int64, string, []byte) (*knowledgebiz.DocumentParseResult, error)
	ParseBoundDocument(context.Context, int64, string, string, string, []byte) (*knowledgebiz.DocumentParseResult, error)
}

type knowledgeMediaParser interface {
	TranscribeFile(context.Context, int64, string, string, parser.MediaASROptions) (parser.MediaInferenceResult, error)
	DetectAudioEventsFile(context.Context, int64, string, string, int64) (parser.MediaInferenceResult, error)
}

type knowledgeMediaEmbedder interface {
	EmbedText(context.Context, int64, string, string) (knowledgeinfra.MediaEmbedding, error)
	EmbedFile(context.Context, int64, string, string, string) (knowledgeinfra.MediaEmbedding, error)
	EmbedFileRange(context.Context, int64, string, string, string, int64, int64) (knowledgeinfra.MediaEmbedding, error)
}

type knowledgeMediaVectorWriter interface {
	UpsertMedia(context.Context, int64, int64, []knowledgeinfra.MediaVectorPoint) error
}

type knowledgeVisionProcessor interface {
	CaptionImage(context.Context, int64, string, string, string) (string, error)
}

// knowledgeIngestionProcessor is the only knowledge indexing implementation.
// Hatchet owns scheduling, retries and run history; this processor owns source
// hydration, parent/child chunk reconciliation and external index mutations.
type knowledgeIngestionProcessor struct {
	repo         *knowledgeRepo
	storage      knowledgebiz.S3Uploader
	documents    knowledgebiz.DocumentParser
	mediaPrep    knowledgebiz.MediaPreparer
	mediaParser  knowledgeMediaParser
	media        knowledgeMediaEmbedder
	mediaVectors knowledgeMediaVectorWriter
	vision       knowledgeVisionProcessor
	processors   knowledgeDocumentProcessor
	models       knowledgeGraphExtractor
	vectors      knowledgeVectorWriter
	graph        knowledgeGraphWriter
	log          *slog.Logger
}

func NewKnowledgeIngestionProcessor(
	runtime *knowledgeRuntime,
	repo *knowledgeRepo,
	storage knowledgebiz.S3Uploader,
	documents knowledgebiz.DocumentParser,
	mediaPrep knowledgebiz.MediaPreparer,
	logger *slog.Logger,
) *knowledgeIngestionProcessor {
	return &knowledgeIngestionProcessor{
		repo: repo, storage: storage, documents: documents, mediaPrep: mediaPrep,
		mediaParser: runtime.parsers, media: runtime.media,
		mediaVectors: runtime.vectors, vision: runtime.models,
		processors: runtime.parsers, models: runtime.models,
		vectors: runtime.vectors, graph: runtime.graph,
		log: logger.With("module", "data/knowledge-ingestion"),
	}
}

func (p *knowledgeIngestionProcessor) Process(ctx context.Context, payload knowledgebiz.KnowledgeIngestionPayload) error {
	if err := validateKnowledgeIngestionPayload(payload); err != nil {
		return err
	}
	ctx = pkgmiddleware.WithTenantID(ctx, payload.TenantID)
	scope := knowledgeinfra.IndexScope{
		TenantID: payload.TenantID, KnowledgeID: payload.KnowledgeID,
		ItemID: payload.ItemID, ChunkID: payload.ChunkID,
	}
	switch payload.Operation {
	case knowledgebiz.KnowledgeIngestionDeleteKnowledge:
		return p.deleteExternalScope(ctx, scope)
	case knowledgebiz.KnowledgeIngestionDeleteItem:
		return p.deleteExternalScope(ctx, scope)
	case knowledgebiz.KnowledgeIngestionDeleteChunk:
		return p.deleteExternalScope(ctx, scope)
	case knowledgebiz.KnowledgeIngestionIndexKnowledge:
		return p.indexKnowledge(ctx, payload.KnowledgeID)
	case knowledgebiz.KnowledgeIngestionIndexItem:
		return p.indexItem(ctx, payload.KnowledgeID, payload.ItemID)
	case knowledgebiz.KnowledgeIngestionIndexChunk:
		return p.indexChunk(ctx, payload.KnowledgeID, payload.ItemID, payload.ChunkID)
	default:
		return fmt.Errorf("unsupported knowledge ingestion operation %q", payload.Operation)
	}
}

func validateKnowledgeIngestionPayload(payload knowledgebiz.KnowledgeIngestionPayload) error {
	if payload.TenantID <= 0 || payload.KnowledgeID <= 0 {
		return fmt.Errorf("knowledge ingestion requires tenant_id and knowledge_id")
	}
	switch payload.Operation {
	case knowledgebiz.KnowledgeIngestionIndexKnowledge, knowledgebiz.KnowledgeIngestionDeleteKnowledge:
		if payload.ItemID != 0 || payload.ChunkID != 0 {
			return fmt.Errorf("knowledge-scoped ingestion must not include item_id or chunk_id")
		}
	case knowledgebiz.KnowledgeIngestionIndexItem, knowledgebiz.KnowledgeIngestionDeleteItem:
		if payload.ItemID <= 0 || payload.ChunkID != 0 {
			return fmt.Errorf("item-scoped ingestion requires item_id and must not include chunk_id")
		}
	case knowledgebiz.KnowledgeIngestionIndexChunk, knowledgebiz.KnowledgeIngestionDeleteChunk:
		if payload.ItemID <= 0 || payload.ChunkID <= 0 {
			return fmt.Errorf("chunk-scoped ingestion requires item_id and chunk_id")
		}
	default:
		return fmt.Errorf("knowledge ingestion operation is required")
	}
	return nil
}

func (p *knowledgeIngestionProcessor) indexKnowledge(ctx context.Context, knowledgeID int64) error {
	knowledgePO, err := p.repo.FindByID(ctx, knowledgeID)
	if err != nil {
		return err
	}
	if knowledgePO.Status == knowledge.StatusDisabled {
		return p.deleteExternalScope(ctx, knowledgeinfra.IndexScope{TenantID: knowledgePO.TenantID, KnowledgeID: knowledgePO.ID})
	}
	const pageSize = 100
	for offset := 0; ; offset += pageSize {
		items, err := p.repo.data.db.KnowledgeItem.Query().Where(
			knowledgeitem.TenantIDEQ(knowledgePO.TenantID),
			knowledgeitem.KnowledgeIDEQ(knowledgePO.ID),
			knowledgeitem.DeletedAtIsNil(),
			knowledgeitem.StatusNEQ(knowledgeitem.StatusDisabled),
		).Order(knowledgeitem.ByID()).Offset(offset).Limit(pageSize).All(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			if err := p.processItem(ctx, knowledgePO, item); err != nil {
				return err
			}
		}
		if len(items) < pageSize {
			return nil
		}
	}
}

func (p *knowledgeIngestionProcessor) indexItem(ctx context.Context, knowledgeID, itemID int64) error {
	knowledgePO, err := p.repo.FindByID(ctx, knowledgeID)
	if err != nil {
		return err
	}
	item, err := p.repo.FindItemByID(ctx, knowledgeID, itemID)
	if err != nil {
		return err
	}
	if knowledgePO.Status == knowledge.StatusDisabled || item.Status == knowledgeitem.StatusDisabled {
		return p.deleteExternalScope(ctx, knowledgeinfra.IndexScope{
			TenantID: item.TenantID, KnowledgeID: item.KnowledgeID, ItemID: item.ID,
		})
	}
	return p.processItem(ctx, knowledgePO, item)
}

func (p *knowledgeIngestionProcessor) processItem(ctx context.Context, knowledgePO *ent.Knowledge, item *ent.KnowledgeItem) (err error) {
	item.Status, item.FailReason = knowledgeitem.StatusProcessing, ""
	if _, err = p.repo.UpdateItem(ctx, item); err != nil {
		return err
	}
	defer func() {
		if err == nil {
			item.Status, item.FailReason = knowledgeitem.StatusReady, ""
		} else {
			item.Status, item.FailReason = knowledgeitem.StatusFailed, err.Error()
		}
		// 脱离已取消或超时的入库 ctx，确保终态能写回数据库，避免条目永久卡死在 processing。
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), knowledgeStatusWriteTimeout)
		defer cancel()
		if _, updateErr := p.repo.UpdateItem(writeCtx, item); updateErr != nil && p.log != nil {
			p.log.Error("update knowledge item ingestion status", "item_id", item.ID, "err", updateErr)
		}
	}()

	source, err := p.loadItemSource(ctx, knowledgePO, item)
	if err != nil {
		return err
	}
	plans, err := planKnowledgeSourceChunks(knowledgePO, item, source)
	if err != nil {
		return err
	}
	existing, err := p.repo.listItemChunks(ctx, knowledgePO.ID, item.ID)
	if err != nil {
		return err
	}
	for _, stale := range staleKnowledgeChunks(existing, plans) {
		if err := p.deleteExternalScope(ctx, knowledgeinfra.IndexScope{
			TenantID: item.TenantID, KnowledgeID: knowledgePO.ID, ItemID: item.ID, ChunkID: stale.ID,
		}); err != nil {
			return err
		}
	}
	chunks, err := p.repo.reconcileItemChunks(ctx, knowledgePO, item, existing, plans)
	if err != nil {
		return err
	}
	for _, current := range chunks {
		if current.Kind == chunk.KindParent {
			current.Status, current.FailReason = chunk.StatusReady, ""
			if _, err := p.repo.UpdateChunk(ctx, current); err != nil {
				return err
			}
			continue
		}
		if err := p.indexOneChunk(ctx, knowledgePO, item, current, false); err != nil {
			p.markChunkFailed(ctx, current, err)
			return err
		}
	}
	return nil
}

func (p *knowledgeIngestionProcessor) indexChunk(ctx context.Context, knowledgeID, itemID, chunkID int64) error {
	knowledgePO, err := p.repo.FindByID(ctx, knowledgeID)
	if err != nil {
		return err
	}
	item, err := p.repo.FindItemByID(ctx, knowledgeID, itemID)
	if err != nil {
		return err
	}
	current, err := p.repo.FindChunkByID(ctx, knowledgeID, chunkID)
	if err != nil {
		return err
	}
	if current.ItemID != item.ID {
		return fmt.Errorf("knowledge chunk does not belong to item")
	}
	if !current.Enabled || item.Status == knowledgeitem.StatusDisabled || knowledgePO.Status == knowledge.StatusDisabled {
		return p.deleteExternalScope(ctx, knowledgeinfra.IndexScope{
			TenantID: current.TenantID, KnowledgeID: current.KnowledgeID, ItemID: current.ItemID, ChunkID: current.ID,
		})
	}
	if current.Kind == chunk.KindParent {
		current.Status, current.FailReason = chunk.StatusReady, ""
		_, err = p.repo.UpdateChunk(ctx, current)
		return err
	}
	if err := p.indexOneChunk(ctx, knowledgePO, item, current, false); err != nil {
		p.markChunkFailed(ctx, current, err)
		return err
	}
	return nil
}

func (p *knowledgeIngestionProcessor) markChunkFailed(ctx context.Context, current *ent.Chunk, cause error) {
	current.Status, current.FailReason = chunk.StatusFailed, cause.Error()
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), knowledgeStatusWriteTimeout)
	defer cancel()
	if _, updateErr := p.repo.UpdateChunk(writeCtx, current); updateErr != nil && p.log != nil {
		p.log.Error("update knowledge chunk failure status", "chunk_id", current.ID, "item_id", current.ItemID, "err", updateErr)
	}
}

func (p *knowledgeIngestionProcessor) indexOneChunk(
	ctx context.Context,
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	current *ent.Chunk,
	force bool,
) error {
	if !current.Enabled {
		return p.deleteExternalScope(ctx, knowledgeinfra.IndexScope{
			TenantID: current.TenantID, KnowledgeID: current.KnowledgeID, ItemID: current.ItemID, ChunkID: current.ID,
		})
	}
	graphConfig := knowledgeMap(knowledgePO.ProcessingConfig["graph"])
	graphSchemaHash := stableJSONHash(graphConfig)
	fingerprints := knowledgebiz.KnowledgeProcessingFingerprints(knowledgebiz.KnowledgeFingerprintInput{
		ChunkID: current.ID, ContentHash: current.ContentHash, Kind: string(current.Kind),
		EmbeddingModelRef: knowledgeString(knowledgePO.ModelBindings["embedding"]),
		GraphModelRef:     knowledgeString(knowledgePO.ModelBindings["graph_extract"]),
		GraphSchemaHash:   graphSchemaHash, GraphPrompt: knowledgeString(graphConfig["instructions"]),
		VisionModelRef:     knowledgeString(knowledgePO.ModelBindings["vision"]),
		MultimodalModelRef: knowledgeString(knowledgePO.ModelBindings["multimodal_embedding"]),
	})
	previous, hasPrevious := knowledgeChunkFingerprints(current.Artifacts)
	metadata := knowledgeIndexMetadata(item, current)

	if force || !hasPrevious || previous.Vector != fingerprints.Vector {
		if err := p.vectors.DeleteScope(ctx, knowledgeinfra.IndexScope{
			TenantID: current.TenantID, KnowledgeID: current.KnowledgeID, ItemID: current.ItemID,
			ChunkID: current.ID, Namespace: knowledgebiz.KnowledgeVectorNamespaceChunk,
		}); err != nil {
			return err
		}
		content := strings.TrimSpace(current.EmbeddingContent)
		if content == "" {
			content = current.Content
		}
		if err := p.vectors.Upsert(ctx, current.TenantID, current.KnowledgeID, []knowledgeinfra.VectorPoint{{
			Namespace: knowledgebiz.KnowledgeVectorNamespaceChunk, Key: fmt.Sprintf("chunk:%d", current.ID),
			IDSeed: fmt.Sprintf("chunk:%d:%s", current.ID, fingerprints.Vector), ChunkID: current.ID,
			ItemID: current.ItemID, Text: content, TokenCount: current.TokenCount, Metadata: metadata,
		}}); err != nil {
			return err
		}
	}

	if force || !hasPrevious || previous.Graph != fingerprints.Graph {
		for _, namespace := range []knowledgebiz.KnowledgeVectorNamespace{
			knowledgebiz.KnowledgeVectorNamespaceEntity, knowledgebiz.KnowledgeVectorNamespaceRelation,
		} {
			if err := p.vectors.DeleteScope(ctx, knowledgeinfra.IndexScope{
				TenantID: current.TenantID, KnowledgeID: current.KnowledgeID, ItemID: current.ItemID,
				ChunkID: current.ID, Namespace: namespace,
			}); err != nil {
				return err
			}
		}
		extraction := knowledgeinfra.GraphExtraction{}
		var err error
		if boolFromKnowledgeValue(graphConfig["enabled"]) {
			extraction, err = p.models.ExtractGraph(
				ctx, current.TenantID, current.KnowledgeID, current.ID, current.Content, graphConfig, fingerprints.Graph,
			)
			if err != nil {
				return err
			}
		}
		if err := p.graph.UpsertChunk(
			ctx, current.TenantID, current.KnowledgeID, current.ItemID, current.ID,
			extraction.Entities, extraction.Relations,
		); err != nil {
			return err
		}
		points := knowledgeGraphVectorPoints(current, extraction, fingerprints.Graph, metadata)
		if err := p.vectors.Upsert(ctx, current.TenantID, current.KnowledgeID, points); err != nil {
			return err
		}
	}

	if force || !hasPrevious || previous.Media != fingerprints.Media {
		if err := p.vectors.DeleteScope(ctx, knowledgeinfra.IndexScope{
			TenantID: current.TenantID, KnowledgeID: current.KnowledgeID, ItemID: current.ItemID,
			ChunkID: current.ID, Namespace: knowledgebiz.KnowledgeVectorNamespaceMedia,
		}); err != nil {
			return err
		}
		mediaConfig := knowledgeMap(knowledgePO.ProcessingConfig["media"])
		if boolFromKnowledgeValue(mediaConfig["multimodal_index"]) && isMediaKnowledgeChunk(current.Kind) {
			if err := p.indexMediaVector(ctx, knowledgePO, item, current, fingerprints.Media, metadata); err != nil {
				return err
			}
		}
	}

	current.Artifacts = replaceKnowledgeChunkFingerprints(current.Artifacts, fingerprints)
	current.Status, current.FailReason = chunk.StatusReady, ""
	_, err := p.repo.UpdateChunk(ctx, current)
	return err
}

func isMediaKnowledgeChunk(kind chunk.Kind) bool {
	switch kind {
	case chunk.KindAudioSegment, chunk.KindVideoScene, chunk.KindKeyframe:
		return true
	default:
		return false
	}
}

func knowledgeGraphVectorPoints(
	current *ent.Chunk,
	extraction knowledgeinfra.GraphExtraction,
	fingerprint string,
	baseMetadata map[string]any,
) []knowledgeinfra.VectorPoint {
	points := make([]knowledgeinfra.VectorPoint, 0, len(extraction.Entities)+len(extraction.Relations))
	for _, entity := range extraction.Entities {
		metadata := cloneKnowledgeMap(baseMetadata)
		metadata["entity_type"] = entity.EntityType
		text := strings.TrimSpace(entity.Name + "\n" + entity.Description)
		points = append(points, knowledgeinfra.VectorPoint{
			Namespace: knowledgebiz.KnowledgeVectorNamespaceEntity, Key: entity.Key,
			IDSeed:  knowledgebiz.KnowledgeContributionID(current.ID, entity.Key, fingerprint),
			ChunkID: current.ID, ItemID: current.ItemID, Text: text,
			TokenCount: entity.TokenCount, Metadata: metadata,
		})
	}
	for _, relation := range extraction.Relations {
		metadata := cloneKnowledgeMap(baseMetadata)
		metadata["relation_type"] = relation.RelationType
		points = append(points, knowledgeinfra.VectorPoint{
			Namespace: knowledgebiz.KnowledgeVectorNamespaceRelation, Key: relation.Key, IDSeed: relation.ContributionID,
			ChunkID: current.ID, ItemID: current.ItemID, Text: relation.Description,
			TokenCount: relation.TokenCount, Metadata: metadata,
		})
	}
	return points
}

func (p *knowledgeIngestionProcessor) deleteExternalScope(ctx context.Context, scope knowledgeinfra.IndexScope) error {
	if err := p.vectors.DeleteScope(ctx, scope); err != nil {
		return err
	}
	return p.graph.DeleteScope(ctx, scope)
}

type loadedKnowledgeSource struct {
	Content string
	Blocks  []loadedKnowledgeBlock
}

type loadedKnowledgeBlock struct {
	Kind      string
	Content   string
	Locator   map[string]any
	Metadata  map[string]any
	Artifacts []map[string]any
}

func (p *knowledgeIngestionProcessor) loadItemSource(
	ctx context.Context,
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
) (loadedKnowledgeSource, error) {
	if content := strings.TrimSpace(item.Content); content != "" {
		return loadedKnowledgeSource{Content: content}, nil
	}
	if strings.TrimSpace(item.ObjectKey) == "" {
		return loadedKnowledgeSource{}, fmt.Errorf("knowledge item %d has no text or source object", item.ID)
	}
	reader, err := p.storage.GetObject(ctx, item.ObjectKey)
	if err != nil {
		return loadedKnowledgeSource{}, fmt.Errorf("open knowledge source object: %w", err)
	}
	defer reader.Close()
	if !isTextKnowledgeMime(item.MimeType) {
		return p.parseDocumentSource(ctx, knowledgePO, item, reader)
	}
	textLimit := knowledgeDocumentReadLimit()
	payload, err := io.ReadAll(io.LimitReader(reader, textLimit+1))
	if err != nil {
		return loadedKnowledgeSource{}, fmt.Errorf("read knowledge source object: %w", err)
	}
	if int64(len(payload)) > textLimit {
		return loadedKnowledgeSource{}, fmt.Errorf("knowledge source text exceeds %d bytes", textLimit)
	}
	if !utf8.Valid(payload) {
		return loadedKnowledgeSource{}, fmt.Errorf("knowledge source text is not valid UTF-8")
	}
	content := strings.TrimSpace(string(payload))
	if content == "" {
		return loadedKnowledgeSource{}, fmt.Errorf("knowledge source text is empty")
	}
	return loadedKnowledgeSource{Content: content}, nil
}

func (p *knowledgeIngestionProcessor) parseDocumentSource(
	ctx context.Context,
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	reader io.Reader,
) (loadedKnowledgeSource, error) {
	if item.Kind == knowledgeitem.KindAudio || item.Kind == knowledgeitem.KindVideo {
		return p.parseMediaSource(ctx, knowledgePO, item, reader)
	}
	var result *knowledgebiz.DocumentParseResult
	var err error
	if item.Kind == knowledgeitem.KindImage {
		binding := knowledgeString(knowledgePO.ModelBindings["document_parse"])
		if binding == "" {
			result, err = p.parseImageWithOCR(ctx, knowledgePO, item, reader)
		} else {
			if p.processors == nil {
				return loadedKnowledgeSource{}, fmt.Errorf("bound structured image parser is not configured")
			}
			payload, readErr := io.ReadAll(io.LimitReader(reader, parser.MaxImageBytes+1))
			if readErr != nil {
				return loadedKnowledgeSource{}, fmt.Errorf("read image for structured parsing: %w", readErr)
			}
			if len(payload) > parser.MaxImageBytes {
				return loadedKnowledgeSource{}, fmt.Errorf("structured image source exceeds %d bytes", parser.MaxImageBytes)
			}
			result, err = p.processors.ParseBoundDocument(ctx, item.TenantID, binding, item.Title, item.MimeType, payload)
		}
	} else {
		binding := knowledgeString(knowledgePO.ModelBindings["document_parse"])
		if binding != "" {
			if p.processors == nil {
				return loadedKnowledgeSource{}, fmt.Errorf("bound knowledge document processor is not configured")
			}
			docLimit := knowledgeDocumentReadLimit()
			payload, readErr := io.ReadAll(io.LimitReader(reader, docLimit+1))
			if readErr != nil {
				return loadedKnowledgeSource{}, fmt.Errorf("read document for bound parser: %w", readErr)
			}
			if int64(len(payload)) > docLimit {
				return loadedKnowledgeSource{}, fmt.Errorf("document parser payload exceeds %d bytes", docLimit)
			}
			result, err = p.processors.ParseBoundDocument(ctx, item.TenantID, binding, item.Title, item.MimeType, payload)
		} else {
			if p.documents == nil {
				return loadedKnowledgeSource{}, fmt.Errorf("MindCore document parser is not configured")
			}
			result, err = p.documents.ParseDocument(ctx, knowledgebiz.DocumentParseRequest{
				Filename: item.Title, MimeType: item.MimeType, Size: item.SizeBytes, Source: reader,
			})
		}
	}
	if err != nil {
		return loadedKnowledgeSource{}, err
	}
	if result == nil {
		return loadedKnowledgeSource{}, fmt.Errorf("document parser returned an empty result")
	}
	if len(result.PagesNeedingOCR) > 0 {
		pages := make([]string, 0, len(result.PagesNeedingOCR))
		for _, page := range result.PagesNeedingOCR {
			pages = append(pages, strconv.Itoa(page.Page))
		}
		binding := knowledgeString(knowledgePO.ModelBindings["ocr"])
		if binding == "" {
			return loadedKnowledgeSource{}, fmt.Errorf(
				"PDF pages %s require OCR; bind an OCR capability before ingestion",
				strings.Join(pages, ", "),
			)
		}
		result, err = p.parsePDFWithOCR(ctx, item, binding, result)
		if err != nil {
			return loadedKnowledgeSource{}, fmt.Errorf(
				"OCR PDF pages %s with bound capability: %w",
				strings.Join(pages, ", "), err,
			)
		}
	}
	if err := validateDocumentBlockCoordinates(result); err != nil {
		return loadedKnowledgeSource{}, err
	}

	artifacts, artifactsByIndex, err := p.storeDocumentParseArtifacts(ctx, item, result)
	if err != nil {
		return loadedKnowledgeSource{}, err
	}
	item.Artifacts = replaceDocumentParseArtifacts(item.Artifacts, artifacts)
	item.MediaInfo = cloneKnowledgeMap(item.MediaInfo)
	item.MediaInfo["parser"] = result.Parser
	item.MediaInfo["format"] = result.Format
	item.MediaInfo["parse"] = cloneKnowledgeMap(result.Metadata)
	if len(result.Warnings) > 0 {
		item.MediaInfo["warnings"] = append([]string(nil), result.Warnings...)
	} else {
		delete(item.MediaInfo, "warnings")
	}
	if _, err := p.repo.UpdateItem(ctx, item); err != nil {
		return loadedKnowledgeSource{}, fmt.Errorf("persist parsed document metadata: %w", err)
	}

	source := loadedKnowledgeSource{Content: strings.TrimSpace(result.Markdown)}
	markdownArtifact := documentArtifactByType(artifacts, "document_markdown")
	for _, block := range result.Blocks {
		content := strings.TrimSpace(block.Content)
		if content == "" {
			continue
		}
		blockArtifacts := make([]map[string]any, 0, len(block.AssetIndexes)+1)
		if markdownArtifact != nil {
			blockArtifacts = append(blockArtifacts, cloneKnowledgeMap(markdownArtifact))
		}
		for _, index := range block.AssetIndexes {
			if artifact := artifactsByIndex[index]; artifact != nil {
				blockArtifacts = append(blockArtifacts, cloneKnowledgeMap(artifact))
			}
		}
		source.Blocks = append(source.Blocks, loadedKnowledgeBlock{
			Kind: block.Kind, Content: content, Locator: cloneKnowledgeMap(block.Locator),
			Metadata: cloneKnowledgeMap(block.Metadata), Artifacts: blockArtifacts,
		})
	}
	if source.Content == "" && len(source.Blocks) > 0 {
		parts := make([]string, 0, len(source.Blocks))
		for _, block := range source.Blocks {
			parts = append(parts, block.Content)
		}
		source.Content = strings.Join(parts, "\n\n")
	}
	if source.Content == "" {
		return loadedKnowledgeSource{}, fmt.Errorf("document parser returned empty content")
	}
	return source, nil
}

// validateDocumentBlockCoordinates is the final persistence boundary for all
// document adapters. Provider-specific pixels, per-thousand coordinates, and
// alternate origins must be converted before this point; only MindCore's
// page-normalized top-left ratio contract may enter chunk locators.
func validateDocumentBlockCoordinates(result *knowledgebiz.DocumentParseResult) error {
	if result == nil {
		return fmt.Errorf("document parser returned an empty result")
	}
	for index := range result.Blocks {
		locator := result.Blocks[index].Locator
		if locator == nil {
			continue
		}
		raw, exists := locator["coordinate"]
		if !exists || raw == nil {
			continue
		}
		coordinate, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("document block %d coordinate must be an object", index)
		}
		canonical, err := parserentity.ValidateLocator(coordinate)
		if err != nil {
			return fmt.Errorf("document block %d coordinate: %w", index, err)
		}
		result.Blocks[index].Locator = cloneKnowledgeMap(locator)
		result.Blocks[index].Locator["coordinate"] = canonical
	}
	return nil
}

func uniqueKnowledgeWarnings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func (p *knowledgeIngestionProcessor) parseImageWithOCR(
	ctx context.Context,
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	reader io.Reader,
) (*knowledgebiz.DocumentParseResult, error) {
	binding := knowledgeString(knowledgePO.ModelBindings["ocr"])
	if binding == "" {
		return nil, fmt.Errorf("image sources require a bound OCR capability")
	}
	if p.processors == nil {
		return nil, fmt.Errorf("knowledge OCR processor is not configured")
	}
	payload, err := io.ReadAll(io.LimitReader(reader, parser.MaxImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read image source for OCR: %w", err)
	}
	if len(payload) > parser.MaxImageBytes {
		return nil, fmt.Errorf("image source exceeds parser limit of %d bytes", parser.MaxImageBytes)
	}
	return p.processors.ParseImage(ctx, item.TenantID, binding, payload)
}

func (p *knowledgeIngestionProcessor) parsePDFWithOCR(
	ctx context.Context,
	item *ent.KnowledgeItem,
	binding string,
	preflight *knowledgebiz.DocumentParseResult,
) (*knowledgebiz.DocumentParseResult, error) {
	if p.processors == nil {
		return nil, fmt.Errorf("knowledge OCR processor is not configured")
	}
	if p.storage == nil || strings.TrimSpace(item.ObjectKey) == "" {
		return nil, fmt.Errorf("knowledge OCR requires the source object")
	}
	if !strings.EqualFold(strings.TrimSpace(strings.Split(item.MimeType, ";")[0]), "application/pdf") {
		return nil, fmt.Errorf("bound OCR processor currently accepts PDF sources only")
	}
	reader, err := p.storage.GetObject(ctx, item.ObjectKey)
	if err != nil {
		return nil, fmt.Errorf("reopen PDF source for OCR: %w", err)
	}
	defer reader.Close()
	docLimit := knowledgeDocumentReadLimit()
	payload, err := io.ReadAll(io.LimitReader(reader, docLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read PDF source for OCR: %w", err)
	}
	if int64(len(payload)) > docLimit {
		return nil, fmt.Errorf("PDF source exceeds parser limit of %d bytes", docLimit)
	}
	result, err := p.processors.ParsePDF(ctx, item.TenantID, binding, payload)
	if err != nil {
		return nil, err
	}
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	triggerPages := make([]int, 0, len(preflight.PagesNeedingOCR))
	triggerReasons := make(map[string][]string, len(preflight.PagesNeedingOCR))
	for _, page := range preflight.PagesNeedingOCR {
		triggerPages = append(triggerPages, page.Page)
		if len(page.Reasons) > 0 {
			triggerReasons[strconv.Itoa(page.Page)] = append([]string(nil), page.Reasons...)
		}
	}
	result.Metadata["preflight_parser"] = preflight.Parser
	result.Metadata["preflight_format"] = preflight.Format
	result.Metadata["ocr_trigger_pages"] = triggerPages
	if len(triggerReasons) > 0 {
		result.Metadata["ocr_trigger_reasons"] = triggerReasons
	}
	result.Warnings = uniqueKnowledgeWarnings(append(preflight.Warnings, result.Warnings...))
	return result, nil
}

func (p *knowledgeIngestionProcessor) storeDocumentParseArtifacts(
	ctx context.Context,
	item *ent.KnowledgeItem,
	result *knowledgebiz.DocumentParseResult,
) ([]map[string]any, map[int]map[string]any, error) {
	artifacts := make([]map[string]any, 0, len(result.Assets)+1)
	byIndex := make(map[int]map[string]any, len(result.Assets))
	if markdown := strings.TrimSpace(result.Markdown); markdown != "" {
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/content.md")
		storedKey, err := p.storage.PutObject(ctx, key, strings.NewReader(markdown), "text/markdown")
		if err != nil {
			return nil, nil, fmt.Errorf("store parsed document markdown: %w", err)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifacts = append(artifacts, map[string]any{
			"type": "document_markdown", "object_key": storedKey, "media_type": "text/markdown",
		})
	}
	for _, asset := range result.Assets {
		name := parsedAssetName(asset.Index, asset.Name, asset.MediaType)
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/assets/"+name)
		storedKey, err := p.storage.PutObject(ctx, key, bytes.NewReader(asset.Content), asset.MediaType)
		if err != nil {
			return nil, nil, fmt.Errorf("store parsed document asset %d: %w", asset.Index, err)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifact := map[string]any{
			"type": "document_asset", "index": asset.Index, "name": name,
			"media_type": asset.MediaType, "origin": asset.Origin, "object_key": storedKey,
		}
		artifacts = append(artifacts, artifact)
		byIndex[asset.Index] = artifact
	}
	return artifacts, byIndex, nil
}

func parsedAssetName(index int, name, mediaType string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(value rune) rune {
		if value == '/' || value == '\\' || value == 0 {
			return '-'
		}
		return value
	}, name)
	if name == "" || name == "." {
		name = fmt.Sprintf("asset-%d%s", index, parsedAssetExtension(mediaType))
	}
	return name
}

func parsedAssetExtension(mediaType string) string {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/svg+xml":
		return ".svg"
	case "image/tiff":
		return ".tiff"
	default:
		return ".png"
	}
}

func replaceDocumentParseArtifacts(existing, parsed []map[string]any) []map[string]any {
	result := make([]map[string]any, 0, len(existing)+len(parsed))
	for _, artifact := range existing {
		switch knowledgeString(artifact["type"]) {
		case "document_markdown", "document_asset":
			continue
		default:
			result = append(result, artifact)
		}
	}
	return append(result, parsed...)
}

func documentArtifactByType(artifacts []map[string]any, artifactType string) map[string]any {
	for _, artifact := range artifacts {
		if knowledgeString(artifact["type"]) == artifactType {
			return artifact
		}
	}
	return nil
}

func isTextKnowledgeMime(value string) bool {
	value = strings.ToLower(strings.TrimSpace(strings.Split(value, ";")[0]))
	if value == "" || strings.HasPrefix(value, "text/") {
		return true
	}
	switch value {
	case "application/json", "application/ld+json", "application/x-ndjson", "application/xml",
		"application/yaml", "application/x-yaml", "application/sql", "application/javascript":
		return true
	default:
		return false
	}
}

type plannedKnowledgeChunk struct {
	Key              string
	ParentKey        string
	Kind             chunk.Kind
	Sequence         int
	Content          string
	EmbeddingContent string
	Locator          map[string]any
	Metadata         map[string]any
	Artifacts        []map[string]any
}

func planKnowledgeSourceChunks(
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	source loadedKnowledgeSource,
) ([]plannedKnowledgeChunk, error) {
	if len(source.Blocks) == 0 {
		return planKnowledgeChunks(knowledgePO, item, source.Content)
	}
	if item.Kind == knowledgeitem.KindAudio || item.Kind == knowledgeitem.KindVideo {
		return planMediaKnowledgeBlocks(item, source.Blocks), nil
	}
	plans := planStructuredKnowledgeBlocks(knowledgePO, item, source.Blocks)
	if len(plans) == 0 {
		return planKnowledgeChunks(knowledgePO, item, source.Content)
	}
	return plans, nil
}

func planStructuredKnowledgeBlocks(
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	blocks []loadedKnowledgeBlock,
) []plannedKnowledgeChunk {
	chunkSize := int(knowledgeInt64(knowledgePO.ProcessingConfig["chunk_size"]))
	if chunkSize <= 0 {
		chunkSize = 800
	}
	overlap := int(knowledgeInt64(knowledgePO.ProcessingConfig["chunk_overlap"]))
	parentSize := int(knowledgeInt64(knowledgePO.ProcessingConfig["parent_chunk_size"]))
	if parentSize <= chunkSize {
		parentSize = max(2400, chunkSize*3)
	}
	parentChild := boolFromKnowledgeValue(knowledgePO.ProcessingConfig["parent_child"]) && item.Kind != knowledgeitem.KindFaq
	childSequence, parentSequence := 0, 0
	headings := make([]string, 0, 6)
	plans := make([]plannedKnowledgeChunk, 0, len(blocks)*2)
	for blockIndex, block := range blocks {
		content := strings.TrimSpace(block.Content)
		if content == "" {
			continue
		}
		if block.Kind == "heading" {
			level := int(knowledgeInt64(block.Metadata["level"]))
			if level <= 0 {
				level = 1
			}
			for len(headings) >= level {
				headings = headings[:len(headings)-1]
			}
			headings = append(headings, strings.TrimSpace(strings.TrimLeft(content, "#")))
			continue
		}
		if len(headings) > 0 {
			prefix := make([]string, 0, len(headings))
			for index, heading := range headings {
				prefix = append(prefix, strings.Repeat("#", index+1)+" "+heading)
			}
			content = strings.Join(prefix, "\n") + "\n\n" + content
		}
		kind := structuredKnowledgeChunkKind(item, block.Kind)
		metadata := cloneKnowledgeMap(block.Metadata)
		metadata["source_block_kind"] = block.Kind
		metadata["source_block"] = blockIndex
		if len(headings) > 0 {
			metadata["heading_path"] = append([]string(nil), headings...)
		}
		paragraphs := knowledgeParagraphs(content)
		if !parentChild {
			for part, childContent := range chunkKnowledgeParagraphs(paragraphs, chunkSize, overlap) {
				locator := cloneKnowledgeMap(block.Locator)
				locator["part"] = part
				plans = append(plans, plannedKnowledgeChunk{
					Key: fmt.Sprintf("%s:%d", kind, childSequence), Kind: kind, Sequence: childSequence,
					Content: childContent, EmbeddingContent: childContent, Locator: locator,
					Metadata: cloneKnowledgeMap(metadata), Artifacts: cloneKnowledgeArtifacts(block.Artifacts),
				})
				childSequence++
			}
			continue
		}
		for parentPart, parentContent := range chunkKnowledgeParagraphs(paragraphs, parentSize, 0) {
			parentKey := fmt.Sprintf("parent:%d", parentSequence)
			parentLocator := cloneKnowledgeMap(block.Locator)
			parentLocator["part"] = parentPart
			plans = append(plans, plannedKnowledgeChunk{
				Key: parentKey, Kind: chunk.KindParent, Sequence: parentSequence,
				Content: parentContent, EmbeddingContent: parentContent, Locator: parentLocator,
				Metadata: cloneKnowledgeMap(metadata), Artifacts: cloneKnowledgeArtifacts(block.Artifacts),
			})
			for childPart, childContent := range chunkKnowledgeParagraphs(knowledgeParagraphs(parentContent), chunkSize, overlap) {
				locator := cloneKnowledgeMap(parentLocator)
				locator["child_part"] = childPart
				plans = append(plans, plannedKnowledgeChunk{
					Key: fmt.Sprintf("%s:%d", kind, childSequence), ParentKey: parentKey,
					Kind: kind, Sequence: childSequence, Content: childContent,
					EmbeddingContent: childContent, Locator: locator, Metadata: cloneKnowledgeMap(metadata),
					Artifacts: cloneKnowledgeArtifacts(block.Artifacts),
				})
				childSequence++
			}
			parentSequence++
		}
	}
	return plans
}

func structuredKnowledgeChunkKind(item *ent.KnowledgeItem, blockKind string) chunk.Kind {
	switch item.Kind {
	case knowledgeitem.KindFaq:
		return chunk.KindFaqCanonical
	case knowledgeitem.KindWiki:
		return chunk.KindWiki
	}
	switch blockKind {
	case "table":
		return chunk.KindTable
	case "image":
		return chunk.KindImage
	case "audio_segment":
		return chunk.KindAudioSegment
	case "video_scene":
		return chunk.KindVideoScene
	case "keyframe":
		return chunk.KindKeyframe
	default:
		return chunk.KindText
	}
}

func cloneKnowledgeArtifacts(value []map[string]any) []map[string]any {
	result := make([]map[string]any, 0, len(value))
	for _, artifact := range value {
		result = append(result, cloneKnowledgeMap(artifact))
	}
	return result
}

func planKnowledgeChunks(knowledgePO *ent.Knowledge, item *ent.KnowledgeItem, content string) ([]plannedKnowledgeChunk, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("knowledge item %d has empty content", item.ID)
	}
	chunkSize := int(knowledgeInt64(knowledgePO.ProcessingConfig["chunk_size"]))
	if chunkSize <= 0 {
		chunkSize = 800
	}
	overlap := int(knowledgeInt64(knowledgePO.ProcessingConfig["chunk_overlap"]))
	parentSize := int(knowledgeInt64(knowledgePO.ProcessingConfig["parent_chunk_size"]))
	if parentSize <= chunkSize {
		parentSize = max(2400, chunkSize*3)
	}
	paragraphs := knowledgeParagraphs(content)
	childKind := chunk.KindText
	switch item.Kind {
	case knowledgeitem.KindFaq:
		childKind = chunk.KindFaqCanonical
	case knowledgeitem.KindWiki:
		childKind = chunk.KindWiki
	}
	parentChild := boolFromKnowledgeValue(knowledgePO.ProcessingConfig["parent_child"]) && item.Kind != knowledgeitem.KindFaq
	if !parentChild {
		children := chunkKnowledgeParagraphs(paragraphs, chunkSize, overlap)
		plans := make([]plannedKnowledgeChunk, 0, len(children))
		for index, value := range children {
			plans = append(plans, plannedKnowledgeChunk{
				Key: fmt.Sprintf("%s:%d", childKind, index), Kind: childKind, Sequence: index, Content: value,
			})
		}
		return plans, nil
	}

	parents := chunkKnowledgeParagraphs(paragraphs, parentSize, 0)
	plans := make([]plannedKnowledgeChunk, 0, len(parents)*3)
	childSequence := 0
	for parentSequence, parentContent := range parents {
		parentKey := fmt.Sprintf("parent:%d", parentSequence)
		plans = append(plans, plannedKnowledgeChunk{
			Key: parentKey, Kind: chunk.KindParent, Sequence: parentSequence, Content: parentContent,
		})
		children := chunkKnowledgeParagraphs(knowledgeParagraphs(parentContent), chunkSize, overlap)
		for _, childContent := range children {
			plans = append(plans, plannedKnowledgeChunk{
				Key: fmt.Sprintf("%s:%d", childKind, childSequence), ParentKey: parentKey,
				Kind: childKind, Sequence: childSequence, Content: childContent,
			})
			childSequence++
		}
	}
	return plans, nil
}

func knowledgeParagraphs(content string) []string {
	content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n")
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 64<<10), maxKnowledgeTextBytes)
	paragraphs := make([]string, 0)
	lines := make([]string, 0)
	flush := func() {
		if len(lines) == 0 {
			return
		}
		paragraph := strings.TrimSpace(strings.Join(lines, "\n"))
		if paragraph != "" {
			paragraphs = append(paragraphs, paragraph)
		}
		lines = lines[:0]
	}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		lines = append(lines, line)
	}
	flush()
	if len(paragraphs) == 0 {
		return []string{strings.TrimSpace(content)}
	}
	return paragraphs
}

// chunkKnowledgeParagraphs is the Unicode-safe chunking primitive used by the
// Hatchet ingestion worker when it builds native parent/child chunks.
func chunkKnowledgeParagraphs(paragraphs []string, chunkSize, overlap int) []string {
	if chunkSize <= 0 {
		chunkSize = 500
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap > chunkSize/2 {
		overlap = chunkSize / 2
	}
	var chunks []string
	var buffer string
	for _, paragraph := range paragraphs {
		if buffer != "" && len([]rune(buffer))+len([]rune(paragraph))+2 > chunkSize {
			chunks = append(chunks, buffer)
			buffer = knowledgeOverlapSuffix(buffer, overlap)
		}
		paragraphRunes := []rune(paragraph)
		if len(paragraphRunes) > chunkSize {
			if buffer != "" {
				chunks = append(chunks, buffer)
				buffer = knowledgeOverlapSuffix(buffer, overlap)
			}
			for len(paragraphRunes) > chunkSize {
				part := string(paragraphRunes[:chunkSize])
				chunks = append(chunks, part)
				if overlap > 0 {
					paragraphRunes = append([]rune(knowledgeOverlapSuffix(part, overlap)), paragraphRunes[chunkSize:]...)
				} else {
					paragraphRunes = paragraphRunes[chunkSize:]
				}
			}
			paragraph = string(paragraphRunes)
		}
		if paragraph != "" {
			if buffer != "" {
				buffer += "\n\n" + paragraph
			} else {
				buffer = paragraph
			}
		}
	}
	if buffer != "" {
		chunks = append(chunks, buffer)
	}
	return chunks
}

func knowledgeOverlapSuffix(value string, overlap int) string {
	if overlap <= 0 || value == "" {
		return ""
	}
	runes := []rune(value)
	if overlap >= len(runes) {
		return value
	}
	return string(runes[len(runes)-overlap:])
}

func staleKnowledgeChunks(existing []*ent.Chunk, plans []plannedKnowledgeChunk) []*ent.Chunk {
	plannedKeys := make(map[string]struct{}, len(plans))
	for _, plan := range plans {
		plannedKeys[plan.Key] = struct{}{}
	}
	stale := make([]*ent.Chunk, 0)
	for _, current := range existing {
		if _, exists := plannedKeys[knowledgeChunkStableKey(current.Kind, current.Sequence)]; !exists {
			stale = append(stale, current)
		}
	}
	return stale
}

func knowledgeChunkStableKey(kind chunk.Kind, sequence int) string {
	return fmt.Sprintf("%s:%d", kind, sequence)
}

func knowledgeTextHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func knowledgeChunkFingerprints(artifacts []map[string]any) (knowledgebiz.KnowledgeStageFingerprints, bool) {
	for _, artifact := range artifacts {
		if knowledgeString(artifact["type"]) != knowledgeIndexStateArtifact {
			continue
		}
		payload, err := json.Marshal(artifact["fingerprints"])
		if err != nil {
			return knowledgebiz.KnowledgeStageFingerprints{}, false
		}
		var result knowledgebiz.KnowledgeStageFingerprints
		if err := json.Unmarshal(payload, &result); err != nil {
			return knowledgebiz.KnowledgeStageFingerprints{}, false
		}
		return result, result.Vector != "" || result.Graph != "" || result.Media != ""
	}
	return knowledgebiz.KnowledgeStageFingerprints{}, false
}

func replaceKnowledgeChunkFingerprints(
	artifacts []map[string]any,
	fingerprints knowledgebiz.KnowledgeStageFingerprints,
) []map[string]any {
	result := make([]map[string]any, 0, len(artifacts)+1)
	for _, artifact := range artifacts {
		if knowledgeString(artifact["type"]) != knowledgeIndexStateArtifact {
			result = append(result, artifact)
		}
	}
	payload, _ := json.Marshal(fingerprints)
	values := map[string]any{}
	_ = json.Unmarshal(payload, &values)
	return append(result, map[string]any{"type": knowledgeIndexStateArtifact, "fingerprints": values})
}

func knowledgeIndexMetadata(item *ent.KnowledgeItem, current *ent.Chunk) map[string]any {
	metadata := cloneKnowledgeMap(item.CustomMetadata)
	for key, value := range current.Metadata {
		metadata[key] = value
	}
	metadata["item_title"] = item.Title
	metadata["item_kind"] = string(item.Kind)
	metadata["chunk_kind"] = string(current.Kind)
	return metadata
}

func cloneKnowledgeMap(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = item
	}
	return result
}

func knowledgeMap(value any) map[string]any {
	result, _ := value.(map[string]any)
	if result == nil {
		return map[string]any{}
	}
	return result
}

func stableJSONHash(value any) string {
	payload, _ := json.Marshal(value)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func (r *knowledgeRepo) listItemChunks(ctx context.Context, knowledgeID, itemID int64) ([]*ent.Chunk, error) {
	query := r.data.db.Chunk.Query().Where(chunk.KnowledgeIDEQ(knowledgeID), chunk.ItemIDEQ(itemID))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(chunk.TenantIDEQ(tenantID))
	}
	return query.Order(chunk.ByKind(), chunk.BySequence()).All(ctx)
}

func (r *knowledgeRepo) reconcileItemChunks(
	ctx context.Context,
	knowledgePO *ent.Knowledge,
	item *ent.KnowledgeItem,
	existing []*ent.Chunk,
	plans []plannedKnowledgeChunk,
) ([]*ent.Chunk, error) {
	existingByKey := make(map[string]*ent.Chunk, len(existing))
	for _, current := range existing {
		existingByKey[knowledgeChunkStableKey(current.Kind, current.Sequence)] = current
	}
	planned := make([]*ent.Chunk, 0, len(plans))
	idsByKey := make(map[string]int64, len(plans))
	for _, plan := range plans {
		id := int64(0)
		if current := existingByKey[plan.Key]; current != nil {
			id = current.ID
		}
		if id == 0 {
			id = idgen.NextId()
		}
		idsByKey[plan.Key] = id
	}
	for _, plan := range plans {
		current := existingByKey[plan.Key]
		po := &ent.Chunk{
			ID: idsByKey[plan.Key], TenantID: item.TenantID, KnowledgeID: knowledgePO.ID, ItemID: item.ID,
			Kind: plan.Kind, Sequence: plan.Sequence, Content: plan.Content, EmbeddingContent: plan.EmbeddingContent,
			TokenCount: knowledgeinfra.ApproximateTokens(plan.Content), ContentHash: knowledgeTextHash(plan.Content),
			Locator: cloneKnowledgeMap(plan.Locator), Metadata: cloneKnowledgeMap(item.CustomMetadata),
			Artifacts: cloneKnowledgeArtifacts(plan.Artifacts), Enabled: true,
			Status: chunk.StatusPending, CreatorID: item.CreatorID,
		}
		if po.EmbeddingContent == "" {
			po.EmbeddingContent = po.Content
		}
		for key, value := range plan.Metadata {
			po.Metadata[key] = value
		}
		// 零成本档案上下文前缀：仅写入 EmbeddingContent 供向量与词法检索，保持 po.Content 原文展示干净。
		po.EmbeddingContent = buildKnowledgeEmbeddingContent(item, po.EmbeddingContent, po.Locator, po.Metadata)
		if current != nil {
			po.Artifacts = mergePlannedChunkArtifacts(po.Artifacts, current.Artifacts)
			po.HitCount, po.Enabled = current.HitCount, current.Enabled
			po.Status, po.FailReason = current.Status, current.FailReason
		}
		if plan.ParentKey != "" {
			parentID := idsByKey[plan.ParentKey]
			po.ParentID = &parentID
		}
		projectChunkTimeline(po)
		planned = append(planned, po)
	}

	keep := make(map[int64]struct{}, len(planned))
	for _, current := range planned {
		keep[current.ID] = struct{}{}
	}
	stale := make([]int64, 0)
	for _, current := range existing {
		if _, exists := keep[current.ID]; !exists {
			stale = append(stale, current.ID)
		}
	}

	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	rollback := func(err error) ([]*ent.Chunk, error) {
		_ = tx.Rollback()
		return nil, err
	}
	for _, current := range planned {
		if _, exists := existingByKey[knowledgeChunkStableKey(current.Kind, current.Sequence)]; exists {
			builder := tx.Chunk.UpdateOneID(current.ID).
				Where(chunk.TenantIDEQ(item.TenantID), chunk.KnowledgeIDEQ(knowledgePO.ID), chunk.ItemIDEQ(item.ID)).
				SetKind(current.Kind).SetSequence(current.Sequence).SetContent(current.Content).
				SetEmbeddingContent(current.EmbeddingContent).SetTokenCount(current.TokenCount).
				SetContentHash(current.ContentHash).SetLocator(current.Locator).SetMetadata(current.Metadata).
				SetArtifacts(current.Artifacts).SetEnabled(current.Enabled).SetStatus(current.Status).
				SetFailReason(current.FailReason).SetHitCount(current.HitCount)
			if current.TimelineStartMs != nil && current.TimelineEndMs != nil {
				builder.SetTimelineStartMs(*current.TimelineStartMs).SetTimelineEndMs(*current.TimelineEndMs)
			} else {
				builder.ClearTimelineStartMs().ClearTimelineEndMs()
			}
			if current.ParentID != nil {
				builder.SetParentID(*current.ParentID)
			} else {
				builder.ClearParentID()
			}
			if _, err := builder.Save(ctx); err != nil {
				return rollback(err)
			}
			continue
		}
		builder := tx.Chunk.Create().SetID(current.ID).SetTenantID(current.TenantID).
			SetKnowledgeID(current.KnowledgeID).SetItemID(current.ItemID).SetKind(current.Kind).
			SetSequence(current.Sequence).SetContent(current.Content).SetEmbeddingContent(current.EmbeddingContent).
			SetTokenCount(current.TokenCount).SetContentHash(current.ContentHash).SetLocator(current.Locator).
			SetMetadata(current.Metadata).SetArtifacts(current.Artifacts).SetEnabled(current.Enabled).
			SetStatus(current.Status).SetFailReason(current.FailReason).SetHitCount(current.HitCount).
			SetCreatorID(current.CreatorID).SetNillableTimelineStartMs(current.TimelineStartMs).
			SetNillableTimelineEndMs(current.TimelineEndMs)
		if current.ParentID != nil {
			builder.SetParentID(*current.ParentID)
		}
		if _, err := builder.Save(ctx); err != nil {
			return rollback(err)
		}
	}
	if len(stale) > 0 {
		if _, err := tx.Chunk.Delete().Where(
			chunk.IDIn(stale...), chunk.TenantIDEQ(item.TenantID), chunk.KnowledgeIDEQ(knowledgePO.ID), chunk.ItemIDEQ(item.ID),
		).Exec(ctx); err != nil {
			return rollback(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	sort.SliceStable(planned, func(i, j int) bool {
		if planned[i].Kind == chunk.KindParent && planned[j].Kind != chunk.KindParent {
			return true
		}
		if planned[i].Kind != chunk.KindParent && planned[j].Kind == chunk.KindParent {
			return false
		}
		return planned[i].Sequence < planned[j].Sequence
	})
	return planned, nil
}

func mergePlannedChunkArtifacts(planned, existing []map[string]any) []map[string]any {
	result := cloneKnowledgeArtifacts(planned)
	for _, artifact := range existing {
		switch knowledgeString(artifact["type"]) {
		case knowledgeIndexStateArtifact:
			result = append(result, cloneKnowledgeMap(artifact))
		case "document_markdown", "document_asset":
			continue
		default:
			result = append(result, cloneKnowledgeMap(artifact))
		}
	}
	return result
}

// buildKnowledgeEmbeddingContent 为切片构造带零成本档案上下文前缀的检索文本，
// 解决扫描件/OCR碎片/表格跨页等“缺主语、无标题”片段在向量与词法检索中漏召回的问题；
// 该前缀仅写入 EmbeddingContent，绝不修改 chunk.Content 原文。
func buildKnowledgeEmbeddingContent(item *ent.KnowledgeItem, baseContent string, locator, metadata map[string]any) string {
	body := strings.TrimSpace(baseContent)
	if body == "" {
		return ""
	}
	if strings.HasPrefix(body, "[档案:") {
		return body
	}

	parts := make([]string, 0, 4)
	var docName string
	if item != nil {
		docName = strings.TrimSpace(item.Title)
	}
	if docName != "" {
		parts = append(parts, "档案: "+docName)
	}

	section := firstNonEmptyKnowledgeField(
		metadata, locator,
		"section_path", "heading_path", "section", "heading", "chapter", "sheet", "title",
	)
	if section != "" && !strings.EqualFold(section, docName) {
		parts = append(parts, "章节: "+section)
	}

	if loc := formatKnowledgeArchivalLocation(locator); loc != "" {
		parts = append(parts, loc)
	}

	if len(parts) == 0 {
		return body
	}
	return "[" + strings.Join(parts, " | ") + "]\n" + body
}

func firstNonEmptyKnowledgeField(metadata, locator map[string]any, keys ...string) string {
	for _, key := range keys {
		if metadata != nil {
			if s := strings.TrimSpace(knowledgeString(metadata[key])); s != "" {
				return s
			}
		}
		if locator != nil {
			if s := strings.TrimSpace(knowledgeString(locator[key])); s != "" {
				return s
			}
		}
	}
	return ""
}

func formatKnowledgeArchivalLocation(locator map[string]any) string {
	if len(locator) == 0 {
		return ""
	}
	page := knowledgeInt64(locator["page"])
	if page <= 0 {
		page = knowledgeInt64(locator["page_number"])
	}
	pageStart := knowledgeInt64(locator["page_start"])
	pageEnd := knowledgeInt64(locator["page_end"])
	switch {
	case pageStart > 0 && pageEnd > pageStart:
		return fmt.Sprintf("第%d-%d页", pageStart, pageEnd)
	case pageStart > 0:
		return fmt.Sprintf("第%d页", pageStart)
	case page > 0:
		return fmt.Sprintf("第%d页", page)
	}
	if slide := knowledgeInt64(locator["slide"]); slide > 0 {
		return fmt.Sprintf("第%d页幻灯片", slide)
	}
	return ""
}
