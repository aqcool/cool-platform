package service

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ImService struct {
	v1.UnimplementedImServiceServer

	uc  *imbiz.ImUsecase
	enh *imbiz.IMEnhancementUsecase
	log *slog.Logger
}

// NewImService creates a new ImService.
func NewImService(uc *imbiz.ImUsecase, enh *imbiz.IMEnhancementUsecase, logger *slog.Logger) *ImService {
	return &ImService{
		uc:  uc,
		enh: enh,
		log: logger,
	}
}

// CreateConversation creates a conversation.
func (s *ImService) CreateConversation(ctx context.Context, req *v1.CreateConversationRequest) (*v1.Conversation, error) {
	return s.uc.CreateConversationWithAuth(ctx, req)
}

// GetConversation gets a conversation.
func (s *ImService) GetConversation(ctx context.Context, req *v1.GetConversationRequest) (*v1.Conversation, error) {
	return s.uc.GetConversationWithAuth(ctx, req)
}

// GetConversations gets conversations.
func (s *ImService) GetConversations(ctx context.Context, req *v1.GetConversationsRequest) (*v1.ConversationResponse, error) {
	return s.uc.GetConversationsWithAuth(ctx, req)
}

// SendMessage is removed - messages are now sent via Socket.IO events.
// The default UnimplementedImServiceServer implementation returns "unimplemented" for this RPC.

// GetHistory gets message history.
func (s *ImService) GetHistory(ctx context.Context, req *v1.GetHistoryRequest) (*v1.ImMessageResponse, error) {
	return s.uc.GetHistoryWithAuth(ctx, req)
}

// MarkMessagesAsRead marks messages as read.
func (s *ImService) MarkMessagesAsRead(ctx context.Context, req *v1.MarkMessagesAsReadRequest) (*emptypb.Empty, error) {
	return s.enh.MarkMessagesAsReadWithAuth(ctx, req)
}

// RecallMessage recalls a message.
func (s *ImService) RecallMessage(ctx context.Context, req *v1.RecallMessageRequest) (*v1.ImMessage, error) {
	return s.uc.RecallMessageWithAuth(ctx, req)
}

// JoinConversation joins a conversation.
func (s *ImService) JoinConversation(ctx context.Context, req *v1.JoinConversationRequest) (*v1.Conversation, error) {
	return s.uc.JoinConversationWithAuth(ctx, req)
}

// LeaveConversation leaves a conversation.
func (s *ImService) LeaveConversation(ctx context.Context, req *v1.LeaveConversationRequest) (*emptypb.Empty, error) {
	return s.uc.LeaveConversationWithAuth(ctx, req)
}

// GenerateImToken generates a short-lived token for Socket.IO connection authentication.
func (s *ImService) GenerateImToken(ctx context.Context, req *v1.GenerateImTokenRequest) (*v1.GenerateImTokenResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.SubjectType != authn.SubjectUser || claims.UserID <= 0 || claims.TenantID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	// 禁止用户代他人签发 IM 连接令牌
	if req != nil && req.UserId > 0 && req.UserId != claims.UserID {
		return nil, authz.ErrForbidden
	}

	const imTokenTTL = 5 * time.Minute
	expiresAt := time.Now().Add(imTokenTTL)
	if !claims.ExpiresAt.IsZero() && claims.ExpiresAt.Before(expiresAt) {
		expiresAt = claims.ExpiresAt
	}
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil, authn.ErrUnauthorized
	}

	tokenClaims := claims
	tokenClaims.ExpiresAt = expiresAt
	if tokenClaims.SubjectID == "" {
		tokenClaims.SubjectID = strconv.FormatInt(claims.UserID, 10)
	}
	if tokenClaims.TokenID == "" {
		tokenClaims.TokenID = fmt.Sprintf("im:%d:%d", claims.UserID, time.Now().UnixNano())
	}

	codec, err := authn.NewInternalTokenCodec(authn.ResolveInternalSecret(""), ttl)
	if err != nil {
		return nil, err
	}
	token, err := codec.Sign(tokenClaims)
	if err != nil {
		return nil, err
	}

	return &v1.GenerateImTokenResponse{
		Token:     token,
		ExpiresAt: expiresAt.Unix(),
	}, nil
}

// GetPresence gets presence info.
func (s *ImService) GetPresence(ctx context.Context, req *v1.GetPresenceRequest) (*v1.GetPresenceResponse, error) {
	return s.uc.GetPresenceWithAuth(ctx, req)
}

// ========== Phase 7 Enhancement Methods ==========

// SendTyping sends typing indicator.
func (s *ImService) SendTyping(ctx context.Context, req *v1.SendTypingRequest) (*emptypb.Empty, error) {
	return s.enh.SendTypingWithAuth(ctx, req)
}

// GetMessageReadStatus gets message read status.
func (s *ImService) GetMessageReadStatus(ctx context.Context, req *v1.GetMessageReadStatusRequest) (*v1.GetMessageReadStatusResponse, error) {
	return s.enh.GetMessageReadStatusWithAuth(ctx, req)
}

// SearchMessages searches messages.
func (s *ImService) SearchMessages(ctx context.Context, req *v1.SearchMessagesRequest) (*v1.SearchMessagesResponse, error) {
	return s.enh.SearchMessagesWithAuth(ctx, req)
}

// CreateFileUpload creates a file upload.
func (s *ImService) CreateFileUpload(ctx context.Context, req *v1.FileUploadRequest) (*v1.FileUploadResponse, error) {
	return s.enh.CreateFileUploadWithAuth(ctx, req)
}

// GetFileInfo gets file information.
func (s *ImService) GetFileInfo(ctx context.Context, req *v1.GetFileInfoRequest) (*v1.FileInfo, error) {
	return s.enh.GetFileInfoWithAuth(ctx, req)
}

// DeleteFile deletes a file.
func (s *ImService) DeleteFile(ctx context.Context, req *v1.DeleteFileRequest) (*emptypb.Empty, error) {
	return s.enh.DeleteFileWithAuth(ctx, req)
}

// UpdateUserPresence updates user presence.
func (s *ImService) UpdateUserPresence(ctx context.Context, req *v1.UpdatePresenceRequest) (*emptypb.Empty, error) {
	return s.enh.UpdateUserPresenceWithAuth(ctx, req)
}

// GetUserPresence gets user presence.
func (s *ImService) GetUserPresence(ctx context.Context, req *v1.GetUserPresenceRequest) (*v1.GetUserPresenceResponse, error) {
	return s.enh.GetUserPresenceWithAuth(ctx, req)
}

// EditMessage edits a message.
func (s *ImService) EditMessage(ctx context.Context, req *v1.EditMessageRequest) (*v1.ImMessage, error) {
	return s.enh.EditMessageWithAuth(ctx, req)
}

// PinMessage pins or unpins a message.
func (s *ImService) PinMessage(ctx context.Context, req *v1.PinMessageRequest) (*v1.ImMessage, error) {
	return s.enh.PinMessageWithAuth(ctx, req)
}

// GetPinnedMessages gets pinned messages.
func (s *ImService) GetPinnedMessages(ctx context.Context, req *v1.GetPinnedMessagesRequest) (*v1.GetPinnedMessagesResponse, error) {
	return s.enh.GetPinnedMessagesWithAuth(ctx, req)
}
