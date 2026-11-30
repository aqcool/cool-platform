package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// OIDCService OIDC 协议端点服务
// 实现 proto 生成的 OIDCServiceHTTPServer 接口
type OIDCService struct {
	v1.UnimplementedOIDCServiceServer
	uc     *biz.OIDCUsecase
	logger *slog.Logger
}

func NewOIDCService(uc *biz.OIDCUsecase, logger *slog.Logger) *OIDCService {
	return &OIDCService{
		uc:     uc,
		logger: logger,
	}
}

// Discovery OIDC Discovery 端点 (RFC 8414)
func (s *OIDCService) Discovery(ctx context.Context, _ *emptypb.Empty) (*v1.DiscoveryResponse, error) {
	return s.uc.DiscoveryFromProto(ctx)
}

// JWKS JSON Web Key Set 端点 (RFC 7517)
func (s *OIDCService) JWKS(ctx context.Context, _ *emptypb.Empty) (*v1.JWKSResponse, error) {
	return s.uc.JWKSFromProto(ctx)
}

// UserInfo 用户信息端点 (OIDC Core 1.0 §5.3)
// 身份由 Gateway 验证后通过可信身份头传入。
func (s *OIDCService) UserInfo(ctx context.Context, _ *emptypb.Empty) (*v1.UserInfoResponse, error) {
	return s.uc.UserInfoFromProto(ctx)
}

// EndSession RP-Initiated Logout 端点 (OIDC RP-Initiated Logout 1.0)
func (s *OIDCService) EndSession(ctx context.Context, req *v1.EndSessionRequest) (*v1.EndSessionResponse, error) {
	return s.uc.EndSessionFromProto(ctx, req)
}

// DeviceAuthorization 设备授权端点 (RFC 8628)
func (s *OIDCService) DeviceAuthorization(ctx context.Context, req *v1.DeviceAuthorizationRequest) (*v1.DeviceAuthorizationResponse, error) {
	return s.uc.DeviceAuthorizationFromProto(ctx, req)
}
