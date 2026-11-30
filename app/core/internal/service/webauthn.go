package service

import (
	"context"
	"fmt"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// WebAuthNService WebAuthN HTTP 服务
type WebAuthNService struct {
	usecase *biz.WebAuthNUsecase
	log     *log.Helper
}

// NewWebAuthNService 创建 WebAuthN 服务
func NewWebAuthNService(usecase *biz.WebAuthNUsecase, logger log.Logger) *WebAuthNService {
	return &WebAuthNService{
		usecase: usecase,
		log:     log.NewHelper(logger),
	}
}

// StartRegistration 开始注册流程
func (s *WebAuthNService) StartRegistration(ctx context.Context, req *v1.StartRegistrationRequest) (*v1.StartRegistrationResponse, error) {
	// 获取当前用户
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	bizReq := &biz.StartRegistrationRequest{
		UserID:                a.UserID,
		DisplayName:           req.DisplayName,
		AuthenticatorType:     req.AuthenticatorType,
		UserVerification:      req.UserVerification,
		ResidentKey:           req.ResidentKey,
		DiscoverableCredential: req.DiscoverableCredential,
	}

	response, err := s.usecase.StartRegistration(ctx, bizReq)
	if err != nil {
		s.log.Errorf("start registration failed: %v", err)
		return nil, err
	}

	return &v1.StartRegistrationResponse{
		ChallengeId:     response.ChallengeID,
		CreationOptions: response.CreationOptions,
		Challenge:       response.Challenge,
		ExpiresAt:       timestamppb.New(response.ExpiresAt),
	}, nil
}

// FinishRegistration 完成注册流程
func (s *WebAuthNService) FinishRegistration(ctx context.Context, req *v1.FinishRegistrationRequest) (*v1.FinishRegistrationResponse, error) {
	// 获取当前用户
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	bizReq := &biz.FinishRegistrationRequest{
		ChallengeID:       req.ChallengeId,
		ClientDataJSON:    req.ClientDataJson,
		AttestationObject: req.AttestationObject,
		CredentialType:    req.CredentialType,
		Transports:        req.Transports,
		DisplayName:       req.DisplayName,
	}

	response, err := s.usecase.FinishRegistration(ctx, a.UserID, bizReq)
	if err != nil {
		s.log.Errorf("finish registration failed: %v", err)
		return nil, err
	}

	return &v1.FinishRegistrationResponse{
		CredentialId: response.CredentialID,
		DisplayName:  "", // 从 usecase 返回
		Success:      response.Success,
		Message:      response.Message,
	}, nil
}

// StartAuthentication 开始认证流程
func (s *WebAuthNService) StartAuthentication(ctx context.Context, req *v1.StartAuthenticationRequest) (*v1.StartAuthenticationResponse, error) {
	// 如果提供了 identity，尝试查找用户
	var userID int64
	if req.Identity != "" {
		// TODO: 查找用户
	}

	userVerification := req.UserVerification
	if userVerification == "" {
		userVerification = "preferred"
	}

	response, err := s.usecase.StartAuthentication(ctx, userID, userVerification)
	if err != nil {
		s.log.Errorf("start authentication failed: %v", err)
		return nil, err
	}

	return &v1.StartAuthenticationResponse{
		ChallengeId:    response.ChallengeID,
		RequestOptions: response.CreationOptions,
		Challenge:      response.Challenge,
		UserId:         userID,
		ExpiresAt:      timestamppb.New(response.ExpiresAt),
	}, nil
}

// FinishAuthentication 完成认证流程
func (s *WebAuthNService) FinishAuthentication(ctx context.Context, req *v1.FinishAuthenticationRequest) (*v1.FinishAuthenticationResponse, error) {
	bizReq := &biz.FinishAuthenticationRequest{
		ChallengeID:       req.ChallengeId,
		CredentialID:      req.CredentialId,
		ClientDataJSON:    req.ClientDataJson,
		AuthenticatorData: req.AuthenticatorData,
		Signature:         req.Signature,
		UserHandle:        req.UserHandle,
	}

	response, err := s.usecase.FinishAuthentication(ctx, bizReq)
	if err != nil {
		s.log.Errorf("finish authentication failed: %v", err)
		return nil, err
	}

	return &v1.FinishAuthenticationResponse{
		Success:      response.Success,
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    response.ExpiresIn,
		SessionId:    fmt.Sprintf("%d", response.SessionID),
		Message:      "Authentication successful",
	}, nil
}

// ListCredentials 列出用户的所有凭证
func (s *WebAuthNService) ListCredentials(ctx context.Context, req *v1.ListCredentialsRequest) (*v1.ListCredentialsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// TODO: 实现 list credentials

	return &v1.ListCredentialsResponse{
		Credentials: []*v1.Credential{},
		Total:       0,
	}, nil
}

// GetCredential 获取单个凭证详情
func (s *WebAuthNService) GetCredential(ctx context.Context, req *v1.GetCredentialRequest) (*v1.GetCredentialResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// TODO: 实现 get credential

	return nil, errors.NotFound("CREDENTIAL_NOT_FOUND", "credential not found")
}

// UpdateCredential 更新凭证
func (s *WebAuthNService) UpdateCredential(ctx context.Context, req *v1.UpdateCredentialRequest) (*v1.UpdateCredentialResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// TODO: 实现 update credential

	return nil, errors.NotFound("CREDENTIAL_NOT_FOUND", "credential not found")
}

// DeleteCredential 删除凭证
func (s *WebAuthNService) DeleteCredential(ctx context.Context, req *v1.DeleteCredentialRequest) (*emptypb.Empty, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// TODO: 实现 delete credential

	return &emptypb.Empty{}, nil
}