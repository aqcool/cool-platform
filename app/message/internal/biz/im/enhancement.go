package im

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PresenceStatus represents user presence status.
type PresenceStatus string

const (
	PresenceOnline  PresenceStatus = "online"
	PresenceOffline PresenceStatus = "offline"
	PresenceAway    PresenceStatus = "away"
	PresenceBusy    PresenceStatus = "busy"
)

// IMFile represents an uploaded file.
type IMFile struct {
	ID              int64
	TenantID        int64
	FileID          string
	Filename        string
	ContentType     string
	Size            int64
	StorageURL      string
	StorageProvider string
	UploaderID      int64
	ConversationID  int64
	IsDeleted       bool
	ExpiresAt       *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// IMPresence represents user presence.
type IMPresence struct {
	ID        int64
	TenantID  int64
	UserID    int64
	Status    PresenceStatus
	Device    *string
	LastSeen  *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TypingEvent represents a typing indicator event.
type TypingEvent struct {
	ConversationID int64
	UserID         int64
	IsTyping       bool
	Timestamp      time.Time
}

// ReadReceiptInfo represents read receipt information.
type ReadReceiptInfo struct {
	MessageID      int64
	UserID         int64
	ConversationID int64
	ReadAt         time.Time
}

// MessageReadStatus represents the read status of a message.
type MessageReadStatus struct {
	MessageID       int64
	TotalRecipients int32
	ReadCount       int32
	ReadByUserIDs   []int64
	UnreadByUserIDs []int64
}

// IMFileRepo is the file repository interface.
type IMFileRepo interface {
	Create(ctx context.Context, file *ent.IMFile) (*ent.IMFile, error)
	FindByID(ctx context.Context, fileID string) (*ent.IMFile, error)
	FindByConversation(ctx context.Context, conversationID int64, opts ...biz.ListOption) ([]*ent.IMFile, int32, error)
	Delete(ctx context.Context, fileID string) error
}

// IMPresenceRepo is the presence repository interface.
type IMPresenceRepo interface {
	Get(ctx context.Context, userID int64) (*ent.IMPresence, error)
	Update(ctx context.Context, presence *ent.IMPresence) (*ent.IMPresence, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]*ent.IMPresence, error)
}

// IMEnhancementRepo extends ImMessageRepo with enhancement features.
type IMEnhancementRepo interface {
	Search(ctx context.Context, tenantID, userID int64, query string, filters *SearchFilters, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error)
	Edit(ctx context.Context, id int64, content string) (*ent.ImMessage, error)
	Pin(ctx context.Context, id int64, userID int64, pin bool) (*ent.ImMessage, error)
	GetPinned(ctx context.Context, conversationID int64) ([]*ent.ImMessage, error)
	GetReadStatus(ctx context.Context, messageID int64) (*MessageReadStatus, error)
	MarkRead(ctx context.Context, messageID int64, userID int64) error
}

// SearchFilters holds search filters.
type SearchFilters struct {
	ConversationID *int64
	SenderID       *int64
	MessageType    *MessageType
	StartTime      *time.Time
	EndTime        *time.Time
}

// IMEnhancementUsecase provides IM enhancement features.
type IMEnhancementUsecase struct {
	fileRepo     IMFileRepo
	presenceRepo IMPresenceRepo
	enhanceRepo  IMEnhancementRepo
	msgRepo      ImMessageRepo
	partRepo     ImParticipantRepo
	convRepo     ImConversationRepo
	log          *slog.Logger
}

// NewIMEnhancementUsecase creates a new IM enhancement usecase.
func NewIMEnhancementUsecase(
	fileRepo IMFileRepo,
	presenceRepo IMPresenceRepo,
	enhanceRepo IMEnhancementRepo,
	msgRepo ImMessageRepo,
	partRepo ImParticipantRepo,
	convRepo ImConversationRepo,
	logger *slog.Logger,
) *IMEnhancementUsecase {
	return &IMEnhancementUsecase{
		fileRepo:     fileRepo,
		presenceRepo: presenceRepo,
		enhanceRepo:  enhanceRepo,
		msgRepo:      msgRepo,
		partRepo:     partRepo,
		convRepo:     convRepo,
		log:          logger,
	}
}

// SendTyping sends typing indicator to conversation.
func (uc *IMEnhancementUsecase) SendTyping(ctx context.Context, userID int64, conversationID int64, isTyping bool) error {
	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return ErrParticipantNotFound
	}

	// Socket.IO will broadcast the typing event directly
	return nil
}

