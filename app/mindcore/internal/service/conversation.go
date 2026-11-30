package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// ConversationService is the conversation service.
type ConversationService struct {
	v1.UnimplementedConversationServiceServer

	uc  *biz.ConversationUsecase
	log *log.Helper
}

// NewConversationService new a ConversationService.
func NewConversationService(uc *biz.ConversationUsecase, logger log.Logger) *ConversationService {
	return &ConversationService{uc: uc, log: log.NewHelper(logger)}
}

func (s *ConversationService) CreateConversation(ctx context.Context, req *v1.CreateConversationRequest) (*v1.Conversation, error) {
	return s.uc.CreateConversation(ctx, req)
}

func (s *ConversationService) GetConversation(ctx context.Context, req *v1.GetConversationRequest) (*v1.Conversation, error) {
	return s.uc.GetConversation(ctx, req)
}

func (s *ConversationService) UpdateConversation(ctx context.Context, req *v1.UpdateConversationRequest) (*v1.Conversation, error) {
	return s.uc.UpdateConversation(ctx, req)
}

func (s *ConversationService) ListConversations(ctx context.Context, req *v1.ListConversationsRequest) (*v1.ListConversationsResponse, error) {
	return s.uc.ListConversations(ctx, req)
}

func (s *ConversationService) DeleteConversation(ctx context.Context, req *v1.DeleteConversationRequest) (*v1.Conversation, error) {
	return s.uc.DeleteConversation(ctx, req)
}

func (s *ConversationService) SendMessage(ctx context.Context, req *v1.SendMessageRequest) (*v1.SendMessageResponse, error) {
	return s.uc.SendMessageForService(ctx, req)
}

func (s *ConversationService) ListMessages(ctx context.Context, req *v1.ListMessagesRequest) (*v1.ListMessagesResponse, error) {
	return s.uc.ListMessages(ctx, req)
}

// sendMessageStreamRequest is the request body for the SSE streaming endpoint.
type sendMessageStreamRequest struct {
	Content        string `json:"content"`
	ContentType    string `json:"content_type"`
	Model          string `json:"model"`
	Think          bool   `json:"think"`
	Search         bool   `json:"search"`
	KnowledgeBases []int  `json:"knowledge_bases"`
	Type           string `json:"type"`
}

// sseResponseData matches the frontend's BackendSSEResponse format.
type sseResponseData struct {
	ID      string             `json:"id"`
	Type    string             `json:"type"`
	Content sseResponseContent `json:"content"`
}

type sseResponseContent struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// SendMessageSSE handles SSE streaming for chat messages.
// It uses eino's StreamReader to consume LLM stream events directly.
func (s *ConversationService) SendMessageSSE(w http.ResponseWriter, r *http.Request) {
	// Extract conversation_id from query parameter: /v1/conversation/messages/stream?id=xxx
	conversationIDStr := r.URL.Query().Get("id")
	if conversationIDStr == "" {
		http.Error(w, "missing conversation_id", http.StatusBadRequest)
		return
	}
	conversationID, err := strconv.ParseInt(conversationIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid conversation_id", http.StatusBadRequest)
		return
	}

	// Parse request body
	var req sendMessageStreamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Content == "" {
		http.Error(w, "content is required", http.StatusBadRequest)
		return
	}
	if req.ContentType == "" {
		req.ContentType = "text"
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering

	// Flush headers
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	eventCh := make(chan biz.StreamEvent)
	go func() {
		_ = s.uc.SendMessageStreamToChannel(r.Context(), conversationID, req.Content, req.ContentType, eventCh)
	}()

	sentComplete := false
	for event := range eventCh {
		// Check if client disconnected
		select {
		case <-r.Context().Done():
			return
		default:
		}

		if event.Type == "complete" {
			sendSSEComplete(w)
			sentComplete = true
			continue
		}

		sseData := sseResponseData{
			ID:   fmt.Sprintf("conversation-%d", conversationID),
			Type: event.Type,
			Content: sseResponseContent{
				Type:    "text",
				Message: event.Content,
			},
		}
		sendSSEEvent(w, event.Type, sseData)
	}

	if !sentComplete {
		sendSSEComplete(w)
	}
}

// sendSSEEvent writes a single SSE event.
func sendSSEEvent(w http.ResponseWriter, eventType string, data any) {
	jsonBytes, _ := json.Marshal(data)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, string(jsonBytes))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// sendSSEComplete sends the final [DONE] event.
func sendSSEComplete(w http.ResponseWriter) {
	fmt.Fprintf(w, "event: complete\ndata: [DONE]\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *ConversationService) ClearConversation(ctx context.Context, req *v1.ClearConversationRequest) (*v1.ClearConversationResponse, error) {
	return s.uc.ClearConversationForService(ctx, req)
}