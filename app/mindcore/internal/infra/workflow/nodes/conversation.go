package nodes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

func resolveConversationID(execCtx *execute.Context, node *graph.Node) (int64, error) {
	varName := execute.DataString(node.Data, "conversation_id_variable")
	if varName == "" {
		varName = "conversation_id"
	}
	if id, ok := execute.DataInt64(node.Data, "conversation_id"); ok && id > 0 {
		return id, nil
	}
	if v, ok := execCtx.Get(varName); ok {
		if id, ok := toInt64(v); ok {
			return id, nil
		}
	}
	if s := execCtx.GetString(varName); s != "" {
		var id int64
		if _, err := fmt.Sscan(s, &id); err == nil && id > 0 {
			return id, nil
		}
	}
	return 0, fmt.Errorf("conversation id not found in variable %q", varName)
}

// CreateConversationExecutor opens a new conversation.
type CreateConversationExecutor struct{}

func (CreateConversationExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Conversation == nil {
		return nil, fmt.Errorf("create_conversation: provider not configured")
	}
	agentID, _ := execute.DataInt64(node.Data, "agent_id")
	if agentID == 0 {
		if v, ok := execCtx.Get("agent_id"); ok {
			agentID, _ = toInt64(v)
		}
	}
	workflowID, _ := execute.DataInt64(node.Data, "workflow_id")
	if workflowID == 0 {
		if v, ok := execCtx.Get("workflow_id"); ok {
			workflowID, _ = toInt64(v)
		}
	}
	title := execCtx.Substitute(execute.DataString(node.Data, "title"))
	id, err := deps.Providers.Conversation.Create(ctx, agentID, workflowID, title)
	if err != nil {
		return nil, err
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "conversation_id"
	}
	execCtx.Set(outVar, id)
	execCtx.Set("conversation_id", id)
	return &Result{}, nil
}

// ConversationHistoryExecutor loads recent messages into a variable.
type ConversationHistoryExecutor struct{}

func (ConversationHistoryExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Conversation == nil {
		return nil, fmt.Errorf("conversation_history: provider not configured")
	}
	convID, err := resolveConversationID(execCtx, node)
	if err != nil {
		return nil, err
	}
	limit := 20
	if l, ok := node.Data["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}
	msgs, err := deps.Providers.Conversation.ListMessages(ctx, convID, limit)
	if err != nil {
		return nil, err
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "conversation_history"
	}
	execCtx.Set(outVar, msgs)
	b, _ := json.Marshal(msgs)
	execCtx.Set(outVar+"_json", string(b))
	return &Result{}, nil
}

// ClearConversationHistoryExecutor deletes all messages in a conversation.
type ClearConversationHistoryExecutor struct{}

func (ClearConversationHistoryExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Conversation == nil {
		return nil, fmt.Errorf("clear_conversation_history: provider not configured")
	}
	convID, err := resolveConversationID(execCtx, node)
	if err != nil {
		return nil, err
	}
	if err := deps.Providers.Conversation.ClearHistory(ctx, convID); err != nil {
		return nil, err
	}
	return &Result{}, nil
}

// CreateMessageExecutor appends a message to a conversation.
type CreateMessageExecutor struct{}

func (CreateMessageExecutor) Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error) {
	if deps.Providers == nil || deps.Providers.Conversation == nil {
		return nil, fmt.Errorf("create_message: provider not configured")
	}
	convID, err := resolveConversationID(execCtx, node)
	if err != nil {
		return nil, err
	}
	role := execute.DataString(node.Data, "role")
	if role == "" {
		role = "assistant"
	}
	contentVar := execute.DataString(node.Data, "content_variable")
	if contentVar == "" {
		contentVar = "content"
	}
	content := execCtx.GetString(contentVar)
	if content == "" {
		content = execCtx.Substitute(execute.DataString(node.Data, "content"))
	}
	msgID, err := deps.Providers.Conversation.AppendMessage(ctx, convID, role, content)
	if err != nil {
		return nil, err
	}
	outVar := execute.DataString(node.Data, "output_variable")
	if outVar == "" {
		outVar = "message_id"
	}
	execCtx.Set(outVar, msgID)
	return &Result{}, nil
}
