package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"trpc.group/trpc-go/trpc-agent-go/event"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/session"
)

type SessionRepo interface {
	CreateSession(ctx context.Context, key session.Key, state session.StateMap, options ...session.Option) (*session.Session, error)
	GetSession(ctx context.Context, key session.Key, options ...session.Option) (*session.Session, error)
	ListSessions(ctx context.Context, key session.UserKey, options ...session.Option) ([]*session.Session, error)
	DeleteSession(ctx context.Context, key session.Key, options ...session.Option) error
	AppendEvent(ctx context.Context, sess *session.Session, event *event.Event, options ...session.Option) error
}

type SessionUsecase struct {
	repo SessionRepo
}

func NewSessionUsecase(repo SessionRepo) *SessionUsecase {
	return &SessionUsecase{repo: repo}
}

const sessionRuntimeExtensionKey = "mindcore.runtime"

func (uc *SessionUsecase) CreateSession(ctx context.Context, req *v1.CreateSessionRequest) (*v1.Session, error) {
	key, err := sessionKeyFromContext(ctx, req.GetSessionId())
	if err != nil {
		return nil, err
	}
	if key.SessionID == "" {
		key.SessionID = uuid.NewString()
	}
	state, err := parseStateJSON(req.GetStateJson())
	if err != nil {
		return nil, err
	}
	sess, err := uc.repo.CreateSession(ctx, key, state)
	if err != nil {
		return nil, err
	}
	return sessionToProto(sess), nil
}

func (uc *SessionUsecase) GetSession(ctx context.Context, req *v1.GetSessionRequest) (*v1.Session, error) {
	key, err := sessionKeyFromContext(ctx, req.GetSessionId())
	if err != nil {
		return nil, err
	}
	opts := make([]session.Option, 0, 1)
	if req.GetEventLimit() > 0 {
		opts = append(opts, session.WithGetSessionEventPage(int(req.GetEventOffset()), int(req.GetEventLimit())))
	}
	sess, err := uc.repo.GetSession(ctx, key, opts...)
	if err != nil {
		return nil, err
	}
	return sessionToProto(sess), nil
}

func (uc *SessionUsecase) ListSessions(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	userKey, err := sessionUserKeyFromContext(ctx)
	if err != nil {
		return nil, err
	}
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	opts := []session.Option{session.WithListSessionPage((page-1)*pageSize, pageSize)}
	if req.GetOnlyMeta() {
		opts = append(opts, session.WithListSessionOnlyMeta())
	}
	items, err := uc.repo.ListSessions(ctx, userKey, opts...)
	if err != nil {
		return nil, err
	}
	out := &v1.ListSessionsResponse{Items: make([]*v1.Session, 0, len(items)), Total: int32(len(items))}
	for _, sess := range items {
		out.Items = append(out.Items, sessionToProto(sess))
	}
	return out, nil
}

func (uc *SessionUsecase) DeleteSession(ctx context.Context, req *v1.DeleteSessionRequest) (*v1.DeleteSessionResponse, error) {
	key, err := sessionKeyFromContext(ctx, req.GetSessionId())
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteSession(ctx, key); err != nil {
		return nil, err
	}
	return &v1.DeleteSessionResponse{SessionId: key.SessionID}, nil
}

