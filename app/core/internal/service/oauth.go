package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type OAuthService struct {
	authUsecase     *biz.OAuthAuthUsecase
	bindingUsecase  *biz.OAuthBindingUsecase
	providerUsecase *biz.OAuthProviderUsecase
	log             *slog.Logger
}

func NewOAuthService(
	authUsecase *biz.OAuthAuthUsecase,
	bindingUsecase *biz.OAuthBindingUsecase,
	providerUsecase *biz.OAuthProviderUsecase,
	logger *slog.Logger,
) *OAuthService {
	return &OAuthService{
		authUsecase:     authUsecase,
		bindingUsecase:  bindingUsecase,
		providerUsecase: providerUsecase,
		log:             logger,
	}
}

func (s *OAuthService) Authorize(ctx context.Context, req *v1.AuthorizeRequest) (*v1.AuthorizeResponse, error) {
	return s.authUsecase.AuthorizeFromProto(ctx, req)
}

func (s *OAuthService) Token(ctx context.Context, req *v1.TokenRequest) (*v1.TokenResponse, error) {
	return s.authUsecase.TokenFromProto(ctx, req)
}

func (s *OAuthService) Introspect(ctx context.Context, req *v1.IntrospectRequest) (*v1.IntrospectResponse, error) {
	return s.authUsecase.IntrospectFromProto(ctx, req)
}

func (s *OAuthService) Revoke(ctx context.Context, req *v1.RevokeRequest) (*emptypb.Empty, error) {
	return s.authUsecase.RevokeFromProto(ctx, req)
}

func (s *OAuthService) ListProviders(ctx context.Context, req *emptypb.Empty) (*v1.ListProvidersResponse, error) {
	return s.bindingUsecase.ListProvidersFromProto(ctx, req, s.providerUsecase)
}

func (s *OAuthService) GetAuthURL(ctx context.Context, req *v1.GetAuthURLRequest) (*v1.GetAuthURLResponse, error) {
	return s.bindingUsecase.GetAuthURLFromProto(ctx, req, s.providerUsecase)
}

func (s *OAuthService) OAuthLogin(ctx context.Context, req *v1.OAuthLoginRequest) (*v1.OAuthLoginResponse, error) {
	return s.bindingUsecase.OAuthLoginFromProto(ctx, req, s.providerUsecase)
}

func (s *OAuthService) ListBindings(ctx context.Context, req *emptypb.Empty) (*v1.ListBindingsResponse, error) {
	return s.bindingUsecase.ListBindingsFromProto(ctx, req, s.providerUsecase)
}

func (s *OAuthService) BindOAuth(ctx context.Context, req *v1.BindOAuthRequest) (*v1.BindOAuthResponse, error) {
	return s.bindingUsecase.BindOAuthFromProto(ctx, req, s.providerUsecase)
}

func (s *OAuthService) UnbindOAuth(ctx context.Context, req *v1.UnbindOAuthRequest) (*emptypb.Empty, error) {
	return s.bindingUsecase.UnbindOAuthFromProto(ctx, req)
}

func (s *OAuthService) ListOAuthProviderConfigs(ctx context.Context, req *emptypb.Empty) (*v1.ListOAuthProviderConfigsResponse, error) {
	return s.providerUsecase.ListProviderConfigsFromProto(ctx, req)
}

func (s *OAuthService) GetOAuthProviderConfig(ctx context.Context, req *v1.GetOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	return s.providerUsecase.GetProviderConfigFromProto(ctx, req)
}

func (s *OAuthService) CreateOAuthProviderConfig(ctx context.Context, req *v1.CreateOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	return s.providerUsecase.CreateProviderConfigFromProto(ctx, req)
}

func (s *OAuthService) UpdateOAuthProviderConfig(ctx context.Context, req *v1.UpdateOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	return s.providerUsecase.UpdateProviderConfigFromProto(ctx, req)
}

func (s *OAuthService) DeleteOAuthProviderConfig(ctx context.Context, req *v1.DeleteOAuthProviderConfigRequest) (*emptypb.Empty, error) {
	return s.providerUsecase.DeleteProviderConfigFromProto(ctx, req)
}

func (s *OAuthService) TestOAuthProvider(ctx context.Context, req *v1.TestOAuthProviderRequest) (*v1.TestOAuthProviderResponse, error) {
	return s.providerUsecase.TestProviderConfigFromProto(ctx, req)
}

func (s *OAuthService) PreviewAuthorization(ctx context.Context, req *v1.AuthorizeRequest) (*v1.OAuthConsentPreview, error) {
	return s.authUsecase.PreviewAuthorizationFromProto(ctx, req)
}

func (s *OAuthService) DecideAuthorization(ctx context.Context, req *v1.OAuthConsentDecision) (*v1.AuthorizeResponse, error) {
	return s.authUsecase.DecideAuthorizationFromProto(ctx, req)
}

func (s *OAuthService) ListOwnAuthorizations(ctx context.Context, req *emptypb.Empty) (*v1.OAuthAuthorizationsResponse, error) {
	return s.authUsecase.ListOwnAuthorizationsFromProto(ctx, req)
}

func (s *OAuthService) RevokeOwnAuthorization(ctx context.Context, req *v1.RevokeOAuthAuthorizationRequest) (*emptypb.Empty, error) {
	return s.authUsecase.RevokeOwnAuthorizationFromProto(ctx, req)
}

func (s *OAuthService) ListClientAuthorizations(ctx context.Context, req *v1.OAuthAuthorizationsRequest) (*v1.OAuthAuthorizationsResponse, error) {
	return s.authUsecase.ListClientAuthorizationsFromProto(ctx, req)
}

func (s *OAuthService) RevokeClientAuthorization(ctx context.Context, req *v1.RevokeOAuthAuthorizationRequest) (*emptypb.Empty, error) {
	return s.authUsecase.RevokeClientAuthorizationFromProto(ctx, req)
}
