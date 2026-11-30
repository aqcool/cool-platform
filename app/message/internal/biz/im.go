package biz

import (
	"context"
	"fmt"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/app/message/internal/infra/centrifugo"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ConversationType is the type of conversation.
type ConversationType int

const (
	ConversationTypePrivate   ConversationType = 1 // 单聊
	ConversationTypeGroup     ConversationType = 2 // 群聊
	ConversationTypeBroadcast ConversationType = 3 // 广播
)

// ConversationStatus is the status of conversation.
type ConversationStatus int

const (
	ConversationStatusActive   ConversationStatus = 1 // 正常
	ConversationStatusDisabled ConversationStatus = 2 // 禁用
	ConversationStatusDeleted  ConversationStatus = 3 // 删除
)

// MessageType is the type of message.
type MessageType int

const (
	MessageTypeText     MessageType = 1 // 文本
	MessageTypeImage    MessageType = 2 // 图片
	MessageTypeFile     MessageType = 3 // 文件
	MessageTypeAudio    MessageType = 4 // 音频
	MessageTypeVideo    MessageType = 5 // 视频
	MessageTypeLocation MessageType = 6 // 位置
	MessageTypeSystem   MessageType = 7 // 系统
)

// MessageStatus is the status of message.
type MessageStatus int

const (
	MessageStatusNormal   MessageStatus = 1 // 正常
	MessageStatusRecalled MessageStatus = 2 // 撤回
	MessageStatusDeleted  MessageStatus = 3 // 删除
)

// ImConversationRepo is the conversation repository interface.
type ImConversationRepo interface {
	Create(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error)
	FindByID(ctx context.Context, id int64) (*ent.ImConversation, error)
	ListByUser(ctx context.Context, tenantID, userID int64, opts ...ListOption) ([]*ent.ImConversation, int32, error)
	Update(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error)
	Delete(ctx context.Context, id int64) error
}

// ImMessageRepo is the message repository interface.
type ImMessageRepo interface {
	Create(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error)
	FindByID(ctx context.Context, id int64) (*ent.ImMessage, error)
	GetHistory(ctx context.Context, conversationID int64, opts ...ListOption) ([]*ent.ImMessage, int32, error)
	Update(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error)
	Recall(ctx context.Context, id int64) (*ent.ImMessage, error)
}

// ImParticipantRepo is the participant repository interface.
type ImParticipantRepo interface {
	Create(ctx context.Context, participant *ent.ImParticipant) (*ent.ImParticipant, error)
	FindAnyByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error)
	FindByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]*ent.ImParticipant, error)
	ListByUser(ctx context.Context, userID int64) ([]*ent.ImParticipant, error)
	Update(ctx context.Context, participant *ent.ImParticipant) (*ent.ImParticipant, error)
	Delete(ctx context.Context, id int64) error
}

// ImUsecase is the IM usecase.
type ImUsecase struct {
	convRepo       ImConversationRepo
	msgRepo        ImMessageRepo
	partRepo       ImParticipantRepo
	centrifugo     *centrifugo.Client
	tokenGenerator *centrifugo.TokenGenerator
	centrifugoCfg  *CentrifugoConfig
	log            *log.Helper
}

// CentrifugoConfig holds Centrifugo configuration for IM.
type CentrifugoConfig struct {
	EnablePresence bool
	EnableHistory  bool
}

// NewImUsecase creates a new ImUsecase.
func NewImUsecase(
	convRepo ImConversationRepo,
	msgRepo ImMessageRepo,
	partRepo ImParticipantRepo,
	centrifugoClient *centrifugo.Client,
	tokenGenerator *centrifugo.TokenGenerator,
	logger log.Logger,
) *ImUsecase {
	return &ImUsecase{
		convRepo:       convRepo,
		msgRepo:        msgRepo,
		partRepo:       partRepo,
		centrifugo:     centrifugoClient,
		tokenGenerator: tokenGenerator,
		log:            log.NewHelper(logger),
	}
}

// CreateConversation creates a conversation.
func (uc *ImUsecase) CreateConversation(ctx context.Context, conv *ent.ImConversation, participantIDs []int64) (*ent.ImConversation, error) {
	// Create conversation
	created, err := uc.convRepo.Create(ctx, conv)
	if err != nil {
		return nil, err
	}

	// Add participants
	for _, userID := range participantIDs {
		participant := &ent.ImParticipant{
			TenantID:       conv.TenantID,
			ConversationID: created.ID,
			UserID:         userID,
			Role:           1, // Normal member
			Muted:          false,
			JoinedAt:       time.Now(),
			Status:         1,
		}
		if userID == conv.OwnerID {
			participant.Role = 3 // Owner
		}
		if _, err := uc.partRepo.Create(ctx, participant); err != nil {
			uc.log.Errorf("Failed to add participant: %v", err)
		}
	}

	return created, nil
}

