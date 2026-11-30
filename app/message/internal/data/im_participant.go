package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imparticipant"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// imParticipantRepo implements biz.ImParticipantRepo.
type imParticipantRepo struct {
	data *Data
	log  *log.Helper
}

// NewImParticipantRepo creates a new ImParticipantRepo.
func NewImParticipantRepo(data *Data, logger log.Logger) biz.ImParticipantRepo {
	return &imParticipantRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// Create creates a new participant.
func (r *imParticipantRepo) Create(ctx context.Context, p *ent.ImParticipant) (*ent.ImParticipant, error) {
	po, err := r.data.db.ImParticipant.Create().
		SetID(idgen.NextId()).
		SetTenantID(p.TenantID).
		SetConversationID(p.ConversationID).
		SetUserID(p.UserID).
		SetRole(p.Role).
		SetMuted(p.Muted).
		SetJoinedAt(p.JoinedAt).
		SetStatus(p.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// FindAnyByConversationAndUser finds a participant regardless of active/left status.
func (r *imParticipantRepo) FindAnyByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error) {
	po, err := r.data.db.ImParticipant.Query().
		Where(
			imparticipant.ConversationIDEQ(conversationID),
			imparticipant.UserIDEQ(userID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrParticipantNotFound
		}
		return nil, err
	}
	return po, nil
}

// FindByConversationAndUser finds a participant by conversation and user.
func (r *imParticipantRepo) FindByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error) {
	po, err := r.data.db.ImParticipant.Query().
		Where(
			imparticipant.ConversationIDEQ(conversationID),
			imparticipant.UserIDEQ(userID),
			imparticipant.StatusEQ(1), // Active
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrParticipantNotFound
		}
		return nil, err
	}
	return po, nil
}

// ListByConversation lists participants by conversation.
func (r *imParticipantRepo) ListByConversation(ctx context.Context, conversationID int64) ([]*ent.ImParticipant, error) {
	pos, err := r.data.db.ImParticipant.Query().
		Where(
			imparticipant.ConversationIDEQ(conversationID),
			imparticipant.StatusEQ(1),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return pos, nil
}

// ListByUser lists participants by user.
func (r *imParticipantRepo) ListByUser(ctx context.Context, userID int64) ([]*ent.ImParticipant, error) {
	pos, err := r.data.db.ImParticipant.Query().
		Where(
			imparticipant.UserIDEQ(userID),
			imparticipant.StatusEQ(1),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return pos, nil
}

// Update updates a participant.
func (r *imParticipantRepo) Update(ctx context.Context, p *ent.ImParticipant) (*ent.ImParticipant, error) {
	update := r.data.db.ImParticipant.UpdateOneID(p.ID).
		SetRole(p.Role).
		SetMuted(p.Muted).
		SetStatus(p.Status)

	if p.LastReadMessageID != nil {
		update = update.SetLastReadMessageID(*p.LastReadMessageID)
	}
	if p.LastReadAt != nil {
		update = update.SetLastReadAt(*p.LastReadAt)
	}
	if p.LeftAt != nil {
		update = update.SetLeftAt(*p.LeftAt)
	} else if p.Status == 1 {
		update = update.ClearLeftAt()
	}

	po, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrParticipantNotFound
		}
		return nil, err
	}
	return po, nil
}

// Delete deletes a participant.
func (r *imParticipantRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.ImParticipant.DeleteOneID(id).Exec(ctx)
}

// Leave marks a participant as left.
func (r *imParticipantRepo) Leave(ctx context.Context, conversationID, userID int64) error {
	now := time.Now()
	return r.data.db.ImParticipant.Update().
		Where(
			imparticipant.ConversationIDEQ(conversationID),
			imparticipant.UserIDEQ(userID),
		).
		SetStatus(2). // Left
		SetLeftAt(now).
		Exec(ctx)
}
