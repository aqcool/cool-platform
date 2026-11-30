package data

import (
	"context"
	"log/slog"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/notification"
	"github.com/yitter/idgenerator-go/idgen"
)

// notificationRepo implements biz.NotificationRepo.
type notificationRepo struct {
	data *Data
	log  *slog.Logger
}

// NewNotificationRepo creates a new NotificationRepo.
func NewNotificationRepo(data *Data, logger *slog.Logger) deliverybiz.NotificationRepo {
	return &notificationRepo{
		data: data,
		log:  logger,
	}
}

// Create creates a new notification.
func (r *notificationRepo) Create(ctx context.Context, n *ent.Notification) (*ent.Notification, error) {
	po, err := r.data.db.Notification.Create().
		SetID(idgen.NextId()).
		SetTenantID(n.TenantID).
		SetReceiverID(n.ReceiverID).
		SetNillableSenderID(n.SenderID).
		SetType(int(n.Type)).
		SetTitle(n.Title).
		SetContent(n.Content).
		SetNillableData(n.Data).
		SetPriority(int(n.Priority)).
		SetStatus(int(n.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// BatchCreate creates multiple notifications.
func (r *notificationRepo) BatchCreate(ctx context.Context, notifications []*ent.Notification) ([]*ent.Notification, error) {
	if len(notifications) == 0 {
		return nil, nil
	}

	bulk := make([]*ent.NotificationCreate, len(notifications))
	for i, n := range notifications {
		bulk[i] = r.data.db.Notification.Create().
			SetID(idgen.NextId()).
			SetTenantID(n.TenantID).
			SetReceiverID(n.ReceiverID).
			SetNillableSenderID(n.SenderID).
			SetType(int(n.Type)).
			SetTitle(n.Title).
			SetContent(n.Content).
			SetNillableData(n.Data).
			SetPriority(int(n.Priority)).
			SetStatus(int(n.Status))
	}

	pos, err := r.data.db.Notification.CreateBulk(bulk...).Save(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*ent.Notification, len(pos))
	for i, po := range pos {
		result[i] = po
	}
	return result, nil
}

// FindByID finds a notification by ID.
func (r *notificationRepo) FindByID(ctx context.Context, id int64) (*ent.Notification, error) {
	po, err := r.data.db.Notification.Query().
		Where(notification.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, deliverybiz.ErrNotificationNotFound
		}
		return nil, err
	}
	return po, nil
}

// ListByReceiver lists notifications for a receiver.
func (r *notificationRepo) ListByReceiver(ctx context.Context, tenantID, receiverID int64, opts ...biz.ListOption) ([]*ent.Notification, int32, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Notification.Query().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.ReceiverIDEQ(receiverID),
		)

	// Apply AIP filter (预留扩展点)
	// 当需要支持Google AIP标准的过滤时,在此处实现

	// Default ordering by creation time (newest first)
	query.Order(notification.ByCreatedAt(sql.OrderDesc()))

	// Get total count
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if o.Offset > 0 {
		query = query.Offset(o.Offset)
	}
	if o.Limit > 0 {
		query = query.Limit(o.Limit)
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*ent.Notification, len(pos))
	for i, po := range pos {
		result[i] = po
	}
	return result, int32(total), nil
}

// MarkAsRead marks a notification as read.
func (r *notificationRepo) MarkAsRead(ctx context.Context, id int64) (*ent.Notification, error) {
	now := time.Now()
	po, err := r.data.db.Notification.UpdateOneID(id).
		SetStatus(int(deliverybiz.NotificationStatusRead)).
		SetReadAt(now).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, deliverybiz.ErrNotificationNotFound
		}
		return nil, err
	}
	return po, nil
}

// MarkAllAsRead marks all notifications as read for a receiver.
func (r *notificationRepo) MarkAllAsRead(ctx context.Context, tenantID, receiverID int64, notificationType *deliverybiz.NotificationType) error {
	now := time.Now()
	query := r.data.db.Notification.Update().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.ReceiverIDEQ(receiverID),
			notification.StatusEQ(int(deliverybiz.NotificationStatusUnread)),
		)
	if notificationType != nil {
		query = query.Where(notification.TypeEQ(int(*notificationType)))
	}
	_, err := query.
		SetStatus(int(deliverybiz.NotificationStatusRead)).
		SetReadAt(now).
		Save(ctx)
	return err
}

// GetUnreadCount gets the unread count for a receiver.
func (r *notificationRepo) GetUnreadCount(ctx context.Context, tenantID, receiverID int64, notificationType *deliverybiz.NotificationType) (int32, map[deliverybiz.NotificationType]int32, error) {
	query := r.data.db.Notification.Query().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.ReceiverIDEQ(receiverID),
			notification.StatusEQ(int(deliverybiz.NotificationStatusUnread)),
		)
	if notificationType != nil {
		query = query.Where(notification.TypeEQ(int(*notificationType)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return 0, nil, err
	}

	// Get count by type
	countByType := make(map[deliverybiz.NotificationType]int32)
	if notificationType == nil {
		typeCounts, err := r.data.db.Notification.Query().
			Where(
				notification.TenantIDEQ(tenantID),
				notification.ReceiverIDEQ(receiverID),
				notification.StatusEQ(int(deliverybiz.NotificationStatusUnread)),
			).
			GroupBy(notification.FieldType).
			Aggregate(ent.Count()).
			Ints(ctx)
		if err == nil && len(typeCounts) >= 3 {
			countByType[deliverybiz.NotificationTypeSystem] = int32(typeCounts[0])
			if len(typeCounts) > 1 {
				countByType[deliverybiz.NotificationTypeUser] = int32(typeCounts[1])
			}
			if len(typeCounts) > 2 {
				countByType[deliverybiz.NotificationTypeAlert] = int32(typeCounts[2])
			}
		}
	}

	return int32(total), countByType, nil
}

// Delete deletes a notification.
func (r *notificationRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.Notification.DeleteOneID(id).Exec(ctx)
}
