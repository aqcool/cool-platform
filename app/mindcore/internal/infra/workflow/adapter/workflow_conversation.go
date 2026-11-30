package adapter

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/pkg/auth"
)

type workflowConversation struct {
	convRepo biz.ConversationRepo
	msgRepo  biz.MessageRepo
	tenantID TenantIDFromContext
}

func newWorkflowConversation(convRepo biz.ConversationRepo, msgRepo biz.MessageRepo, tenantID TenantIDFromContext) external.Conversation {
	return &workflowConversation{convRepo: convRepo, msgRepo: msgRepo, tenantID: tenantID}
}

func (c *workflowConversation) Create(ctx context.Context, agentID, workflowID int64, title string) (int64, error) {
	tenantID := c.tenantID(ctx)
	userID := ""
	if actor, ok := auth.FromContext(ctx); ok {
		tenantID = actor.TenantID
		userID = fmt.Sprintf("%d", actor.UserID)
	}
	conv := &ent.Conversation{
		TenantID:   tenantID,
		UserID:     userID,
		AgentID:    agentID,
		WorkflowID: workflowID,
		Title:      title,
		Status:     1,
	}
	if title == "" {
		conv.Title = "workflow session"
	}
	created, err := c.convRepo.CreateConversation(ctx, conv)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

func (c *workflowConversation) ListMessages(ctx context.Context, conversationID int64, limit int) ([]external.ChatMessage, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	msgs, err := c.msgRepo.ListMessages(ctx, conversationID, biz.ListLimit(limit))
	if err != nil {
		return nil, err
	}
	out := make([]external.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, external.ChatMessage{
			ID:      m.ID,
			Role:    m.Role,
			Content: m.Content,
		})
	}
	return out, nil
}

func (c *workflowConversation) ClearHistory(ctx context.Context, conversationID int64) error {
	return c.msgRepo.DeleteByConversationID(ctx, conversationID)
}

func (c *workflowConversation) AppendMessage(ctx context.Context, conversationID int64, role, content string) (int64, error) {
	if role == "" {
		role = "assistant"
	}
	tenantID := c.tenantID(ctx)
	msg := &ent.Message{
		TenantID:       tenantID,
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		ContentType:    "1",
	}
	created, err := c.msgRepo.CreateMessage(ctx, msg)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}
