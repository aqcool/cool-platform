package im

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

type stubConvRepo struct {
	convs map[int64]*ent.ImConversation
}

func (r *stubConvRepo) Create(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error) {
	return conv, nil
}
func (r *stubConvRepo) FindByID(ctx context.Context, id int64) (*ent.ImConversation, error) {
	if c, ok := r.convs[id]; ok {
		return c, nil
	}
	return nil, ErrConversationNotFound
}
func (r *stubConvRepo) ListByUser(ctx context.Context, tenantID, userID int64, opts ...biz.ListOption) ([]*ent.ImConversation, int32, error) {
	return nil, 0, nil
}
func (r *stubConvRepo) Update(ctx context.Context, conv *ent.ImConversation) (*ent.ImConversation, error) {
	r.convs[conv.ID] = conv
	return conv, nil
}
func (r *stubConvRepo) Delete(ctx context.Context, id int64) error { return nil }

type stubMsgRepo struct {
	msgs map[int64]*ent.ImMessage
}

func (r *stubMsgRepo) Create(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error) {
	return msg, nil
}
func (r *stubMsgRepo) FindByID(ctx context.Context, id int64) (*ent.ImMessage, error) {
	if m, ok := r.msgs[id]; ok {
		return m, nil
	}
	return nil, ErrMessageNotFound
}
func (r *stubMsgRepo) GetHistory(ctx context.Context, conversationID int64, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error) {
	return nil, 0, nil
}
func (r *stubMsgRepo) Update(ctx context.Context, msg *ent.ImMessage) (*ent.ImMessage, error) {
	return msg, nil
}
func (r *stubMsgRepo) Recall(ctx context.Context, id int64) (*ent.ImMessage, error) {
	return nil, nil
}

type stubPartRepo struct {
	parts   map[[2]int64]*ent.ImParticipant
	created []*ent.ImParticipant
	updated []*ent.ImParticipant
}

func (r *stubPartRepo) Create(ctx context.Context, participant *ent.ImParticipant) (*ent.ImParticipant, error) {
	if r.parts == nil {
		r.parts = make(map[[2]int64]*ent.ImParticipant)
	}
	r.parts[[2]int64{participant.ConversationID, participant.UserID}] = participant
	r.created = append(r.created, participant)
	return participant, nil
}
func (r *stubPartRepo) FindAnyByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error) {
	if p, ok := r.parts[[2]int64{conversationID, userID}]; ok {
		return p, nil
	}
	return nil, ErrParticipantNotFound
}
func (r *stubPartRepo) FindByConversationAndUser(ctx context.Context, conversationID, userID int64) (*ent.ImParticipant, error) {
	if p, ok := r.parts[[2]int64{conversationID, userID}]; ok && p.Status == 1 {
		return p, nil
	}
	return nil, ErrParticipantNotFound
}
func (r *stubPartRepo) ListByConversation(ctx context.Context, conversationID int64) ([]*ent.ImParticipant, error) {
	var res []*ent.ImParticipant
	for k, p := range r.parts {
		if k[0] == conversationID && p.Status == 1 {
			res = append(res, p)
		}
	}
	return res, nil
}
func (r *stubPartRepo) ListByUser(ctx context.Context, userID int64) ([]*ent.ImParticipant, error) {
	return nil, nil
}
func (r *stubPartRepo) Update(ctx context.Context, participant *ent.ImParticipant) (*ent.ImParticipant, error) {
	r.updated = append(r.updated, participant)
	return participant, nil
}
func (r *stubPartRepo) Delete(ctx context.Context, id int64) error { return nil }

type stubEnhanceRepo struct {
	lastTenantID int64
	lastUserID   int64
	lastQuery    string
	lastFilters  *SearchFilters
	searchCalls  int
	markReadIDs  []int64
}

func (r *stubEnhanceRepo) Search(ctx context.Context, tenantID, userID int64, query string, filters *SearchFilters, opts ...biz.ListOption) ([]*ent.ImMessage, int32, error) {
	r.searchCalls++
	r.lastTenantID = tenantID
	r.lastUserID = userID
	r.lastQuery = query
	r.lastFilters = filters
	return []*ent.ImMessage{}, 0, nil
}
func (r *stubEnhanceRepo) Edit(ctx context.Context, id int64, content string) (*ent.ImMessage, error) {
	return nil, nil
}
func (r *stubEnhanceRepo) Pin(ctx context.Context, id int64, userID int64, pin bool) (*ent.ImMessage, error) {
	return nil, nil
}
func (r *stubEnhanceRepo) GetPinned(ctx context.Context, conversationID int64) ([]*ent.ImMessage, error) {
	return nil, nil
}
func (r *stubEnhanceRepo) GetReadStatus(ctx context.Context, messageID int64) (*MessageReadStatus, error) {
	return nil, nil
}
func (r *stubEnhanceRepo) MarkRead(ctx context.Context, messageID int64, userID int64) error {
	r.markReadIDs = append(r.markReadIDs, messageID)
	return nil
}

type stubPresenceRepo struct {
	presences map[int64]*ent.IMPresence
}

