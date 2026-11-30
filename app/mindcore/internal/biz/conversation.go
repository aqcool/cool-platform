package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ConversationRepo is a Conversation repo.
type ConversationRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Conversation, error)
	ListConversations(ctx context.Context, opts ...ListOption) ([]*ent.Conversation, error)
	CountConversations(ctx context.Context, opts ListOptions) (int, error)
	CreateConversation(ctx context.Context, conv *ent.Conversation) (*ent.Conversation, error)
	UpdateConversation(ctx context.Context, conv *ent.Conversation) (*ent.Conversation, error)
	DeleteConversation(ctx context.Context, id int64) error
}

// MessageRepo is a Message repo.
type MessageRepo interface {
	ListMessages(ctx context.Context, conversationID int64, opts ...ListOption) ([]*ent.Message, error)
	CountMessages(ctx context.Context, conversationID int64, opts ListOptions) (int, error)
	CreateMessage(ctx context.Context, msg *ent.Message) (*ent.Message, error)
	DeleteByConversationID(ctx context.Context, conversationID int64) error
}

// ConversationUsecase is a Conversation usecase.
type ConversationUsecase struct {
	conversationRepo ConversationRepo
	messageRepo      MessageRepo
	workflowRepo     WorkflowRepo
	appRepo          AppRepo
	agentRepo        AgentRepo
	agentVersionRepo AgentVersionRepo
	engine           Engine
	log              *log.Helper
}

// NewConversationUsecase new a Conversation usecase.
func NewConversationUsecase(
	conversationRepo ConversationRepo,
	messageRepo MessageRepo,
	workflowRepo WorkflowRepo,
	appRepo AppRepo,
	agentRepo AgentRepo,
	agentVersionRepo AgentVersionRepo,
	engine Engine,
	logger log.Logger,
) *ConversationUsecase {
	return &ConversationUsecase{
		conversationRepo: conversationRepo,
		messageRepo:      messageRepo,
		workflowRepo:     workflowRepo,
		appRepo:          appRepo,
		agentRepo:        agentRepo,
		agentVersionRepo: agentVersionRepo,
		engine:           engine,
		log:              log.NewHelper(logger),
	}
}

// StreamEvent represents an event sent during streaming message execution.
type StreamEvent = workflow.StreamEvent

// SendMessageStream sends a message and returns a StreamReader for consuming stream events.
func (uc *ConversationUsecase) SendMessageStream(ctx context.Context, conversationID int64, content, contentType string) (int64, *workflow.StreamReader, error) {
	// Create user message
	_, err := uc.messageRepo.CreateMessage(ctx, &ent.Message{
		ConversationID: conversationID,
		Role:           "user",
		ContentType:    contentType,
		Content:        content,
	})
	if err != nil {
		return 0, nil, err
	}

	// Find the workflow associated with this conversation
	workflowID, err := uc.findWorkflowForConversation(ctx, conversationID)
	if err != nil || workflowID == 0 {
		uc.log.Warnf("no workflow found for conversation %d: %v", conversationID, err)
		return 0, nil, fmt.Errorf("此会话未关联应用或智能体，无法执行对话。请先创建应用或智能体，并配置工作流")
	}

	// Get the latest published version
	version, err := uc.workflowRepo.FindLatestVersion(ctx, workflowID)
	if err != nil {
		uc.log.Errorf("find latest version for workflow %d: %v", workflowID, err)
		return 0, nil, fmt.Errorf("failed to find workflow version")
	}

	// Parse version string to int (e.g., "v1" -> 1)
	versionNum := 1
	if len(version.Version) > 1 && version.Version[0] == 'v' {
		fmt.Sscanf(version.Version[1:], "%d", &versionNum)
	}

	// Run workflow in streaming mode
	agentID := uc.getAgentIDForConversation(ctx, conversationID)
	runID, streamReader, err := uc.engine.RunWorkflowStream(ctx, workflowID, versionNum, version.Canvas, content, "conversation", conversationID, agentID)
	if err != nil {
		uc.log.Errorf("run workflow stream %d: %v", workflowID, err)
		return 0, nil, err
	}

	return runID, streamReader, nil
}

