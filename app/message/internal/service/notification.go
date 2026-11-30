package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"google.golang.org/protobuf/types/known/emptypb"
)

type NotificationService struct {
	v1.UnimplementedNotificationServiceServer

	uc  *deliverybiz.NotificationUsecase
	log *slog.Logger
}

// NewNotificationService creates a new NotificationService.
func NewNotificationService(uc *deliverybiz.NotificationUsecase, logger *slog.Logger) *NotificationService {
	return &NotificationService{
		uc:  uc,
		log: logger,
	}
}

// CreateNotification creates a notification.
func (s *NotificationService) CreateNotification(ctx context.Context, req *v1.CreateNotificationRequest) (*v1.Notification, error) {
	return s.uc.CreateNotificationWithAuth(ctx, req)
}

// CreateBroadcastNotification creates broadcast notifications.
func (s *NotificationService) CreateBroadcastNotification(ctx context.Context, req *v1.CreateBroadcastNotificationRequest) (*v1.ListNotificationsResponse, error) {
	return s.uc.CreateBroadcastNotificationWithAuth(ctx, req)
}

// GetNotification gets a notification.
func (s *NotificationService) GetNotification(ctx context.Context, req *v1.GetNotificationRequest) (*v1.Notification, error) {
	return s.uc.GetNotificationWithAuth(ctx, req)
}

// ListNotifications lists notifications.
func (s *NotificationService) ListNotifications(ctx context.Context, req *v1.ListNotificationsRequest) (*v1.ListNotificationsResponse, error) {
	return s.uc.ListNotificationsWithAuth(ctx, req)
}

// MarkAsRead marks a notification as read.
func (s *NotificationService) MarkAsRead(ctx context.Context, req *v1.MarkAsReadRequest) (*v1.Notification, error) {
	return s.uc.MarkAsReadWithAuth(ctx, req)
}

// MarkAllAsRead marks all notifications as read.
func (s *NotificationService) MarkAllAsRead(ctx context.Context, req *v1.MarkAllAsReadRequest) (*emptypb.Empty, error) {
	return s.uc.MarkAllAsReadWithAuth(ctx, req)
}

// GetUnreadCount gets the unread count.
func (s *NotificationService) GetUnreadCount(ctx context.Context, req *v1.GetUnreadCountRequest) (*v1.GetUnreadCountResponse, error) {
	return s.uc.GetUnreadCountWithAuth(ctx, req)
}

// DeleteNotification deletes a notification.
func (s *NotificationService) DeleteNotification(ctx context.Context, req *v1.DeleteNotificationRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteNotificationWithAuth(ctx, req)
}