func (r *stubPresenceRepo) Get(ctx context.Context, userID int64) (*ent.IMPresence, error) {
	if p, ok := r.presences[userID]; ok {
		return p, nil
	}
	return &ent.IMPresence{UserID: userID, Status: string(PresenceOffline)}, nil
}
func (r *stubPresenceRepo) Update(ctx context.Context, presence *ent.IMPresence) (*ent.IMPresence, error) {
	if r.presences == nil {
		r.presences = make(map[int64]*ent.IMPresence)
	}
	r.presences[presence.UserID] = presence
	return presence, nil
}
func (r *stubPresenceRepo) ListByConversation(ctx context.Context, conversationID int64) ([]*ent.IMPresence, error) {
	return nil, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func userContext(tenantID, userID int64) context.Context {
	return authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   strconv.FormatInt(userID, 10),
		UserID:      userID,
		TenantID:    tenantID,
		TokenID:     "jti-test",
		ExpiresAt:   time.Now().Add(time.Hour),
	})
}

func TestSearchMessages_EnforcesTenantAndParticipantIsolation(t *testing.T) {
	partRepo := &stubPartRepo{
		parts: map[[2]int64]*ent.ImParticipant{
			{100, 10}: {TenantID: 1, ConversationID: 100, UserID: 10, Status: 1},
			{200, 10}: {TenantID: 2, ConversationID: 200, UserID: 10, Status: 1}, // 其他租户
		},
	}
	enhRepo := &stubEnhanceRepo{}
	uc := NewIMEnhancementUsecase(nil, nil, enhRepo, nil, partRepo, nil, testLogger())

	t.Run("without conversation_id passes tenantID and userID to repo", func(t *testing.T) {
		_, _, err := uc.SearchMessages(context.Background(), 1, 10, "secret", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if enhRepo.searchCalls != 1 || enhRepo.lastTenantID != 1 || enhRepo.lastUserID != 10 {
			t.Fatalf("expected repo Search(tenantID=1, userID=10), got calls=%d tenant=%d user=%d",
				enhRepo.searchCalls, enhRepo.lastTenantID, enhRepo.lastUserID)
		}
	})

	t.Run("rejects invalid tenant or user", func(t *testing.T) {
		if _, _, err := uc.SearchMessages(context.Background(), 0, 10, "secret", nil); !errors.Is(err, authn.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized for tenantID=0, got %v", err)
		}
		if _, _, err := uc.SearchMessages(context.Background(), 1, 0, "secret", nil); !errors.Is(err, authn.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized for userID=0, got %v", err)
		}
	})

	t.Run("rejects conversation user is not participating in", func(t *testing.T) {
		convID := int64(999)
		_, _, err := uc.SearchMessages(context.Background(), 1, 10, "secret", &SearchFilters{ConversationID: &convID})
		if !errors.Is(err, ErrParticipantNotFound) {
			t.Fatalf("expected ErrParticipantNotFound, got %v", err)
		}
	})

	t.Run("rejects conversation from another tenant", func(t *testing.T) {
		convID := int64(200)
		_, _, err := uc.SearchMessages(context.Background(), 1, 10, "secret", &SearchFilters{ConversationID: &convID})
		if !errors.Is(err, ErrParticipantNotFound) {
			t.Fatalf("expected ErrParticipantNotFound for cross-tenant conversation, got %v", err)
		}
	})

	t.Run("allows conversation in same tenant where user is active participant", func(t *testing.T) {
		convID := int64(100)
		prevCalls := enhRepo.searchCalls
		_, _, err := uc.SearchMessages(context.Background(), 1, 10, "hello", &SearchFilters{ConversationID: &convID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if enhRepo.searchCalls != prevCalls+1 || enhRepo.lastTenantID != 1 || enhRepo.lastUserID != 10 {
			t.Fatalf("expected repo Search called with tenant=1 user=10")
		}
	})
}

func TestJoinConversationWithAuth_ForbidsPrivateAndCrossTenant(t *testing.T) {
	now := time.Now()
	convRepo := &stubConvRepo{
		convs: map[int64]*ent.ImConversation{
			1: {ID: 1, TenantID: 1, Type: int(ConversationTypePrivate), OwnerID: 10, Status: int(ConversationStatusActive), CreatedAt: now, UpdatedAt: now},
			2: {ID: 2, TenantID: 1, Type: int(ConversationTypeGroup), OwnerID: 10, Status: int(ConversationStatusActive), CreatedAt: now, UpdatedAt: now},
			3: {ID: 3, TenantID: 2, Type: int(ConversationTypeGroup), OwnerID: 20, Status: int(ConversationStatusActive), CreatedAt: now, UpdatedAt: now},
			4: {ID: 4, TenantID: 1, Type: int(ConversationTypeGroup), OwnerID: 10, Status: int(ConversationStatusDisabled), CreatedAt: now, UpdatedAt: now},
		},
	}
	partRepo := &stubPartRepo{parts: map[[2]int64]*ent.ImParticipant{}}
	uc := NewImUsecase(convRepo, &stubMsgRepo{}, partRepo, testLogger())

	t.Run("same-tenant user cannot join private conversation", func(t *testing.T) {
		_, err := uc.JoinConversationWithAuth(userContext(1, 99), &v1.JoinConversationRequest{ConversationId: 1})
		if !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("expected ErrForbidden for private conversation join, got %v", err)
		}
		if len(partRepo.created) != 0 {
			t.Fatalf("expected no participant created for private conversation")
		}
	})

	t.Run("cross-tenant user cannot join group conversation", func(t *testing.T) {
		_, err := uc.JoinConversationWithAuth(userContext(1, 99), &v1.JoinConversationRequest{ConversationId: 3})
		if !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("expected ErrForbidden for cross-tenant join, got %v", err)
		}
	})

	t.Run("cannot join disabled group conversation", func(t *testing.T) {
		_, err := uc.JoinConversationWithAuth(userContext(1, 99), &v1.JoinConversationRequest{ConversationId: 4})
		if !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("expected ErrForbidden for disabled conversation, got %v", err)
		}
	})

	t.Run("same-tenant user can join active group conversation", func(t *testing.T) {
		conv, err := uc.JoinConversationWithAuth(userContext(1, 99), &v1.JoinConversationRequest{ConversationId: 2})
		if err != nil {
			t.Fatalf("expected group join to succeed, got %v", err)
		}
		if conv.Id != 2 || len(partRepo.created) != 1 || partRepo.created[0].UserID != 99 {
			t.Fatalf("expected participant 99 added to group 2")
		}
	})
}

