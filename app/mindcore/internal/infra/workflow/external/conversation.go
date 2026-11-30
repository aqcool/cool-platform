package external

import "context"

// ChatMessage is a simplified message for workflow history nodes.
type ChatMessage struct {
	ID      int64  `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Conversation provides session operations for workflow nodes.
type Conversation interface {
	Create(ctx context.Context, agentID, workflowID int64, title string) (int64, error)
	ListMessages(ctx context.Context, conversationID int64, limit int) ([]ChatMessage, error)
	ClearHistory(ctx context.Context, conversationID int64) error
	AppendMessage(ctx context.Context, conversationID int64, role, content string) (int64, error)
}
