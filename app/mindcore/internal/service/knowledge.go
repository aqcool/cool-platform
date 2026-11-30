package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// KnowledgeService is the knowledge service.
type KnowledgeService struct {
	v1.UnimplementedKnowledgeServiceServer

	uc  *biz.KnowledgeUsecase
	log *log.Helper
}

// NewKnowledgeService new a KnowledgeService.
func NewKnowledgeService(uc *biz.KnowledgeUsecase, logger log.Logger) *KnowledgeService {
	return &KnowledgeService{uc: uc, log: log.NewHelper(logger)}
}

// Knowledge CRUD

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

// Document operations

func (s *KnowledgeService) CreateKnowledgeDocument(ctx context.Context, req *v1.CreateKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	return s.uc.CreateKnowledgeDocument(ctx, req)
}

func (s *KnowledgeService) ListKnowledgeDocuments(ctx context.Context, req *v1.ListKnowledgeDocumentsRequest) (*v1.ListKnowledgeDocumentsResponse, error) {
	return s.uc.ListKnowledgeDocuments(ctx, req)
}

func (s *KnowledgeService) DeleteKnowledgeDocument(ctx context.Context, req *v1.DeleteKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	return s.uc.DeleteKnowledgeDocument(ctx, req)
}

func (s *KnowledgeService) GetKnowledgeDocument(ctx context.Context, req *v1.GetKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	return s.uc.GetKnowledgeDocument(ctx, req)
}

func (s *KnowledgeService) GetDocument(ctx context.Context, req *v1.GetDocumentRequest) (*v1.KnowledgeDocument, error) {
	return s.uc.GetDocument(ctx, req)
}

// Chunk operations

func (s *KnowledgeService) ListKnowledgeChunks(ctx context.Context, req *v1.ListKnowledgeChunksRequest) (*v1.ListKnowledgeChunksResponse, error) {
	return s.uc.ListKnowledgeChunks(ctx, req)
}

func (s *KnowledgeService) UpdateKnowledgeChunk(ctx context.Context, req *v1.UpdateKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.UpdateKnowledgeChunk(ctx, req)
}

// UploadKnowledgeDocument uploads a document and triggers parsing.
// The HTTP multipart endpoint is registered manually in server/http.go.
func (s *KnowledgeService) UploadKnowledgeDocument(ctx context.Context, req *v1.UploadKnowledgeDocumentRequest) (*v1.KnowledgeDocument, error) {
	doc, err := s.uc.UploadAndProcessDocument(ctx, req.KnowledgeId, req.Name, req.MimeType, bytes.NewReader(req.Content))
	if err != nil {
		return nil, err
	}
	return s.uc.GetKnowledgeDocument(ctx, &v1.GetKnowledgeDocumentRequest{DocumentId: doc.ID})
}

// UploadKnowledgeDocumentHTTP handles multipart file upload via HTTP.
func (s *KnowledgeService) UploadKnowledgeDocumentHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		var req v1.UploadKnowledgeDocumentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "failed to parse json body: "+err.Error(), http.StatusBadRequest)
			return
		}
		if req.KnowledgeId == 0 {
			http.Error(w, "missing knowledge_id", http.StatusBadRequest)
			return
		}
		doc, err := s.UploadKnowledgeDocument(r.Context(), &req)
		if err != nil {
			http.Error(w, "upload failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeKnowledgeDocumentJSON(w, doc)
		return
	}

	// Parse multipart form (max 32MB)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get knowledge_id from form-data or query parameter
	knowledgeIDStr := r.FormValue("knowledge_id")
	if knowledgeIDStr == "" {
		knowledgeIDStr = r.URL.Query().Get("knowledge_id")
	}
	if knowledgeIDStr == "" {
		http.Error(w, "missing knowledge_id", http.StatusBadRequest)
		return
	}
	knowledgeID, err := strconv.ParseInt(knowledgeIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid knowledge_id", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "failed to get file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	name := r.FormValue("name")
	if name == "" {
		name = header.Filename
	}

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file: "+err.Error(), http.StatusBadRequest)
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "text/plain"
	}

	doc, err := s.uc.UploadAndProcessDocument(r.Context(), knowledgeID, name, mimeType, bytes.NewReader(content))
	if err != nil {
		http.Error(w, "upload failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pbDoc, err := s.uc.GetKnowledgeDocument(r.Context(), &v1.GetKnowledgeDocumentRequest{
		KnowledgeId: knowledgeID,
		DocumentId:  doc.ID,
	})
	if err != nil {
		pbDoc, err = s.uc.GetDocument(r.Context(), &v1.GetDocumentRequest{Id: doc.ID})
	}
	if err != nil || pbDoc == nil {
		msg := "upload ok but failed to load document"
		if err != nil {
			msg += ": " + err.Error()
		}
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}
	writeKnowledgeDocumentJSON(w, pbDoc)
}

func writeKnowledgeDocumentJSON(w http.ResponseWriter, pb *v1.KnowledgeDocument) {
	if pb == nil {
		http.Error(w, "document not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resp := map[string]any{
		"id":           pb.Id,
		"tenant_id":    pb.TenantId,
		"knowledge_id": pb.KnowledgeId,
		"name":         pb.Name,
		"source_uri":   pb.SourceUri,
		"mime_type":    pb.MimeType,
		"status":       pb.Status,
		"parse_status": pb.ParseStatus,
		"chunk_count":  pb.ChunkCount,
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *KnowledgeService) GetDocumentProgress(ctx context.Context, req *v1.GetDocumentProgressRequest) (*v1.GetDocumentProgressResponse, error) {
	return s.uc.GetDocumentProgressForService(ctx, req)
}

func (s *KnowledgeService) CreateKnowledgeChunk(ctx context.Context, req *v1.CreateKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.CreateKnowledgeChunkForService(ctx, req)
}

func (s *KnowledgeService) DeleteKnowledgeChunk(ctx context.Context, req *v1.DeleteKnowledgeChunkRequest) (*v1.Chunk, error) {
	return s.uc.DeleteKnowledgeChunkForService(ctx, req)
}

// DocumentReview

func (s *KnowledgeService) CreateDocumentReview(ctx context.Context, req *v1.CreateDocumentReviewRequest) (*v1.DocumentReview, error) {
	return s.uc.CreateDocumentReviewForService(ctx, req)
}

func (s *KnowledgeService) GetDocumentReview(ctx context.Context, req *v1.GetDocumentReviewRequest) (*v1.DocumentReview, error) {
	return s.uc.GetDocumentReviewForService(ctx, req)
}

func (s *KnowledgeService) SaveDocumentReview(ctx context.Context, req *v1.SaveDocumentReviewRequest) (*v1.DocumentReview, error) {
	return s.uc.SaveDocumentReviewForService(ctx, req)
}

// Embedding Status

func (s *KnowledgeService) UpdateChunkEmbeddingStatus(ctx context.Context, req *v1.UpdateChunkEmbeddingStatusRequest) (*v1.Chunk, error) {
	return s.uc.UpdateChunkEmbeddingStatusForService(ctx, req)
}