func TestGetUserPresenceWithAuth_TenantIsolation(t *testing.T) {
	presenceRepo := &stubPresenceRepo{
		presences: map[int64]*ent.IMPresence{
			10: {TenantID: 1, UserID: 10, Status: string(PresenceOnline)},
			11: {TenantID: 1, UserID: 11, Status: string(PresenceAway)},
			20: {TenantID: 2, UserID: 20, Status: string(PresenceOnline)},
		},
	}
	uc := NewIMEnhancementUsecase(nil, presenceRepo, nil, nil, nil, nil, testLogger())

	if _, err := uc.GetUserPresenceWithAuth(context.Background(), &v1.GetUserPresenceRequest{UserId: 10}); !errors.Is(err, authn.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized without claims, got %v", err)
	}

	if _, err := uc.GetUserPresenceWithAuth(userContext(1, 10), &v1.GetUserPresenceRequest{UserId: 20}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-tenant user presence, got %v", err)
	}

	resp, err := uc.GetUserPresenceWithAuth(userContext(1, 10), &v1.GetUserPresenceRequest{UserId: 11})
	if err != nil || resp.Presence.Status != string(PresenceAway) {
		t.Fatalf("expected same-tenant presence to succeed, got resp=%v err=%v", resp, err)
	}
}

func TestMarkAsRead_ValidatesMessageOwnership(t *testing.T) {
	partRepo := &stubPartRepo{
		parts: map[[2]int64]*ent.ImParticipant{
			{100, 10}: {ID: 1, TenantID: 1, ConversationID: 100, UserID: 10, Status: 1},
		},
	}
	msgRepo := &stubMsgRepo{
		msgs: map[int64]*ent.ImMessage{
			500: {ID: 500, TenantID: 1, ConversationID: 100},
			501: {ID: 501, TenantID: 1, ConversationID: 200}, // 其他会话
			502: {ID: 502, TenantID: 2, ConversationID: 100}, // 其他租户
		},
	}
	enhRepo := &stubEnhanceRepo{}
	uc := NewIMEnhancementUsecase(nil, nil, enhRepo, msgRepo, partRepo, nil, testLogger())

	if err := uc.MarkAsRead(userContext(1, 10), 10, 100, 501); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for message in another conversation, got %v", err)
	}
	if err := uc.MarkAsRead(userContext(1, 10), 10, 100, 502); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for message in another tenant, got %v", err)
	}
	if err := uc.MarkAsRead(userContext(1, 10), 10, 100, 500); err != nil {
		t.Fatalf("expected valid MarkAsRead to succeed, got %v", err)
	}
	if len(enhRepo.markReadIDs) != 1 || enhRepo.markReadIDs[0] != 500 {
		t.Fatalf("expected MarkRead called for message 500, got %v", enhRepo.markReadIDs)
	}
}

func TestRandomString_UsesCryptoRand(t *testing.T) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seen := make(map[string]struct{}, 32)
	for i := 0; i < 32; i++ {
		s := randomString(8)
		if len(s) != 8 {
			t.Fatalf("expected length 8, got %d (%q)", len(s), s)
		}
		if s == "abcdefgh" {
			t.Fatalf("randomString(8) returned fixed sequence %q", s)
		}
		for _, ch := range s {
			if !strings.ContainsRune(charset, ch) {
				t.Fatalf("unexpected character %q in %q", ch, s)
			}
		}
		seen[s] = struct{}{}
	}
	if len(seen) < 30 {
		t.Fatalf("expected high entropy across 32 samples, got only %d unique values", len(seen))
	}
}