// GetConversation gets a conversation.
func (uc *ImUsecase) GetConversation(ctx context.Context, id int64) (*ent.ImConversation, error) {
	return uc.convRepo.FindByID(ctx, id)
}

// SendMessage sends a message.
func (uc *ImUsecase) SendMessage(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error) {
	// Verify participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, msg.ConversationID, msg.SenderID)
	if err != nil || participant.Status != 1 {
		return nil, ErrParticipantNotFound
	}

	// Create message
	created, err := uc.msgRepo.Create(ctx, msg)
	if err != nil {
		return nil, err
	}

	// Update conversation's last message
	now := time.Now()
	conv, err := uc.convRepo.FindByID(ctx, msg.ConversationID)
	if err == nil {
		conv.LastMessageID = &created.ID
		conv.LastMessageAt = &now
		if _, err := uc.convRepo.Update(ctx, conv); err != nil {
			uc.log.Errorf("Failed to update conversation: %v", err)
		}
	}

	return created, nil
}

// GetHistory gets message history.
func (uc *ImUsecase) GetHistory(ctx context.Context, conversationID int64, opts ...ListOption) ([]*ent.ImMessage, int32, error) {
	return uc.msgRepo.GetHistory(ctx, conversationID, opts...)
}

// RecallMessage recalls a message.
func (uc *ImUsecase) RecallMessage(ctx context.Context, id int64, userID int64) (*ent.ImMessage, error) {
	msg, err := uc.msgRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Only sender can recall
	if msg.SenderID != userID {
		return nil, ErrForbidden
	}

	// Check if already recalled
	if msg.RecalledAt != nil {
		return nil, nil
	}

	return uc.msgRepo.Recall(ctx, id)
}

// ListConversations lists conversations for a user.
func (uc *ImUsecase) ListConversations(ctx context.Context, tenantID, userID int64, opts ...ListOption) ([]*ent.ImConversation, int32, error) {
	return uc.convRepo.ListByUser(ctx, tenantID, userID, opts...)
}

// CreateConversationWithAuth creates a conversation with auth check.
func (uc *ImUsecase) CreateConversationWithAuth(ctx context.Context, req *v1.CreateConversationRequest) (*v1.Conversation, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv := &ent.ImConversation{
		TenantID: a.TenantID,
		Type:     int(req.Type),
		Name:     optionalString(req.Name),
		Avatar:   optionalString(req.Avatar),
		OwnerID:  a.UserID,
		Status:   int(ConversationStatusActive),
	}

	participantIDs := append([]int64{a.UserID}, req.ParticipantIds...)
	participantIDs = uniqueInt64s(participantIDs)

	created, err := uc.CreateConversation(ctx, conv, participantIDs)
	if err != nil {
		return nil, err
	}

	return uc.enrichConversationProto(ctx, created)
}