// SendMessageStreamToChannel sends a message and writes stream events to the provided channel.
// This is a convenience wrapper for compatibility with the SSE handler.
func (uc *ConversationUsecase) SendMessageStreamToChannel(ctx context.Context, conversationID int64, content, contentType string, eventCh chan<- StreamEvent) error {
	_, streamReader, err := uc.SendMessageStream(ctx, conversationID, content, contentType)
	if err != nil {
		eventCh <- StreamEvent{Type: "error", Content: err.Error()}
		close(eventCh)
		return err
	}
	if streamReader == nil {
		close(eventCh)
		return nil
	}
	defer streamReader.Close()

	var streamErr error

	// Read events from StreamReader and send to channel
	for {
		event, recvErr := streamReader.Recv()
		if event != nil {
			select {
			case <-ctx.Done():
				close(eventCh)
				return ctx.Err()
			case eventCh <- *event:
			}
		}
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil && event == nil {
			streamErr = recvErr
			break
		}
	}

	_, finalizeErr := streamReader.Finalize(ctx, streamErr)
	if finalizeErr != nil {
		streamErr = finalizeErr
	}

	// After streaming completes, persist the assistant message.
	assistantContent := streamReader.FullContent()
	if assistantContent != "" {
		_, createErr := uc.messageRepo.CreateMessage(ctx, &ent.Message{
			ConversationID: conversationID,
			Role:           "assistant",
			ContentType:    "text",
			Content:        assistantContent,
		})
		if createErr != nil {
			uc.log.Errorf("create assistant message: %v", createErr)
		}
	}

	close(eventCh)
	return nil
}

// SendMessage sends a message in a conversation and triggers workflow execution.
func (uc *ConversationUsecase) SendMessage(ctx context.Context, conversationID int64, content, contentType string) (*ent.Message, *ent.Message, int64, error) {
	// Create user message
	userMsg, err := uc.messageRepo.CreateMessage(ctx, &ent.Message{
		ConversationID: conversationID,
		Role:           "user",
		ContentType:    contentType,
		Content:        content,
	})
	if err != nil {
		return nil, nil, 0, err
	}

	// Find the workflow associated with this conversation
	workflowID, err := uc.findWorkflowForConversation(ctx, conversationID)
	if err != nil || workflowID == 0 {
		// No workflow found — return user message without AI response
		uc.log.Warnf("no workflow found for conversation %d: %v", conversationID, err)
		return userMsg, nil, 0, nil
	}

	// Get the latest published version
	version, err := uc.workflowRepo.FindLatestVersion(ctx, workflowID)
	if err != nil {
		uc.log.Errorf("find latest version for workflow %d: %v", workflowID, err)
		return userMsg, nil, 0, nil
	}

	// Parse version string to int
	versionNum := 1
	if len(version.Version) > 1 && version.Version[0] == 'v' {
		fmt.Sscanf(version.Version[1:], "%d", &versionNum)
	}

	// Execute workflow via engine
	agentID := uc.getAgentIDForConversation(ctx, conversationID)
	runID, outputJSON, err := uc.engine.RunWorkflow(ctx, workflowID, versionNum, version.Canvas, content, "conversation", conversationID, agentID)
	if err != nil {
		uc.log.Errorf("run workflow %d: %v", workflowID, err)
		return userMsg, nil, runID, nil
	}

	// Extract assistant message content from output
	assistantContent := extractAssistantContent(outputJSON)

	// Create assistant message
	assistantMsg, err := uc.messageRepo.CreateMessage(ctx, &ent.Message{
		ConversationID: conversationID,
		Role:           "assistant",
		ContentType:    "text",
		Content:        assistantContent,
	})
	if err != nil {
		uc.log.Errorf("create assistant message: %v", err)
		return userMsg, nil, runID, nil
	}

	return userMsg, assistantMsg, runID, nil
}

