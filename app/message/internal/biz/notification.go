package biz

import (
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"context"
	

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/pkg/auth"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// NotificationType is the type of notification.
type NotificationType int

const (
	NotificationTypeSystem NotificationType = 1 // 系统通知
	NotificationTypeUser   NotificationType = 2 // 用户消息
	NotificationTypeAlert  NotificationType = 3 // 告警
)

// Priority is the priority of notification.
type Priority int

const (
	PriorityNormal    Priority = 1 // 普通
	PriorityImportant Priority = 2 // 重要
	PriorityUrgent    Priority = 3 // 紧急
)

// NotificationStatus is the status of notification.
type NotificationStatus int

const (
	NotificationStatusUnread  NotificationStatus = 1 // 未读
	NotificationStatusRead    NotificationStatus = 2 // 已读
	NotificationStatusDeleted NotificationStatus = 3 // 删除
)


// NotificationRepo is the notification repository interface.
type NotificationRepo interface {
	Create(ctx context.Context, notification *ent.Notification) (*ent.Notification, error)
	BatchCreate(ctx context.Context, notifications []*ent.Notification) ([]*ent.Notification, error)
	FindByID(ctx context.Context, id int64) (*ent.Notification, error)
	ListByReceiver(ctx context.Context, tenantID, receiverID int64, opts ...ListOption) ([]*ent.Notification, int32, error)
	MarkAsRead(ctx context.Context, id int64) (*ent.Notification, error)
	MarkAllAsRead(ctx context.Context, tenantID, receiverID int64, notificationType *NotificationType) error
	GetUnreadCount(ctx context.Context, tenantID, receiverID int64, notificationType *NotificationType) (int32, map[NotificationType]int32, error)
	Delete(ctx context.Context, id int64) error
}

// NotificationUsecase is the notification usecase.
type NotificationUsecase struct {
	repo NotificationRepo
	log  *log.Helper
}

// NewNotificationUsecase creates a new NotificationUsecase.
func NewNotificationUsecase(repo NotificationRepo, logger log.Logger) *NotificationUsecase {
	return &NotificationUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// CreateNotification creates a new notification.
func (uc *NotificationUsecase) CreateNotification(ctx context.Context, notification *ent.Notification) (*ent.Notification, error) {
	return uc.repo.Create(ctx, notification)
}

// CreateBroadcastNotification creates broadcast notifications.
func (uc *NotificationUsecase) CreateBroadcastNotification(ctx context.Context, notifications []*ent.Notification) ([]*ent.Notification, error) {
	return uc.repo.BatchCreate(ctx, notifications)
}

// GetNotification gets a notification by ID.
func (uc *NotificationUsecase) GetNotification(ctx context.Context, id int64) (*ent.Notification, error) {
	return uc.repo.FindByID(ctx, id)
}

// ListNotifications lists notifications for a receiver.
func (uc *NotificationUsecase) ListNotifications(ctx context.Context, tenantID, receiverID int64, opts ...ListOption) ([]*ent.Notification, int32, error) {
	return uc.repo.ListByReceiver(ctx, tenantID, receiverID, opts...)
}

// MarkAsRead marks a notification as read.
func (uc *NotificationUsecase) MarkAsRead(ctx context.Context, id int64) (*ent.Notification, error) {
	return uc.repo.MarkAsRead(ctx, id)
}

// MarkAllAsRead marks all notifications as read for a receiver.
func (uc *NotificationUsecase) MarkAllAsRead(ctx context.Context, tenantID, receiverID int64, notificationType *NotificationType) error {
	return uc.repo.MarkAllAsRead(ctx, tenantID, receiverID, notificationType)
}

// GetUnreadCount gets the unread count for a receiver.
func (uc *NotificationUsecase) GetUnreadCount(ctx context.Context, tenantID, receiverID int64, notificationType *NotificationType) (int32, map[NotificationType]int32, error) {
	return uc.repo.GetUnreadCount(ctx, tenantID, receiverID, notificationType)
}

// DeleteNotification deletes a notification.
func (uc *NotificationUsecase) DeleteNotification(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// CreateNotificationWithAuth creates a notification with auth check.
func (uc *NotificationUsecase) CreateNotificationWithAuth(ctx context.Context, req *v1.CreateNotificationRequest) (*v1.Notification, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	notification := &ent.Notification{
		TenantID:   a.TenantID,
		ReceiverID: req.ReceiverId,
		Type:       int(req.Type),
		Title:      req.Title,
		Content:    req.Content,
		Data:       optionalString(req.Data),
		Priority:   int(req.Priority),
		Status:     int(NotificationStatusUnread),
	}
	if req.SenderId > 0 {
		notification.SenderID = &req.SenderId
	}

	result, err := uc.CreateNotification(ctx, notification)
	if err != nil {
		return nil, err
	}

	return convertNotificationToProto(result), nil
}

// CreateBroadcastNotificationWithAuth creates broadcast notifications with auth check.
func (uc *NotificationUsecase) CreateBroadcastNotificationWithAuth(ctx context.Context, req *v1.CreateBroadcastNotificationRequest) (*v1.ListNotificationsResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	notifications := make([]*ent.Notification, len(req.ReceiverIds))
	for i, receiverID := range req.ReceiverIds {
		notifications[i] = &ent.Notification{
			TenantID:   a.TenantID,
			ReceiverID: receiverID,
			Type:       int(req.Type),
			Title:      req.Title,
			Content:    req.Content,
			Data:       optionalString(req.Data),
			Priority:   int(req.Priority),
			Status:     int(NotificationStatusUnread),
		}
	}

	results, err := uc.CreateBroadcastNotification(ctx, notifications)
	if err != nil {
		return nil, err
	}

	notificationSet := &v1.ListNotificationsResponse{
		Items: make([]*v1.Notification, len(results)),
		Total: int32(len(results)),
	}
	for i, n := range results {
		notificationSet.Items[i] = convertNotificationToProto(n)
	}

	return notificationSet, nil
}

// GetNotificationWithAuth gets a notification with auth check.
func (uc *NotificationUsecase) GetNotificationWithAuth(ctx context.Context, req *v1.GetNotificationRequest) (*v1.Notification, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	notification, err := uc.GetNotification(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Check if user has access to this notification
	if notification.TenantID != a.TenantID || notification.ReceiverID != a.UserID {
		return nil, auth.ErrForbidden
	}

	return convertNotificationToProto(notification), nil
}

// ListNotificationsWithAuth lists notifications with auth check.
func (uc *NotificationUsecase) ListNotificationsWithAuth(ctx context.Context, req *v1.ListNotificationsRequest) (*v1.ListNotificationsResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	offset := int((page - 1) * pageSize)

	notifications, total, err := uc.ListNotifications(ctx, a.TenantID, a.UserID,
		ListLimit(int(pageSize)),
		ListOffset(offset),
	)
	if err != nil {
		return nil, err
	}

	notificationSet := &v1.ListNotificationsResponse{
		Items: make([]*v1.Notification, len(notifications)),
		Total: total,
	}
	for i, n := range notifications {
		notificationSet.Items[i] = convertNotificationToProto(n)
	}

	return notificationSet, nil
}

// MarkAsReadWithAuth marks a notification as read with auth check.
func (uc *NotificationUsecase) MarkAsReadWithAuth(ctx context.Context, req *v1.MarkAsReadRequest) (*v1.Notification, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// First get the notification to check ownership
	notification, err := uc.GetNotification(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Check if user has access to this notification
	if notification.TenantID != a.TenantID || notification.ReceiverID != a.UserID {
		return nil, auth.ErrForbidden
	}

	result, err := uc.MarkAsRead(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertNotificationToProto(result), nil
}

// MarkAllAsReadWithAuth marks all notifications as read with auth check.
func (uc *NotificationUsecase) MarkAllAsReadWithAuth(ctx context.Context, req *v1.MarkAllAsReadRequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	var notificationType *NotificationType
	if req.Type > 0 {
		t := NotificationType(req.Type)
		notificationType = &t
	}

	err := uc.MarkAllAsRead(ctx, a.TenantID, a.UserID, notificationType)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GetUnreadCountWithAuth gets the unread count with auth check.
func (uc *NotificationUsecase) GetUnreadCountWithAuth(ctx context.Context, req *v1.GetUnreadCountRequest) (*v1.GetUnreadCountResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	var notificationType *NotificationType
	if req.Type > 0 {
		t := NotificationType(req.Type)
		notificationType = &t
	}

	count, countByType, err := uc.GetUnreadCount(ctx, a.TenantID, a.UserID, notificationType)
	if err != nil {
		return nil, err
	}

	return &v1.GetUnreadCountResponse{
		Count:       count,
		CountByType: convertCountByType(countByType),
	}, nil
}

// DeleteNotificationWithAuth deletes a notification with auth check.
func (uc *NotificationUsecase) DeleteNotificationWithAuth(ctx context.Context, req *v1.DeleteNotificationRequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// First get the notification to check ownership
	notification, err := uc.GetNotification(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// Check if user has access to this notification
	if notification.TenantID != a.TenantID || notification.ReceiverID != a.UserID {
		return nil, auth.ErrForbidden
	}

	err = uc.DeleteNotification(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// optionalString returns a pointer to the string if it's not empty.
func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// convertNotificationToProto converts a Notification to v1.Notification.
func convertNotificationToProto(n *ent.Notification) *v1.Notification {
	notification := &v1.Notification{
		Id:         n.ID,
		TenantId:   n.TenantID,
		ReceiverId: n.ReceiverID,
		Type:       int32(n.Type),
		Title:      n.Title,
		Content:    n.Content,
		Priority:   int32(n.Priority),
		Status:     int32(n.Status),
		CreatedAt:  timestamppb.New(n.CreatedAt),
		UpdatedAt:  timestamppb.New(n.UpdatedAt),
	}
	if n.SenderID != nil {
		notification.SenderId = *n.SenderID
	}
	if n.Data != nil {
		notification.Data = *n.Data
	}
	if n.ReadAt != nil {
		notification.ReadAt = timestamppb.New(*n.ReadAt)
	}
	return notification
}

// convertCountByType converts map[NotificationType]int32 to map[int32]int32.
func convertCountByType(m map[NotificationType]int32) map[int32]int32 {
	result := make(map[int32]int32)
	for k, v := range m {
		result[int32(k)] = v
	}
	return result
}