// GetConversationWithAuth gets a conversation with auth check.
func (uc *ImUsecase) GetConversationWithAuth(ctx context.Context, req *v1.GetConversationRequest) (*v1.Conversation, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.GetConversation(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if conv.TenantID != a.TenantID {
		return nil, auth.ErrForbidden
	}

	if _, err := uc.partRepo.FindByConversationAndUser(ctx, req.Id, a.UserID); err != nil {
		return nil, ErrParticipantNotFound
	}

	return uc.enrichConversationProto(ctx, conv)
}

// GetConversationsWithAuth gets conversations with auth check.
func (uc *ImUsecase) GetConversationsWithAuth(ctx context.Context, req *v1.GetConversationsRequest) (*v1.ConversationResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	offset := int((page - 1) * pageSize)

	conversations, total, err := uc.ListConversations(ctx, a.TenantID, a.UserID,
		ListLimit(int(pageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	conversationSet := &v1.ConversationResponse{
		Items: make([]*v1.Conversation, len(conversations)),
		Total: total,
	}
	for i, c := range conversations {
		item, enrichErr := uc.enrichConversationProto(ctx, c)
		if enrichErr != nil {
			return nil, enrichErr
		}
		conversationSet.Items[i] = item
	}

	return conversationSet, nil
}

// GetHistoryWithAuth gets message history with auth check.
func (uc *ImUsecase) GetHistoryWithAuth(ctx context.Context, req *v1.GetHistoryRequest) (*v1.ImMessageResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.GetConversation(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}
	if conv.TenantID != a.TenantID {
		return nil, auth.ErrForbidden
	}
	if _, err := uc.partRepo.FindByConversationAndUser(ctx, req.ConversationId, a.UserID); err != nil {
		return nil, ErrParticipantNotFound
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	offset := int((page - 1) * pageSize)

	messages, total, err := uc.GetHistory(ctx, req.ConversationId,
		ListLimit(int(pageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	messageSet := &v1.ImMessageResponse{
		Items: make([]*v1.ImMessage, len(messages)),
		Total: total,
	}
	for i, m := range messages {
		messageSet.Items[i] = convertImMessageToProto(m)
	}

	return messageSet, nil
}

// RecallMessageWithAuth recalls a message with auth check.
func (uc *ImUsecase) RecallMessageWithAuth(ctx context.Context, req *v1.RecallMessageRequest) (*v1.ImMessage, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	msg, err := uc.RecallMessage(ctx, req.MessageId, a.UserID)
	if err != nil {
		return nil, err
	}

	if err := uc.publishMessageEvent(ctx, formatConversationChannel(msg.ConversationID), map[string]interface{}{
		"type":       EventMessageRecalled,
		"message_id": msg.ID,
	}); err != nil {
		uc.log.Warnf("Failed to publish message recall event: %v", err)
	}

	return convertImMessageToProto(msg), nil
}

// JoinConversationWithAuth joins a conversation with auth check.
func (uc *ImUsecase) JoinConversationWithAuth(ctx context.Context, req *v1.JoinConversationRequest) (*v1.Conversation, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	conv, err := uc.GetConversation(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	if conv.TenantID != a.TenantID {
		return nil, auth.ErrForbidden
	}

	participant, err := uc.partRepo.FindAnyByConversationAndUser(ctx, req.ConversationId, a.UserID)
	if err != nil {
		participant = &ent.ImParticipant{
			TenantID:       a.TenantID,
			ConversationID: req.ConversationId,
			UserID:         a.UserID,
			Role:           1,
			Muted:          false,
			JoinedAt:       time.Now(),
			Status:         1,
		}
		if a.UserID == conv.OwnerID {
			participant.Role = 3
		}
		if _, err := uc.partRepo.Create(ctx, participant); err != nil {
			return nil, err
		}
		return uc.enrichConversationProto(ctx, conv)
	}

	participant.Status = 1
	participant.LeftAt = nil
	participant.JoinedAt = time.Now()
	if _, err := uc.partRepo.Update(ctx, participant); err != nil {
		return nil, err
	}

	return uc.enrichConversationProto(ctx, conv)
}

// LeaveConversation leaves a conversation.
func (uc *ImUsecase) LeaveConversation(ctx context.Context, userID int64, conversationID int64) error {
	// Find participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil {
		return ErrParticipantNotFound
	}

	// Update participant status to left
	participant.Status = 3 // Left status
	if _, err := uc.partRepo.Update(ctx, participant); err != nil {
		return err
	}

	// Unsubscribe from Centrifugo channel
	channel := formatConversationChannel(conversationID)
	if err := uc.centrifugo.Unsubscribe(ctx, channel, strconv.FormatInt(userID, 10)); err != nil {
		uc.log.Warnf("Failed to unsubscribe from Centrifugo: %v", err)
	}

	return nil
}

// LeaveConversationWithAuth leaves a conversation with auth check.
func (uc *ImUsecase) LeaveConversationWithAuth(ctx context.Context, req *v1.LeaveConversationRequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if err := uc.LeaveConversation(ctx, a.UserID, req.ConversationId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GenerateImToken generates a JWT token for Centrifugo connection.
// Channels in JWT are only for auto-subscribe (user personal + system notifications).
// Conversation channels use Subscribe Proxy for real-time permission verification.
func (uc *ImUsecase) GenerateImToken(ctx context.Context, userID int64) (string, int64, error) {
	if uc.tokenGenerator == nil {
		return "", 0, fmt.Errorf("centrifugo token generator is not configured")
	}

	// Build channel list - only auto-subscribe channels
	// Conversation channels are verified via Subscribe Proxy, not pre-declared in JWT
	channels := []string{
		formatUserChannel(userID), // user:{userId} - personal channel
		"system:notifications",    // system notifications channel
	}

	// Generate token
	exp := time.Now().Add(24 * time.Hour)
	token, err := uc.tokenGenerator.GenerateUserTokenWithExpiration(strconv.FormatInt(userID, 10), channels, nil, exp)
	if err != nil {
		return "", 0, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, exp.Unix(), nil
}

// GenerateImTokenWithAuth generates a JWT token with auth check.
func (uc *ImUsecase) GenerateImTokenWithAuth(ctx context.Context, req *v1.GenerateImTokenRequest) (*v1.GenerateImTokenResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	token, expiresAt, err := uc.GenerateImToken(ctx, a.UserID)
	if err != nil {
		return nil, err
	}

	return &v1.GenerateImTokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

// GetPresence gets online presence for a conversation.
func (uc *ImUsecase) GetPresence(ctx context.Context, conversationID int64) (map[string]centrifugo.ClientInfo, error) {
	channel := formatConversationChannel(conversationID)
	return uc.centrifugo.Presence(ctx, channel)
}

// GetPresenceWithAuth gets online presence with auth check.
func (uc *ImUsecase) GetPresenceWithAuth(ctx context.Context, req *v1.GetPresenceRequest) (*v1.GetPresenceResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// Verify user is participant
	_, err := uc.partRepo.FindByConversationAndUser(ctx, req.ConversationId, a.UserID)
	if err != nil {
		return nil, ErrParticipantNotFound
	}

	presence, err := uc.GetPresence(ctx, req.ConversationId)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.PresenceInfo, 0, len(presence))
	for _, info := range presence {
		channel := ""
		if req.ConversationId > 0 {
			channel = strconv.FormatInt(req.ConversationId, 10)
		}
		items = append(items, &v1.PresenceInfo{
			UserId:   info.User,
			Channel:  channel,
			JoinedAt: timestamppb.Now(), // Centrifugo doesn't return joined_at in presence
		})
	}

	return &v1.GetPresenceResponse{
		Items: items,
	}, nil
}

// optionalInt64 returns a pointer to the int64 if it's not zero.
func optionalInt64(n int64) *int64 {
	if n == 0 {
		return nil
	}
	return &n
}

func uniqueInt64s(values []int64) []int64 {
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func (uc *ImUsecase) enrichConversationProto(ctx context.Context, conv *ent.ImConversation) (*v1.Conversation, error) {
	item := convertConversationToProto(conv)
	participants, err := uc.partRepo.ListByConversation(ctx, conv.ID)
	if err != nil {
		return nil, err
	}

	item.ParticipantIds = make([]int64, 0, len(participants))
	for _, participant := range participants {
		item.ParticipantIds = append(item.ParticipantIds, participant.UserID)
	}

	return item, nil
}

// convertConversationToProto converts a Conversation to v1.Conversation.
func convertConversationToProto(c *ent.ImConversation) *v1.Conversation {
	conv := &v1.Conversation{
		Id:          c.ID,
		TenantId:    c.TenantID,
		Type:        int32(c.Type),
		OwnerId:     c.OwnerID,
		UnreadCount: int32(c.UnreadCount),
		Status:      int32(c.Status),
		CreatedAt:   timestamppb.New(c.CreatedAt),
		UpdatedAt:   timestamppb.New(c.UpdatedAt),
	}
	if c.Name != nil {
		conv.Name = *c.Name
	}
	if c.Avatar != nil {
		conv.Avatar = *c.Avatar
	}
	if c.LastMessageID != nil {
		conv.LastMessageId = *c.LastMessageID
	}
	if c.LastMessageAt != nil {
		conv.LastMessageAt = timestamppb.New(*c.LastMessageAt)
	}
	return conv
}

// convertImMessageToProto converts an ImMessage to v1.ImMessage.
func convertImMessageToProto(m *ent.ImMessage) *v1.ImMessage {
	msg := &v1.ImMessage{
		Id:             m.ID,
		TenantId:       m.TenantID,
		ConversationId: m.ConversationID,
		SenderId:       m.SenderID,
		Type:           int32(m.Type),
		Content:        m.Content,
		Status:         int32(m.Status),
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
	}
	if m.Extra != nil {
		msg.Extra = *m.Extra
	}
	if m.ReplyToID != nil {
		msg.ReplyToId = *m.ReplyToID
	}
	if m.RecalledAt != nil {
		msg.RecalledAt = timestamppb.New(*m.RecalledAt)
	}
	if m.EditedAt != nil {
		msg.EditedAt = timestamppb.New(*m.EditedAt)
	}
	return msg
}
