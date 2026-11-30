package biz

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
)

const (
	EventNewMessage      = "new_message"
	EventTyping          = "typing"
	EventPresenceUpdate  = "presence_update"
	EventMessageRecalled = "message_recalled"
	EventMessageEdited   = "message_edited"
	EventReadReceipt     = "read_receipt"
)

func (uc *ImUsecase) publishMessageEvent(ctx context.Context, channel string, data interface{}) error {
	if uc.centrifugo == nil {
		return nil
	}
	return uc.centrifugo.Publish(ctx, channel, data)
}

func imMessageEventPayload(m *ent.ImMessage) map[string]interface{} {
	return map[string]interface{}{
		"id":              m.ID,
		"tenant_id":       m.TenantID,
		"conversation_id": m.ConversationID,
		"sender_id":       m.SenderID,
		"type":            m.Type,
		"content":         m.Content,
		"extra":           optionalStringValue(m.Extra),
		"reply_to_id":     optionalInt64Value(m.ReplyToID),
		"recalled_at":     optionalTimeRFC3339(m.RecalledAt),
		"edited_at":       optionalTimeRFC3339(m.EditedAt),
		"status":          m.Status,
		"created_at":      m.CreatedAt.Format(time.RFC3339),
		"updated_at":      m.UpdatedAt.Format(time.RFC3339),
	}
}

func optionalStringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optionalInt64Value(n *int64) int64 {
	if n == nil {
		return 0
	}
	return *n
}

func optionalTimeRFC3339(t *time.Time) interface{} {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339)
}
