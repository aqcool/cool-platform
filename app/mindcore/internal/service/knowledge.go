package service

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

// KnowledgeService exposes only the current knowledge, item and chunk model.
type KnowledgeService struct {
	v1.UnimplementedKnowledgeServiceServer
	uc  *knowledgebiz.KnowledgeUsecase
	log *slog.Logger
}

func NewKnowledgeService(uc *knowledgebiz.KnowledgeUsecase, logger *slog.Logger) *KnowledgeService {
	return &KnowledgeService{uc: uc, log: logger}
}

func (s *KnowledgeService) CreateKnowledge(ctx context.Context, req *v1.CreateKnowledgeRequest) (*v1.Knowledge, error) {
	return s.uc.CreateKnowledge(ctx, req)
}

func (s *KnowledgeService) GetKnowledge(ctx context.Context, req *v1.GetKnowledgeRequest) (*v1.Knowledge, error) {
	return s.uc.GetKnowledge(ctx, req)
}

func (s *KnowledgeService) UpdateKnowledge(ctx context.Context, req *v1.UpdateKnowledgeRequest) (*v1.Knowledge, error) {
	return s.uc.UpdateKnowledge(ctx, req)
}

func (s *KnowledgeService) ListKnowledges(ctx context.Context, req *v1.ListKnowledgesRequest) (*v1.ListKnowledgesResponse, error) {
	return s.uc.ListKnowledges(ctx, req)
}

func (s *KnowledgeService) DeleteKnowledge(ctx context.Context, req *v1.DeleteKnowledgeRequest) (*v1.Knowledge, error) {
	return s.uc.DeleteKnowledge(ctx, req)
}

func (s *KnowledgeService) CreateKnowledgeItem(ctx context.Context, req *v1.CreateKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	return s.uc.CreateKnowledgeItem(ctx, req)
}

func (s *KnowledgeService) GetKnowledgeItem(ctx context.Context, req *v1.GetKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	return s.uc.GetKnowledgeItem(ctx, req)
}

func (s *KnowledgeService) UpdateKnowledgeItem(ctx context.Context, req *v1.UpdateKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	return s.uc.UpdateKnowledgeItem(ctx, req)
}

func (s *KnowledgeService) ListKnowledgeItems(ctx context.Context, req *v1.ListKnowledgeItemsRequest) (*v1.ListKnowledgeItemsResponse, error) {
	return s.uc.ListKnowledgeItems(ctx, req)
}

func (s *KnowledgeService) DeleteKnowledgeItem(ctx context.Context, req *v1.DeleteKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	return s.uc.DeleteKnowledgeItem(ctx, req)
}

func (s *KnowledgeService) UploadKnowledgeItem(ctx context.Context, req *v1.UploadKnowledgeItemRequest) (*v1.KnowledgeItem, error) {
	return s.uc.UploadKnowledgeItem(ctx, req)
}

func (s *KnowledgeService) CreateKnowledgeChunk(ctx context.Context, req *v1.CreateKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.CreateKnowledgeChunk(ctx, req)
}

func (s *KnowledgeService) GetKnowledgeChunk(ctx context.Context, req *v1.GetKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.GetKnowledgeChunk(ctx, req)
}

func (s *KnowledgeService) UpdateKnowledgeChunk(ctx context.Context, req *v1.UpdateKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.UpdateKnowledgeChunk(ctx, req)
}

func (s *KnowledgeService) ListKnowledgeChunks(ctx context.Context, req *v1.ListKnowledgeChunksRequest) (*v1.ListKnowledgeChunksResponse, error) {
	return s.uc.ListKnowledgeChunks(ctx, req)
}

func (s *KnowledgeService) DeleteKnowledgeChunk(ctx context.Context, req *v1.DeleteKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.DeleteKnowledgeChunk(ctx, req)
}

// UploadKnowledgeItemHTTP accepts the canonical multipart upload contract.
// The body is streamed into the current item API; no document compatibility
// endpoint or JSON/base64 upload shape is retained.
func (s *KnowledgeService) UploadKnowledgeItemHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		http.Error(w, "multipart/form-data required", http.StatusUnsupportedMediaType)
		return
	}
	if err := r.ParseMultipartForm(512 << 20); err != nil {
		http.Error(w, "invalid multipart body", http.StatusBadRequest)
		return
	}
	knowledgeID, err := strconv.ParseInt(r.FormValue("knowledge_id"), 10, 64)
	if err != nil || knowledgeID <= 0 {
		http.Error(w, "invalid knowledge_id", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = header.Filename
	}
	mimeType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	var metadata *structpb.Struct
	if raw := strings.TrimSpace(r.FormValue("custom_metadata")); raw != "" {
		var value map[string]any
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			http.Error(w, "invalid custom_metadata", http.StatusBadRequest)
			return
		}
		metadata, err = structpb.NewStruct(value)
		if err != nil {
			http.Error(w, "invalid custom_metadata", http.StatusBadRequest)
			return
		}
	}
	item, err := s.uc.UploadKnowledgeItem(r.Context(), &v1.UploadKnowledgeItemRequest{
		KnowledgeId:    knowledgeID,
		Kind:           strings.TrimSpace(r.FormValue("kind")),
		Title:          title,
		MimeType:       mimeType,
		Content:        content,
		CustomMetadata: metadata,
	})
	if err != nil {
		s.log.Error("upload knowledge item", "knowledge_id", knowledgeID, "err", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	payload, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(item)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

// DownloadKnowledgeObjectHTTP 提供按租户隔离的知识库原始/解析对象流式读取：GET /v1/knowledge/object?key=...
func (s *KnowledgeService) DownloadKnowledgeObjectHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		khttp.DefaultErrorEncoder(w, r, errors.New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))
		return
	}
	objectKey := r.URL.Query().Get("key")
	rc, contentType, err := s.uc.GetKnowledgeObject(r.Context(), objectKey)
	if err != nil {
		khttp.DefaultErrorEncoder(w, r, err)
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(w, rc)
}