// findWorkflowForConversation finds the workflow ID associated with a conversation.
func (uc *ConversationUsecase) findWorkflowForConversation(ctx context.Context, conversationID int64) (int64, error) {
	conv, err := uc.conversationRepo.FindByID(ctx, conversationID)
	if err != nil {
		return 0, err
	}

	// Check direct workflow_id first (对话流)
	if conv.WorkflowID > 0 {
		return conv.WorkflowID, nil
	}

	// Check App
	if conv.AppID > 0 {
		app, err := uc.appRepo.FindByID(ctx, conv.AppID)
		if err == nil && app.DefaultWorkflowID != nil && *app.DefaultWorkflowID > 0 {
			return *app.DefaultWorkflowID, nil
		}
	}

	// Check Agent (prefer published version snapshot when agent is online)
	if conv.AgentID > 0 {
		agent, err := uc.agentRepo.FindByID(ctx, conv.AgentID)
		if err != nil {
			return 0, err
		}
		if agent.Status == 2 && uc.agentVersionRepo != nil {
			if ver, verr := uc.agentVersionRepo.FindLatestPublishedByAgentID(ctx, conv.AgentID); verr == nil && ver != nil {
				if cfg, cerr := decodeAgentVersionConfig(ver.ConfigJSON); cerr == nil && cfg.WorkflowID != nil && *cfg.WorkflowID > 0 {
					return *cfg.WorkflowID, nil
				}
			}
		}
		if agent.WorkflowID != nil && *agent.WorkflowID > 0 {
			return *agent.WorkflowID, nil
		}
	}

	return 0, nil
}

// getAgentIDForConversation returns the agent ID associated with a conversation.
func (uc *ConversationUsecase) getAgentIDForConversation(ctx context.Context, conversationID int64) int64 {
	conv, err := uc.conversationRepo.FindByID(ctx, conversationID)
	if err != nil {
		return 0
	}
	return conv.AgentID
}

