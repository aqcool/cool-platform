package data

import (
	"context"
	"log/slog"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/immessage"
	"github.com/yitter/idgenerator-go/idgen"
)

// imMessageRepo implements biz.ImMessageRepo.
type imMessageRepo struct {
	data *Data
	log  *slog.Logger
}

// NewImMessageRepo creates a new ImMessageRepo.
func NewImMessageRepo(data *Data, logger *slog.Logger) imbiz.ImMessageRepo {
	return &imMessageRepo{
		data: data,
		log:  logger,
	}
}

// Create creates a new message.
func (r *imMessageRepo) Create(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error) {
	po, err := r.data.db.ImMessage.Create().
		SetID(idgen.NextId()).
		SetTenantID(msg.TenantID).
		SetConversationID(msg.ConversationID).
		SetSenderID(msg.SenderID).
		SetType(int(msg.Type)).
		SetContent(msg.Content).
		SetNillableExtra(msg.Extra).
		SetNillableReplyToID(msg.ReplyToID).
		SetStatus(int(msg.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// FindByID finds a message by ID.
func (r *imMessageRepo) FindByID(ctx context.Context, id int64) (*ent.ImMessage, error) {
	po, err := r.data.db.ImMessage.Query().
		Where(immessage.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, imbiz.ErrMessageNotFound
		}
		return nil, err
	}
	return po, nil
}

// GetHistory gets message history.
func (r *imMessageRepo) GetHistory(ctx context.Context, conversationID int64, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error) {
	o := biz.ListOptions{Limit: 50}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.ImMessage.Query().
		Where(
			immessage.ConversationIDEQ(conversationID),
			immessage.StatusEQ(int(imbiz.MessageStatusNormal)),
		)

	// Default to descending order (newest first)
	query.Order(immessage.ByCreatedAt(sql.OrderDesc()))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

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

	return pos, int32(total), nil
}

// Update updates a message.
func (r *imMessageRepo) Update(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error) {
	po, err := r.data.db.ImMessage.UpdateOneID(msg.ID).
		SetNillableReadBy(msg.ReadBy).
		SetStatus(int(msg.Status)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, imbiz.ErrMessageNotFound
		}
		return nil, err
	}
	return po, nil
}

// Recall recalls a message.
func (r *imMessageRepo) Recall(ctx context.Context, id int64) (*ent.ImMessage, error) {
	now := time.Now()
	po, err := r.data.db.ImMessage.UpdateOneID(id).
		SetRecalledAt(now).
		SetStatus(int(imbiz.MessageStatusRecalled)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, imbiz.ErrMessageNotFound
		}
		return nil, err
	}
	return po, nil
}