func (uc *SessionUsecase) EnsureSession(ctx context.Context, sessionID string, state session.StateMap) (*session.Session, error) {
	key, err := sessionKeyFromContext(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if key.SessionID == "" {
		key.SessionID = uuid.NewString()
		return uc.repo.CreateSession(ctx, key, state)
	}
	sess, err := uc.repo.GetSession(ctx, key)
	if err == nil && sess != nil && sess.ID != "" {
		return sess, nil
	}
	return uc.repo.CreateSession(ctx, key, state)
}

func (uc *SessionUsecase) AppendTextEvent(ctx context.Context, sessionID, author, content string) error {
	return uc.AppendTextEventWithMetadata(ctx, sessionID, author, content, nil)
}

func (uc *SessionUsecase) AppendTextEventWithMetadata(ctx context.Context, sessionID, author, content string, metadata map[string]any) error {
	if strings.TrimSpace(sessionID) == "" {
		return nil
	}
	sess, err := uc.EnsureSession(ctx, sessionID, nil)
	if err != nil {
		return err
	}
	ev := textSessionEvent(author, content)
	if len(metadata) > 0 {
		if err := event.SetExtension(ev, sessionRuntimeExtensionKey, metadata); err != nil {
			return fmt.Errorf("encode session event metadata: %w", err)
		}
	}
	return uc.repo.AppendEvent(ctx, sess, ev)
}

func SessionUserKeyFromContext(ctx context.Context) (session.UserKey, error) {
	return sessionUserKeyFromContext(ctx)
}

func SessionKeyFromContext(ctx context.Context, sessionID string) (session.Key, error) {
	return sessionKeyFromContext(ctx, sessionID)
}

func textSessionEvent(author, content string) *event.Event {
	if strings.TrimSpace(author) == "" {
		author = "assistant"
	}
	role := model.RoleAssistant
	if author == "user" {
		role = model.RoleUser
	} else if author == "system" {
		role = model.RoleSystem
	}
	return event.NewResponseEvent(uuid.NewString(), author, &model.Response{
		Object:  model.ObjectTypeChatCompletion,
		Created: time.Now().Unix(),
		Done:    true,
		Choices: []model.Choice{{
			Index: 0,
			Message: model.Message{
				Role:    role,
				Content: content,
			},
		}},
	})
}

func sessionUserKeyFromContext(ctx context.Context) (session.UserKey, error) {
	identity, ok := authn.FromContext(ctx)
	if !ok || identity.TenantID <= 0 {
		return session.UserKey{}, authn.ErrUnauthorized
	}
	userID := ""
	switch identity.SubjectType {
	case authn.SubjectUser:
		if identity.UserID > 0 {
			userID = strconv.FormatInt(identity.UserID, 10)
		} else if strings.TrimSpace(identity.SubjectID) != "" {
			userID = identity.Subject()
		}
	case authn.SubjectAPIKey, authn.SubjectOAuthClient, authn.SubjectService:
		if strings.TrimSpace(identity.SubjectID) != "" {
			userID = identity.Subject()
		}
	}
	if userID == "" {
		return session.UserKey{}, authn.ErrUnauthorized
	}
	return session.UserKey{
		AppName: fmt.Sprintf("mindcore:%d", identity.TenantID),
		UserID:  userID,
	}, nil
}

func sessionKeyFromContext(ctx context.Context, sessionID string) (session.Key, error) {
	userKey, err := sessionUserKeyFromContext(ctx)
	if err != nil {
		return session.Key{}, err
	}
	if err := validateSessionID(sessionID); err != nil {
		return session.Key{}, err
	}
	return session.Key{AppName: userKey.AppName, UserID: userKey.UserID, SessionID: sessionID}, nil
}

// validateSessionID 拦截路径穿越与控制字符，避免 session_id 拼接到对象存储或工作区路径时越界。
func validateSessionID(sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(sessionID) != sessionID {
		return errors.BadRequest("SESSION", "session_id 不能包含首尾空白字符")
	}
	if sessionID == "." || strings.Contains(sessionID, "..") || strings.ContainsAny(sessionID, `/\`) {
		return errors.BadRequest("SESSION", "session_id 包含非法路径字符")
	}
	for _, r := range sessionID {
		if unicode.IsControl(r) {
			return errors.BadRequest("SESSION", "session_id 包含非法控制字符")
		}
	}
	return nil
}

func parseStateJSON(raw string) (session.StateMap, error) {
	if raw == "" {
		return nil, nil
	}
	var text map[string]string
	if err := json.Unmarshal([]byte(raw), &text); err == nil {
		state := make(session.StateMap, len(text))
		for k, v := range text {
			state[k] = []byte(v)
		}
		return state, nil
	}
	var anyMap map[string]any
	if err := json.Unmarshal([]byte(raw), &anyMap); err != nil {
		return nil, errors.BadRequest("SESSION", "state_json 必须是 JSON 对象")
	}
	state := make(session.StateMap, len(anyMap))
	for k, v := range anyMap {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, errors.BadRequest("SESSION", "state_json 包含不支持的值")
		}
		state[k] = b
	}
	return state, nil
}

func sessionToProto(sess *session.Session) *v1.Session {
	if sess == nil {
		return nil
	}
	out := &v1.Session{
		Id:         sess.ID,
		AppName:    sess.AppName,
		UserId:     sess.UserID,
		StateJson:  stateToJSON(sess.State),
		EventCount: int32(len(sess.Events)),
		CreatedAt:  timestamppb.New(sess.CreatedAt),
		UpdatedAt:  timestamppb.New(sess.UpdatedAt),
		Events:     make([]*v1.SessionEvent, 0, len(sess.Events)),
	}
	for i := range sess.Events {
		ev := sess.Events[i]
		raw, _ := json.Marshal(ev)
		content, _ := json.Marshal(ev.Response)
		out.Events = append(out.Events, &v1.SessionEvent{
			Id:           ev.ID,
			Author:       ev.Author,
			InvocationId: ev.InvocationID,
			ContentJson:  string(content),
			RawJson:      string(raw),
			CreatedAt:    timestamppb.New(ev.Timestamp),
		})
	}
	return out
}

func stateToJSON(state session.StateMap) string {
	if len(state) == 0 {
		return "{}"
	}
	out := make(map[string]string, len(state))
	for k, v := range state {
		out[k] = string(v)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "{}"
	}
	return string(b)
}
