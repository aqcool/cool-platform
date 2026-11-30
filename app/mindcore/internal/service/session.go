package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type SessionService struct {
	v1.UnimplementedSessionServiceServer

	uc *biz.SessionUsecase
}

func NewSessionService(uc *biz.SessionUsecase) *SessionService {
	return &SessionService{uc: uc}
}

func (s *SessionService) CreateSession(ctx context.Context, req *v1.CreateSessionRequest) (*v1.Session, error) {
	return s.uc.CreateSession(ctx, req)
}

func (s *SessionService) GetSession(ctx context.Context, req *v1.GetSessionRequest) (*v1.Session, error) {
	return s.uc.GetSession(ctx, req)
}

func (s *SessionService) ListSessions(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	return s.uc.ListSessions(ctx, req)
}

func (s *SessionService) DeleteSession(ctx context.Context, req *v1.DeleteSessionRequest) (*v1.DeleteSessionResponse, error) {
	return s.uc.DeleteSession(ctx, req)
}
