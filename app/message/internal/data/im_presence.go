package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imparticipant"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/impresence"
	"github.com/go-kratos/kratos/v2/log"
)

type imPresenceRepo struct {
	data *Data
	log  *log.Helper
}

func NewIMPresenceRepo(data *Data, logger log.Logger) biz.IMPresenceRepo {
	return &imPresenceRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *imPresenceRepo) Get(ctx context.Context, userID int64) (*ent.IMPresence, error) {
	po, err := r.data.db.IMPresence.Query().
		Where(impresence.UserID(userID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// Return offline status if not found
			return &ent.IMPresence{
				UserID: userID,
				Status: string(biz.PresenceOffline),
			}, nil
		}
		return nil, err
	}
	return po, nil
}

func (r *imPresenceRepo) Update(ctx context.Context, presence *ent.IMPresence) (*ent.IMPresence, error) {
	// Try to get existing record
	existing, err := r.data.db.IMPresence.Query().
		Where(impresence.TenantID(presence.TenantID), impresence.UserID(presence.UserID)).
		Only(ctx)

	if ent.IsNotFound(err) {
		// Create new
		po, err := r.data.db.IMPresence.Create().
			SetTenantID(presence.TenantID).
			SetUserID(presence.UserID).
			SetStatus(string(presence.Status)).
			SetNillableDevice(presence.Device).
			SetNillableLastSeen(presence.LastSeen).
			Save(ctx)
		if err != nil {
			return nil, err
		}
		return po, nil
	}

	if err != nil {
		return nil, err
	}

	// Update existing
	po, err := existing.Update().
		SetStatus(string(presence.Status)).
		SetNillableDevice(presence.Device).
		SetNillableLastSeen(presence.LastSeen).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *imPresenceRepo) ListByConversation(ctx context.Context, conversationID int64) ([]*ent.IMPresence, error) {
	// Get all participants in the conversation
	participants, err := r.data.db.ImParticipant.Query().
		Where(imparticipant.ConversationID(conversationID), imparticipant.StatusEQ(1)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int64, len(participants))
	for i, p := range participants {
		userIDs[i] = p.UserID
	}

	if len(userIDs) == 0 {
		return []*ent.IMPresence{}, nil
	}

	// Get presence for all participants
	presences, err := r.data.db.IMPresence.Query().
		Where(impresence.UserIDIn(userIDs...)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Create result with offline for missing users
	result := make([]*ent.IMPresence, len(userIDs))
	for i, userID := range userIDs {
		found := false
		for _, p := range presences {
			if p.UserID == userID {
				result[i] = p
				found = true
				break
			}
		}
		if !found {
			result[i] = &ent.IMPresence{
				UserID: userID,
				Status: string(biz.PresenceOffline),
			}
		}
	}

	return result, nil
}

