package data

import (
	"context"
	"log/slog"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imconversation"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imparticipant"
	"github.com/yitter/idgenerator-go/idgen"
)

// imConversationRepo implements biz.ImConversationRepo.
type imConversationRepo struct {
	data *Data
	log  *slog.Logger
}

// NewImConversationRepo creates a new ImConversationRepo.
func NewImConversationRepo(data *Data, logger *slog.Logger) imbiz.ImConversationRepo {
	return &imConversationRepo{
		data: data,
		log:  logger,
	}
}

// Create creates a new conversation.
func (r *imConversationRepo) Create(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error) {
	po, err := r.data.db.ImConversation.Create().
		SetID(idgen.NextId()).
		SetTenantID(conv.TenantID).
		SetType(int(conv.Type)).
		SetNillableName(conv.Name).
		SetNillableAvatar(conv.Avatar).
		SetOwnerID(conv.OwnerID).
		SetStatus(int(conv.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// FindByID finds a conversation by ID.
func (r *imConversationRepo) FindByID(ctx context.Context, id int64) (*ent.ImConversation, error) {
	po, err := r.data.db.ImConversation.Query().
		Where(imconversation.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, imbiz.ErrConversationNotFound
		}
		return nil, err
	}
	return po, nil
}

// ListByUser lists conversations for a user.
func (r *imConversationRepo) ListByUser(ctx context.Context, tenantID, userID int64, opts ...biz.ListOption) ([]*ent.ImConversation, int32, error) {
	o := biz.ListOptions{Limit: 50}
	for _, opt := range opts {
		opt(&o)
	}

	participants, err := r.data.db.ImParticipant.Query().
		Where(
			imparticipant.TenantIDEQ(tenantID),
			imparticipant.UserIDEQ(userID),
			imparticipant.StatusEQ(1),
		).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(participants) == 0 {
		return []*ent.ImConversation{}, 0, nil
	}

	conversationIDs := make([]int64, 0, len(participants))
	for _, participant := range participants {
		conversationIDs = append(conversationIDs, participant.ConversationID)
	}

	query := r.data.db.ImConversation.Query().
		Where(
			imconversation.TenantIDEQ(tenantID),
			imconversation.IDIn(conversationIDs...),
			imconversation.StatusEQ(int(imbiz.ConversationStatusActive)),
		)

	// Default ordering by last message time
	query.Order(imconversation.ByLastMessageAt(sql.OrderDesc()))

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

// Update updates a conversation.
func (r *imConversationRepo) Update(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error) {
	update := r.data.db.ImConversation.UpdateOneID(conv.ID).
		SetNillableName(conv.Name).
		SetNillableAvatar(conv.Avatar).
		SetStatus(int(conv.Status))

	if conv.LastMessageID != nil {
		update = update.SetLastMessageID(*conv.LastMessageID)
	}
	if conv.LastMessageAt != nil {
		update = update.SetLastMessageAt(*conv.LastMessageAt)
	}

	po, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, imbiz.ErrConversationNotFound
		}
		return nil, err
	}
	return po, nil
}

// Delete deletes a conversation.
func (r *imConversationRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.ImConversation.DeleteOneID(id).Exec(ctx)
}