// UpdatePresence updates user presence status.
func (uc *IMEnhancementUsecase) UpdatePresence(ctx context.Context, userID int64, status, device string) error {
	var tenantID int64
	if claims, ok := authn.FromContext(ctx); ok {
		tenantID = claims.TenantID
	}
	return uc.UpdatePresenceWithTenant(ctx, tenantID, userID, PresenceStatus(status), device)
}

// UpdatePresenceWithTenant updates user presence status with tenant.
func (uc *IMEnhancementUsecase) UpdatePresenceWithTenant(ctx context.Context, tenantID, userID int64, status PresenceStatus, device string) error {
	now := time.Now()
	presence := &ent.IMPresence{
		TenantID: tenantID,
		UserID:   userID,
		Status:   string(status),
		LastSeen: &now,
	}
	if device != "" {
		presence.Device = &device
	}

	_, err := uc.presenceRepo.Update(ctx, presence)
	return err
}

// GetPresence gets user presence.
func (uc *IMEnhancementUsecase) GetPresence(ctx context.Context, userID int64) (*ent.IMPresence, error) {
	return uc.presenceRepo.Get(ctx, userID)
}

// GetConversationPresence gets presence for all participants in a conversation.
func (uc *IMEnhancementUsecase) GetConversationPresence(ctx context.Context, conversationID int64) ([]*ent.IMPresence, error) {
	return uc.presenceRepo.ListByConversation(ctx, conversationID)
}

// SearchMessages searches messages with filters.
func (uc *IMEnhancementUsecase) SearchMessages(ctx context.Context, tenantID, userID int64, query string, filters *SearchFilters, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error) {
	if tenantID <= 0 || userID <= 0 {
		return nil, 0, authn.ErrUnauthorized
	}

	// 指定会话时先校验当前用户为该租户下该会话的有效参与者
	if filters != nil && filters.ConversationID != nil {
		participant, err := uc.partRepo.FindByConversationAndUser(ctx, *filters.ConversationID, userID)
		if err != nil || participant.Status != 1 || participant.TenantID != tenantID {
			return nil, 0, ErrParticipantNotFound
		}
	}

	// 强制下传租户与用户 ID，由仓储层限制仅检索当前租户下当前用户已参与会话的消息
	return uc.enhanceRepo.Search(ctx, tenantID, userID, query, filters, opts...)
}

// CreateFileUpload creates a file upload record and returns upload URL.
func (uc *IMEnhancementUsecase) CreateFileUpload(ctx context.Context, tenantID, userID int64, filename, contentType string, size int64, conversationID int64) (*ent.IMFile, string, error) {
	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, "", ErrParticipantNotFound
	}

	// Generate file ID
	fileID := generateFileID()

	// Create file record
	file := &ent.IMFile{
		TenantID:        tenantID,
		FileID:          fileID,
		Filename:        filename,
		ContentType:     contentType,
		Size:            size,
		StorageURL:      "", // Will be set after upload
		StorageProvider: "s3",
		UploaderID:      userID,
		ConversationID:  conversationID,
		IsDeleted:       false,
	}

	created, err := uc.fileRepo.Create(ctx, file)
	if err != nil {
		return nil, "", err
	}

	// Generate upload URL (client will upload directly)
	uploadURL := generateUploadURL(fileID, filename)

	return created, uploadURL, nil
}

// GetFileInfo gets file information.
func (uc *IMEnhancementUsecase) GetFileInfo(ctx context.Context, userID int64, fileID string) (*ent.IMFile, error) {
	file, err := uc.fileRepo.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// Verify user has access
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, file.ConversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, authz.ErrForbidden
	}

	return file, nil
}

