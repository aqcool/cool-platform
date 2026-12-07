package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type InvitationService struct {
	v1.UnimplementedInvitationServiceServer
	uc *biz.InvitationUsecase
}

func NewInvitationService(uc *biz.InvitationUsecase) *InvitationService {
	return &InvitationService{uc: uc}
}

func (s *InvitationService) CreateInvitation(ctx context.Context, req *v1.CreateInvitationRequest) (*v1.CreateInvitationResponse, error) {
	return s.uc.CreateInvitationFromProto(ctx, req)
}

func (s *InvitationService) ListInvitations(ctx context.Context, req *v1.ListInvitationsRequest) (*v1.ListInvitationsResponse, error) {
	return s.uc.ListInvitationsFromProto(ctx, req)
}

func (s *InvitationService) RevokeInvitation(ctx context.Context, req *v1.RevokeInvitationRequest) (*emptypb.Empty, error) {
	if err := s.uc.RevokeInvitationFromProto(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *InvitationService) GetInvitationInfo(ctx context.Context, req *v1.GetInvitationInfoRequest) (*v1.GetInvitationInfoResponse, error) {
	return s.uc.GetInvitationInfoFromProto(ctx, req)
}

func (s *InvitationService) AcceptInvitation(ctx context.Context, req *v1.AcceptInvitationRequest) (*v1.AcceptInvitationResponse, error) {
	return s.uc.AcceptInvitationFromProto(ctx, req)
}
