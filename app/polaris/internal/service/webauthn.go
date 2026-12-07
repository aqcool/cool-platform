package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// WebAuthNService 提供标准 FIDO2 / Passkey 注册、认证与凭证管理入口。
type WebAuthNService struct {
	v1.UnimplementedWebAuthNServiceServer

	uc *biz.WebAuthNUsecase
}

// NewWebAuthNService 创建 WebAuthNService 实例。
func NewWebAuthNService(uc *biz.WebAuthNUsecase) *WebAuthNService {
	return &WebAuthNService{uc: uc}
}

func (s *WebAuthNService) StartRegistration(ctx context.Context, req *v1.StartRegistrationRequest) (*v1.StartRegistrationResponse, error) {
	return s.uc.StartRegistrationFromProto(ctx, req)
}

func (s *WebAuthNService) FinishRegistration(ctx context.Context, req *v1.FinishRegistrationRequest) (*v1.FinishRegistrationResponse, error) {
	return s.uc.FinishRegistrationFromProto(ctx, req)
}

func (s *WebAuthNService) StartAuthentication(ctx context.Context, req *v1.StartAuthenticationRequest) (*v1.StartAuthenticationResponse, error) {
	return s.uc.StartAuthenticationFromProto(ctx, req)
}

func (s *WebAuthNService) FinishAuthentication(ctx context.Context, req *v1.FinishAuthenticationRequest) (*v1.FinishAuthenticationResponse, error) {
	return s.uc.FinishAuthenticationFromProto(ctx, req)
}

func (s *WebAuthNService) ListCredentials(ctx context.Context, req *emptypb.Empty) (*v1.ListCredentialsResponse, error) {
	return s.uc.ListCredentialsFromProto(ctx, req)
}

func (s *WebAuthNService) UpdateCredential(ctx context.Context, req *v1.UpdateCredentialRequest) (*v1.UpdateCredentialResponse, error) {
	return s.uc.UpdateCredentialFromProto(ctx, req)
}

func (s *WebAuthNService) DeleteCredential(ctx context.Context, req *v1.DeleteCredentialRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteCredentialFromProto(ctx, req)
}