// DeleteFile deletes a file.
func (uc *IMEnhancementUsecase) DeleteFile(ctx context.Context, userID int64, fileID string) error {
	file, err := uc.fileRepo.FindByID(ctx, fileID)
	if err != nil {
		return err
	}

	// Only uploader can delete
	if file.UploaderID != userID {
		return authz.ErrForbidden
	}

	return uc.fileRepo.Delete(ctx, fileID)
}

// EditMessage edits a message.
func (uc *IMEnhancementUsecase) EditMessage(ctx context.Context, userID int64, messageID int64, content string) (*ent.ImMessage, error) {
	msg, err := uc.msgRepo.FindByID(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Only sender can edit
	if msg.SenderID != userID {
		return nil, authz.ErrForbidden
	}

	// Check time limit (e.g., within 5 minutes)
	if time.Since(msg.CreatedAt) > 5*time.Minute {
		return nil, ErrMessageEditTimeout
	}

	edited, err := uc.enhanceRepo.Edit(ctx, messageID, content)
	if err != nil {
		return nil, err
	}

	// Socket.IO will broadcast the edit event directly
	return edited, nil
}

// PinMessage pins or unpins a message.
func (uc *IMEnhancementUsecase) PinMessage(ctx context.Context, userID int64, messageID int64, pin bool) (*ent.ImMessage, error) {
	msg, err := uc.msgRepo.FindByID(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Verify user has permission (admin or owner)
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, msg.ConversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, ErrParticipantNotFound
	}
	if participant.Role < 2 { // Need at least admin role
		return nil, authz.ErrForbidden
	}

	pinned, err := uc.enhanceRepo.Pin(ctx, messageID, userID, pin)
	if err != nil {
		return nil, err
	}

	// Socket.IO will broadcast the pin event directly
	return pinned, nil
}

// GetPinnedMessages gets pinned messages for a conversation.
func (uc *IMEnhancementUsecase) GetPinnedMessages(ctx context.Context, userID int64, conversationID int64) ([]*ent.ImMessage, error) {
	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, ErrParticipantNotFound
	}

	return uc.enhanceRepo.GetPinned(ctx, conversationID)
}

// GetMessageReadStatus gets read status of a message.
func (uc *IMEnhancementUsecase) GetMessageReadStatus(ctx context.Context, userID int64, messageID int64) (*MessageReadStatus, error) {
	msg, err := uc.msgRepo.FindByID(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, msg.ConversationID, userID)
	if err != nil || participant.Status != 1 {
		return nil, ErrParticipantNotFound
	}

	return uc.enhanceRepo.GetReadStatus(ctx, messageID)
}

// MarkAsRead marks messages as read up to a specific message.
func (uc *IMEnhancementUsecase) MarkAsRead(ctx context.Context, userID int64, conversationID int64, lastMessageID int64) error {
	// Verify user is participant
	participant, err := uc.partRepo.FindByConversationAndUser(ctx, conversationID, userID)
	if err != nil || participant.Status != 1 {
		return ErrParticipantNotFound
	}

	// 校验 lastMessageID 归属当前会话与同一租户，防止跨会话或跨租户篡改已读状态
	msg, err := uc.msgRepo.FindByID(ctx, lastMessageID)
	if err != nil {
		return err
	}
	if msg.ConversationID != conversationID || msg.TenantID != participant.TenantID {
		return authz.ErrForbidden
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.TenantID > 0 {
		if participant.TenantID != claims.TenantID || msg.TenantID != claims.TenantID {
			return authz.ErrForbidden
		}
	}

	// Mark read
	if err := uc.enhanceRepo.MarkRead(ctx, lastMessageID, userID); err != nil {
		return err
	}

	// Update participant's last read
	now := time.Now()
	participant.LastReadMessageID = &lastMessageID
	participant.LastReadAt = &now
	if _, err := uc.partRepo.Update(ctx, participant); err != nil {
		uc.log.Error(fmt.Sprintf("Failed to update participant read status: %v", err))
	}

	return nil
}

// MarkMessagesAsRead marks messages as read up to a specific message.
func (uc *IMEnhancementUsecase) MarkMessagesAsRead(ctx context.Context, userID int64, conversationID int64, lastMessageID int64) error {
	return uc.MarkAsRead(ctx, userID, conversationID, lastMessageID)
}

// Helper functions

func formatConversationChannel(conversationID int64) string {
	return "conversation:" + int64ToString(conversationID)
}

func formatUserChannel(userID int64) string {
	return "user:" + int64ToString(userID)
}

func int64ToString(n int64) string {
	return strconv.FormatInt(n, 10)
}

func generateFileID() string {
	return "file_" + time.Now().Format("20060102150405") + "_" + randomString(8)
}

func generateUploadURL(fileID, filename string) string {
	// In production, this would generate a signed URL for storage service
	return "/upload/" + fileID + "/" + filename
}

func randomString(n int) string {
	if n <= 0 {
		return ""
	}
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	max := big.NewInt(int64(len(letters)))
	b := make([]byte, n)
	for i := range b {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(fmt.Errorf("failed to generate random string: %w", err))
		}
		b[i] = letters[num.Int64()]
	}
	return string(b)
}