// extractAssistantContent extracts the assistant response from workflow output JSON.
func extractAssistantContent(outputJSON string) string {
	if outputJSON == "" {
		return ""
	}
	var output map[string]any
	if err := json.Unmarshal([]byte(outputJSON), &output); err != nil {
		return outputJSON
	}
	// Try common output keys
	for _, key := range []string{"answer", "result", "content", "output"} {
		if v, ok := output[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	// Fallback: return the whole output as string
	return outputJSON
}

// ClearConversation clears all messages in a conversation.
func (uc *ConversationUsecase) ClearConversation(ctx context.Context, conversationID int64) (int64, error) {
	// Use current timestamp as section boundary
	sectionID := time.Now().UnixMilli()

	if err := uc.messageRepo.DeleteByConversationID(ctx, conversationID); err != nil {
		return 0, err
	}

	return sectionID, nil
}

// Service layer methods

func (uc *ConversationUsecase) CreateConversation(ctx context.Context, req *v1.CreateConversationRequest) (*v1.Conversation, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv := &ent.Conversation{
		TenantID: actor.TenantID,
		UserID:   fmt.Sprintf("%d", actor.UserID),
		Status:   1, // active
	}

	if req.AppId > 0 {
		conv.AppID = req.AppId
	}
	if req.AgentId > 0 {
		conv.AgentID = req.AgentId
	}
	if req.WorkflowId > 0 {
		conv.WorkflowID = req.WorkflowId
	}
	if req.Title != "" {
		conv.Title = req.Title
	}
	if req.ContextJson != "" {
		conv.ContextJSON = req.ContextJson
	}

	created, err := uc.conversationRepo.CreateConversation(ctx, conv)
	if err != nil {
		return nil, err
	}

	return convertConversationToProto(created), nil
}

func (uc *ConversationUsecase) GetConversation(ctx context.Context, req *v1.GetConversationRequest) (*v1.Conversation, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.conversationRepo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if conv.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	return convertConversationToProto(conv), nil
}

func (uc *ConversationUsecase) UpdateConversation(ctx context.Context, req *v1.UpdateConversationRequest) (*v1.Conversation, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.conversationRepo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.ContextJson != nil {
		existing.ContextJSON = *req.ContextJson
	}

	updated, err := uc.conversationRepo.UpdateConversation(ctx, existing)
	if err != nil {
		return nil, err
	}

	return convertConversationToProto(updated), nil
}

func (uc *ConversationUsecase) ListConversations(ctx context.Context, req *v1.ListConversationsRequest) (*v1.ListConversationsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// Normalize pagination
	if req.Page < 1 {
		req.Page = 1
	}

	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("title", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("app_id", filtering.TypeInt),
		filtering.DeclareIdent("agent_id", filtering.TypeInt),
		filtering.DeclareIdent("workflow_id", filtering.TypeInt),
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

	convs, err := uc.conversationRepo.ListConversations(ctx, opts...)
	if err != nil {
		return nil, err
	}

	// Filter by tenant
	filtered := make([]*ent.Conversation, 0)
	for _, c := range convs {
		if c.TenantID == actor.TenantID {
			filtered = append(filtered, c)
		}
	}

	total, err := uc.conversationRepo.CountConversations(ctx, ListOptions{Filter: filter})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Conversation, 0, len(filtered))
	for _, c := range filtered {
		items = append(items, convertConversationToProto(c))
	}

	return &v1.ListConversationsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *ConversationUsecase) DeleteConversation(ctx context.Context, req *v1.DeleteConversationRequest) (*v1.Conversation, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.conversationRepo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if conv.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	if err := uc.conversationRepo.DeleteConversation(ctx, req.Id); err != nil {
		return nil, err
	}

	conv.Status = 3 // deleted
	return convertConversationToProto(conv), nil
}

func (uc *ConversationUsecase) SendMessageForService(ctx context.Context, req *v1.SendMessageRequest) (*v1.SendMessageResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.conversationRepo.FindByID(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if conv.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	userMsg, assistantMsg, runID, err := uc.SendMessage(ctx, req.ConversationId, req.Content, req.ContentType)
	if err != nil {
		return nil, err
	}

	resp := &v1.SendMessageResponse{RunId: runID}
	if userMsg != nil {
		resp.UserMessage = convertMessageToProto(userMsg)
	}
	if assistantMsg != nil {
		resp.AssistantMessage = convertMessageToProto(assistantMsg)
	}

	return resp, nil
}

func (uc *ConversationUsecase) ListMessages(ctx context.Context, req *v1.ListMessagesRequest) (*v1.ListMessagesResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.conversationRepo.FindByID(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if conv.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	// Normalize pagination
	if req.Page < 1 {
		req.Page = 1
	}

	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}
	opts = append(opts, ListOrderBy(orderBy))

	messages, err := uc.messageRepo.ListMessages(ctx, req.ConversationId, opts...)
	if err != nil {
		return nil, err
	}

	total, err := uc.messageRepo.CountMessages(ctx, req.ConversationId, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Message, 0, len(messages))
	for _, m := range messages {
		items = append(items, convertMessageToProto(m))
	}

	return &v1.ListMessagesResponse{Items: items, Total: int32(total)}, nil
}

func (uc *ConversationUsecase) ClearConversationForService(ctx context.Context, req *v1.ClearConversationRequest) (*v1.ClearConversationResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.conversationRepo.FindByID(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	// Verify tenant access
	if conv.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	newSectionID, err := uc.ClearConversation(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	return &v1.ClearConversationResponse{
		ConversationId: req.ConversationId,
		NewSectionId:   newSectionID,
	}, nil
}

// Type conversion functions

func convertConversationToProto(m *ent.Conversation) *v1.Conversation {
	// Parse UserID string to int64
	var userID int64
	fmt.Sscanf(m.UserID, "%d", &userID)

	c := &v1.Conversation{
		Id:          m.ID,
		TenantId:    m.TenantID,
		UserId:      userID,
		Title:       m.Title,
		Status:      int32(m.Status),
		ContextJson: m.ContextJSON,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
		AppId:       m.AppID,
		AgentId:     m.AgentID,
		WorkflowId:  m.WorkflowID,
	}
	return c
}

func convertMessageToProto(m *ent.Message) *v1.Message {
	return &v1.Message{
		Id:             m.ID,
		TenantId:       m.TenantID,
		ConversationId: m.ConversationID,
		Role:           m.Role,
		Content:        m.Content,
		ToolCallJson:   m.ToolCallJSON,
		TokenUsageJson: m.TokenUsageJSON,
		CreatedAt:      timestamppb.New(m.CreatedAt),
	}
}