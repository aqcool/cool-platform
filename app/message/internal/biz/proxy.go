package biz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
)

// ProxyUsecase handles Centrifugo proxy webhook requests.
type ProxyUsecase struct {
	convRepo ImConversationRepo
	msgRepo  ImMessageRepo
	partRepo ImParticipantRepo
	log      *log.Helper
}

// NewProxyUsecase creates a new ProxyUsecase.
func NewProxyUsecase(
	convRepo ImConversationRepo,
	msgRepo ImMessageRepo,
	partRepo ImParticipantRepo,
	logger log.Logger,
) *ProxyUsecase {
	return &ProxyUsecase{
		convRepo: convRepo,
		msgRepo:  msgRepo,
		partRepo: partRepo,
		log:      log.NewHelper(logger),
	}
}

// proxySubscribeRequest is the Centrifugo Subscribe Proxy request body.
type proxySubscribeRequest struct {
	Client  string `json:"client"`
	User    string `json:"user"`
	Channel string `json:"channel"`
}

// proxyPublishRequest is the Centrifugo Publish Proxy request body.
type proxyPublishRequest struct {
	Client  string          `json:"client"`
	User    string          `json:"user"`
	Channel string          `json:"channel"`
	Data    json.RawMessage `json:"data"`
}

// proxyPublishData is the message data format sent by frontend via SDK publish.
type proxyPublishData struct {
	Type    string             `json:"type"`
	Message *proxyMessageInput `json:"message"`
}

// proxyMessageInput is the message input from frontend.
type proxyMessageInput struct {
	ConversationID int64  `json:"conversation_id"`
	Content        string `json:"content"`
	Type           int    `json:"type"`
	Extra          string `json:"extra"`
	ReplyToID      int64  `json:"reply_to_id"`
}

// UnmarshalJSON implements custom JSON unmarshaling with exact integer parsing.
func (m *proxyMessageInput) UnmarshalJSON(data []byte) error {
	type Alias struct {
		ConversationID interface{} `json:"conversation_id"`
		Content        interface{} `json:"content"`
		Type           interface{} `json:"type"`
		Extra          interface{} `json:"extra"`
		ReplyToID      interface{} `json:"reply_to_id"`
	}

	var tmp Alias
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&tmp); err != nil {
		return err
	}

	conversationID, err := parseFlexibleInt64(tmp.ConversationID, "conversation_id")
	if err != nil {
		return err
	}
	m.ConversationID = conversationID

	switch v := tmp.Content.(type) {
	case string:
		m.Content = strings.TrimSpace(v)
	default:
		return fmt.Errorf("content must be a string")
	}

	typeValue, err := parseFlexibleInt64(tmp.Type, "type")
	if err != nil {
		return err
	}
	m.Type = int(typeValue)

	switch v := tmp.Extra.(type) {
	case string:
		m.Extra = v
	case nil:
		m.Extra = ""
	default:
		extraJSON, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("invalid extra: %w", err)
		}
		m.Extra = string(extraJSON)
	}

	replyToID, err := parseOptionalFlexibleInt64(tmp.ReplyToID, "reply_to_id")
	if err != nil {
		return err
	}
	m.ReplyToID = replyToID

	return nil
}

// HandleSubscribe verifies whether a user can subscribe to a conversation channel.
func (uc *ProxyUsecase) HandleSubscribe(ctx context.Context, channel, user string) (bool, error) {
	conversationID, err := parseConversationID(channel, "conversation")
	if err != nil {
		uc.log.Warnf("Invalid channel format for subscribe: %s", channel)
		return false, nil
	}

	userID, err := strconv.ParseInt(user, 10, 64)
	if err != nil {
		uc.log.Warnf("Invalid user ID in subscribe proxy: %s", user)
		return false, nil
	}

	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return false, nil
	}

	return true, nil
}

// HandlePublish validates and persists a message published via Centrifugo Publish Proxy.
// Returns the complete message data to be sent to subscribers.
func (uc *ProxyUsecase) HandlePublish(ctx context.Context, channel, user string, rawData json.RawMessage) (interface{}, error) {
	conversationID, err := parseConversationID(channel, "conversation")
	if err != nil {
		return nil, fmt.Errorf("invalid channel: %w", err)
	}

	userID, err := strconv.ParseInt(user, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Parse message data from frontend
	var pubData proxyPublishData
	if err := json.Unmarshal(rawData, &pubData); err != nil {
		return nil, fmt.Errorf("invalid publish data: %w", err)
	}

	if pubData.Message == nil {
		return nil, fmt.Errorf("missing message in publish data")
	}
	if pubData.Type != EventNewMessage {
		return nil, fmt.Errorf("unsupported publish type: %s", pubData.Type)
	}
	if pubData.Message.ConversationID != conversationID {
		return nil, fmt.Errorf("conversation_id does not match channel")
	}
	if strings.TrimSpace(pubData.Message.Content) == "" {
		return nil, fmt.Errorf("message content is required")
	}
	if pubData.Message.Type < int(MessageTypeText) || pubData.Message.Type > int(MessageTypeSystem) {
		return nil, fmt.Errorf("unsupported message type: %d", pubData.Message.Type)
	}

	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, ErrParticipantNotFound
	}

	// Get conversation to obtain TenantID
	conv, err := uc.convRepo.FindByID(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("conversation not found: %w", err)
	}

	// Build message entity (sender_id from proxy user, NOT from frontend)
	msg := &ent.ImMessage{
		TenantID:       conv.TenantID,
		ConversationID: conversationID,
		SenderID:       userID,
		Type:           pubData.Message.Type,
		Content:        pubData.Message.Content,
		Extra:          optionalString(pubData.Message.Extra),
		ReplyToID:      optionalInt64(pubData.Message.ReplyToID),
		Status:         int(MessageStatusNormal),
	}

	created, err := uc.msgRepo.Create(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Update conversation's last message
	now := time.Now()
	conv.LastMessageID = &created.ID
	conv.LastMessageAt = &now
	if _, err := uc.convRepo.Update(ctx, conv); err != nil {
		uc.log.Errorf("Failed to update conversation last message: %v", err)
	}

	// Return complete message data for Centrifugo to broadcast
	result := map[string]interface{}{
		"type":    EventNewMessage,
		"message": imMessageEventPayload(created),
	}

	return result, nil
}

func parseFlexibleInt64(value interface{}, field string) (int64, error) {
	switch v := value.(type) {
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("invalid %s: %w", field, err)
		}
		return n, nil
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid %s: %w", field, err)
		}
		return n, nil
	default:
		return 0, fmt.Errorf("%s must be number or numeric string", field)
	}
}

func parseOptionalFlexibleInt64(value interface{}, field string) (int64, error) {
	if value == nil {
		return 0, nil
	}
	return parseFlexibleInt64(value, field)
}

// parseConversationID extracts the conversation ID from a channel string.
// Expected format: "conversation:123"
func parseConversationID(channel, prefix string) (int64, error) {
	parts := strings.SplitN(channel, ":", 2)
	if len(parts) != 2 || parts[0] != prefix {
		return 0, fmt.Errorf("invalid channel format: %s", channel)
	}
	return strconv.ParseInt(parts[1], 10, 64)
}