// MarkMessagesAsReadWithAuth marks messages as read with auth check.
func (uc *IMEnhancementUsecase) MarkMessagesAsReadWithAuth(ctx context.Context, req *v1.MarkMessagesAsReadRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	if err := uc.MarkMessagesAsRead(ctx, userID, req.ConversationId, req.LastMessageId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetMessageReadStatusWithAuth gets message read status with auth check.
func (uc *IMEnhancementUsecase) GetMessageReadStatusWithAuth(ctx context.Context, req *v1.GetMessageReadStatusRequest) (*v1.GetMessageReadStatusResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	status, err := uc.GetMessageReadStatus(ctx, userID, req.MessageId)
	if err != nil {
		return nil, err
	}

	return &v1.GetMessageReadStatusResponse{
		MessageId:       status.MessageID,
		TotalRecipients: status.TotalRecipients,
		ReadCount:       status.ReadCount,
		ReadByUserIds:   status.ReadByUserIDs,
		UnreadByUserIds: status.UnreadByUserIDs,
	}, nil
}

// SearchMessagesWithAuth searches messages with auth check.
func (uc *IMEnhancementUsecase) SearchMessagesWithAuth(ctx context.Context, req *v1.SearchMessagesRequest) (*v1.SearchMessagesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID

	filters := &SearchFilters{}
	if req.ConversationId > 0 {
		filters.ConversationID = &req.ConversationId
	}
	if req.SenderId > 0 {
		filters.SenderID = &req.SenderId
	}
	if req.MessageType > 0 {
		mt := MessageType(req.MessageType)
		filters.MessageType = &mt
	}
	if req.StartTime != nil {
		t := req.StartTime.AsTime()
		filters.StartTime = &t
	}
	if req.EndTime != nil {
		t := req.EndTime.AsTime()
		filters.EndTime = &t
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

	messages, total, err := uc.SearchMessages(ctx, tenantID, userID, req.Query, filters, biz.ListLimit(int(pageSize)), biz.ListOffset(offset))
	if err != nil {
		return nil, err
	}

	return &v1.SearchMessagesResponse{
		Items: convertImMessagesToProto(messages),
		Total: total,
	}, nil
}

// CreateFileUploadWithAuth creates a file upload with auth check.
func (uc *IMEnhancementUsecase) CreateFileUploadWithAuth(ctx context.Context, req *v1.FileUploadRequest) (*v1.FileUploadResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	tenantID := claims.TenantID

	// Validate file size (max 50MB)
	if req.Size > 50*1024*1024 {
		return nil, ErrFileTooLarge
	}

	file, uploadURL, err := uc.CreateFileUpload(ctx, tenantID, userID, req.Filename, req.ContentType, req.Size, req.ConversationId)
	if err != nil {
		return nil, err
	}

	return &v1.FileUploadResponse{
		UploadUrl: uploadURL,
		FileId:    file.FileID,
		ExpiresAt: time.Now().Add(1 * time.Hour).Unix(),
	}, nil
}

// GetFileInfoWithAuth gets file information with auth check.
func (uc *IMEnhancementUsecase) GetFileInfoWithAuth(ctx context.Context, req *v1.GetFileInfoRequest) (*v1.FileInfo, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	file, err := uc.GetFileInfo(ctx, userID, req.FileId)
	if err != nil {
		return nil, err
	}

	return &v1.FileInfo{
		FileId:         file.FileID,
		Filename:       file.Filename,
		ContentType:    file.ContentType,
		Size:           file.Size,
		Url:            file.StorageURL,
		UploaderId:     file.UploaderID,
		ConversationId: file.ConversationID,
	}, nil
}

// DeleteFileWithAuth deletes a file with auth check.
func (uc *IMEnhancementUsecase) DeleteFileWithAuth(ctx context.Context, req *v1.DeleteFileRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	if err := uc.DeleteFile(ctx, userID, req.FileId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// UpdateUserPresenceWithAuth updates user presence with auth check.
func (uc *IMEnhancementUsecase) UpdateUserPresenceWithAuth(ctx context.Context, req *v1.UpdatePresenceRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	status := PresenceStatus(req.Status)
	if status != PresenceOnline && status != PresenceOffline &&
		status != PresenceAway && status != PresenceBusy {
		return nil, errors.BadRequest("Presence", "在线状态无效")
	}

	if err := uc.UpdatePresence(ctx, userID, string(status), req.Device); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetUserPresenceWithAuth gets user presence with auth check.
func (uc *IMEnhancementUsecase) GetUserPresenceWithAuth(ctx context.Context, req *v1.GetUserPresenceRequest) (*v1.GetUserPresenceResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	presence, err := uc.GetPresence(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	// 仅允许查询本人或同租户用户的在线状态
	if req.UserId != claims.UserID && presence.TenantID != 0 && presence.TenantID != claims.TenantID {
		return nil, authz.ErrForbidden
	}

	resp := &v1.GetUserPresenceResponse{
		Presence: &v1.UserPresence{
			UserId: presence.UserID,
			Status: string(presence.Status),
		},
	}
	if presence.LastSeen != nil {
		resp.Presence.LastSeen = timestamppb.New(*presence.LastSeen)
	}
	if presence.Device != nil {
		resp.Presence.Device = *presence.Device
	}

	return resp, nil
}

// SendTypingWithAuth sends typing indicator with auth check.
func (uc *IMEnhancementUsecase) SendTypingWithAuth(ctx context.Context, req *v1.SendTypingRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	if err := uc.SendTyping(ctx, userID, req.ConversationId, req.IsTyping); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// EditMessageWithAuth edits a message with auth check.
func (uc *IMEnhancementUsecase) EditMessageWithAuth(ctx context.Context, req *v1.EditMessageRequest) (*v1.ImMessage, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	msg, err := uc.EditMessage(ctx, userID, req.MessageId, req.Content)
	if err != nil {
		return nil, err
	}

	return convertImMessageToProto(msg), nil
}

// PinMessageWithAuth pins or unpins a message with auth check.
func (uc *IMEnhancementUsecase) PinMessageWithAuth(ctx context.Context, req *v1.PinMessageRequest) (*v1.ImMessage, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	msg, err := uc.PinMessage(ctx, userID, req.MessageId, req.Pin)
	if err != nil {
		return nil, err
	}

	return convertImMessageToProto(msg), nil
}

// GetPinnedMessagesWithAuth gets pinned messages with auth check.
func (uc *IMEnhancementUsecase) GetPinnedMessagesWithAuth(ctx context.Context, req *v1.GetPinnedMessagesRequest) (*v1.GetPinnedMessagesResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID

	messages, err := uc.GetPinnedMessages(ctx, userID, req.ConversationId)
	if err != nil {
		return nil, err
	}

	return &v1.GetPinnedMessagesResponse{
		Items: convertImMessagesToProto(messages),
	}, nil
}

// convertImMessagesToProto converts a slice of ImMessage to v1.ImMessage.
func convertImMessagesToProto(messages []*ent.ImMessage) []*v1.ImMessage {
	result := make([]*v1.ImMessage, len(messages))
	for i, m := range messages {
		result[i] = convertImMessageToProto(m)
	}
	return result
}
