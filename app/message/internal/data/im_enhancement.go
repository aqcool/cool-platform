package data

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/immessage"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imparticipant"
	"github.com/go-kratos/kratos/v2/log"
)

type imEnhancementRepo struct {
	data *Data
	log  *log.Helper
}

func NewIMEnhancementRepo(data *Data, logger log.Logger) biz.IMEnhancementRepo {
	return &imEnhancementRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *imEnhancementRepo) Search(ctx context.Context, query string, filters *biz.SearchFilters, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error) {
	o := &biz.ListOptions{Limit: 50}
	for _, opt := range opts {
		opt(o)
	}

	q := r.data.db.ImMessage.Query().
		Where(
			immessage.StatusEQ(1),
			immessage.ContentContains(query),
		)

	if filters != nil {
		if filters.ConversationID != nil {
			q = q.Where(immessage.ConversationID(*filters.ConversationID))
		}
		if filters.SenderID != nil {
			q = q.Where(immessage.SenderID(*filters.SenderID))
		}
		if filters.MessageType != nil {
			q = q.Where(immessage.TypeEQ(int(*filters.MessageType)))
		}
		if filters.StartTime != nil {
			q = q.Where(immessage.CreatedAtGTE(*filters.StartTime))
		}
		if filters.EndTime != nil {
			q = q.Where(immessage.CreatedAtLTE(*filters.EndTime))
		}
	}

	if o.Limit > 0 {
		q = q.Limit(o.Limit)
	}
	q = q.Order(ent.Desc(immessage.FieldCreatedAt))

	messages, err := q.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return toImMessages(messages), int32(len(messages)), nil
}

func (r *imEnhancementRepo) Edit(ctx context.Context, id int64, content string) (*ent.ImMessage, error) {
	po, err := r.data.db.ImMessage.UpdateOneID(id).
		SetContent(content).
		SetEditedAt(time.Now()).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toImMessage(po), nil
}

func (r *imEnhancementRepo) Pin(ctx context.Context, id int64, userID int64, pin bool) (*ent.ImMessage, error) {
	update := r.data.db.ImMessage.UpdateOneID(id).
		SetIsPinned(pin).
		SetUpdatedAt(time.Now())

	if pin {
		now := time.Now()
		update = update.SetPinnedAt(now).SetPinnedBy(userID)
	} else {
		update = update.ClearPinnedAt().ClearPinnedBy()
	}

	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return toImMessage(po), nil
}

func (r *imEnhancementRepo) GetPinned(ctx context.Context, conversationID int64) ([]*ent.ImMessage, error) {
	messages, err := r.data.db.ImMessage.Query().
		Where(
			immessage.ConversationID(conversationID),
			immessage.IsPinnedEQ(true),
			immessage.StatusEQ(1),
		).
		Order(ent.Desc(immessage.FieldPinnedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return toImMessages(messages), nil
}

func (r *imEnhancementRepo) GetReadStatus(ctx context.Context, messageID int64) (*biz.MessageReadStatus, error) {
	// Get message
	msg, err := r.data.db.ImMessage.Get(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Get all participants in the conversation
	participants, err := r.data.db.ImParticipant.Query().
		Where(imparticipant.ConversationID(msg.ConversationID), imparticipant.StatusEQ(1)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Parse read_by from message
	readByUserIDs := parseReadBy(msg.ReadBy)
	totalRecipients := int32(len(participants))
	readCount := int32(len(readByUserIDs))

	// Calculate unread user IDs
	unreadByUserIDs := make([]int64, 0)
	for _, p := range participants {
		if !containsInt64(readByUserIDs, p.UserID) {
			unreadByUserIDs = append(unreadByUserIDs, p.UserID)
		}
	}

	return &biz.MessageReadStatus{
		MessageID:       messageID,
		TotalRecipients: totalRecipients,
		ReadCount:       readCount,
		ReadByUserIDs:   readByUserIDs,
		UnreadByUserIDs: unreadByUserIDs,
	}, nil
}

func (r *imEnhancementRepo) MarkRead(ctx context.Context, messageID int64, userID int64) error {
	// Get message
	msg, err := r.data.db.ImMessage.Get(ctx, messageID)
	if err != nil {
		return err
	}

	// Parse existing read_by
	readBy := parseReadBy(msg.ReadBy)

	// Add user if not already in list
	if !containsInt64(readBy, userID) {
		readBy = append(readBy, userID)
	}

	// Update read_by
	readByJSON, err := json.Marshal(readBy)
	if err != nil {
		return err
	}

	return r.data.db.ImMessage.UpdateOneID(messageID).
		SetReadBy(string(readByJSON)).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// Helper functions

func parseReadBy(readBy *string) []int64 {
	if readBy == nil || *readBy == "" {
		return []int64{}
	}

	var ids []int64
	if err := json.Unmarshal([]byte(*readBy), &ids); err != nil {
		return []int64{}
	}
	return ids
}

func containsInt64(ids []int64, id int64) bool {
	for _, i := range ids {
		if i == id {
			return true
		}
	}
	return false
}

func toImMessages(messages []*ent.ImMessage) []*ent.ImMessage {
	result := make([]*ent.ImMessage, len(messages))
	for i, m := range messages {
		result[i] = toImMessage(m)
	}
	return result
}

func toImMessage(po *ent.ImMessage) *ent.ImMessage {
	return &ent.ImMessage{
		ID:             po.ID,
		TenantID:       po.TenantID,
		ConversationID: po.ConversationID,
		SenderID:       po.SenderID,
		Type:           po.Type,
		Content:        po.Content,
		Extra:          po.Extra,
		ReplyToID:      po.ReplyToID,
		ReadBy:         po.ReadBy,
		RecalledAt:     po.RecalledAt,
		EditedAt:       po.EditedAt,
		Status:         po.Status,
		CreatedAt:      po.CreatedAt,
		UpdatedAt:      po.UpdatedAt,
	}
}
