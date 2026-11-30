package im

import (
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

// imMessageEventPayload creates a message event payload for Socket.IO broadcasting.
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
