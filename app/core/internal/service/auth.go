package service

import (
	"context"
	"fmt"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AuthService struct {
	v1.UnimplementedAuthServiceServer

	uc        *biz.AuthUsecase
	twoFactor *biz.TwoFactorUsecase
	account   *biz.AccountUsecase
}

func NewAuthService(uc *biz.AuthUsecase, twoFactor *biz.TwoFactorUsecase, account *biz.AccountUsecase) *AuthService {
	return &AuthService{uc: uc, twoFactor: twoFactor, account: account}
}

func (s *AuthService) Login(ctx context.Context, req *v1.AuthLoginRequest) (*v1.AuthLoginResponse, error) {
	return s.uc.LoginFromProto(ctx, req)
}

func (s *AuthService) Logout(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return s.uc.LogoutFromProto(ctx, req)
}

func (s *AuthService) LogoutAll(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return s.uc.LogoutAllFromProto(ctx, req)
}

func (s *AuthService) RefreshToken(ctx context.Context, req *v1.RefreshTokenRequest) (*v1.RefreshTokenResponse, error) {
	return s.uc.RefreshTokenFromProto(ctx, req)
}

func (s *AuthService) SwitchTenant(ctx context.Context, req *v1.SwitchTenantRequest) (*v1.RefreshTokenResponse, error) {
	return s.uc.SwitchTenantFromProto(ctx, req)
}

func (s *AuthService) ListSessions(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	return s.uc.ListSessionsFromProto(ctx, req)
}

func (s *AuthService) RevokeSession(ctx context.Context, req *v1.RevokeSessionRequest) (*emptypb.Empty, error) {
	return s.uc.RevokeSessionFromProto(ctx, req)
}

func (s *AuthService) CheckIdentity(ctx context.Context, req *v1.CheckIdentityRequest) (*v1.CheckIdentityResponse, error) {
	return s.uc.CheckIdentityFromProto(ctx, req)
}

func (s *AuthService) SendSmsCode(ctx context.Context, req *v1.SendSmsCodeRequest) (*v1.SendSmsCodeResponse, error) {
	return s.uc.SendLoginSmsCodeFromProto(ctx, req)
}

func (s *AuthService) SendEmailCode(ctx context.Context, req *v1.SendEmailCodeRequest) (*v1.SendEmailCodeResponse, error) {
	return s.uc.SendLoginEmailCodeFromProto(ctx, req)
}

func (s *AuthService) ResetPassword(ctx context.Context, req *v1.ResetPasswordRequest) (*emptypb.Empty, error) {
	slog.Info(fmt.Sprintf("ResetPassword called: identity=%s", req.Identity))
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法重置密码")
}

func (s *AuthService) SendResetCode(ctx context.Context, req *v1.SendResetCodeRequest) (*emptypb.Empty, error) {
	slog.Info(fmt.Sprintf("SendResetCode called: identity=%s", req.Identity))
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送重置验证码")
}

func (s *AuthService) UnlockAccount(ctx context.Context, req *v1.UnlockAccountRequest) (*emptypb.Empty, error) {
	slog.Info(fmt.Sprintf("UnlockAccount called"))
	return nil, errors.New(412, "ACCOUNT_UNLOCK_NOT_CONFIGURED", "账号解锁服务未配置")
}

func (s *AuthService) Register(ctx context.Context, req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
	slog.Info(fmt.Sprintf("Register called: identity=%s", req.Identity))
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法完成注册验证码校验")
}

func (s *AuthService) SendRegisterCode(ctx context.Context, req *v1.SendRegisterCodeRequest) (*emptypb.Empty, error) {
	slog.Info(fmt.Sprintf("SendRegisterCode called: identity=%s", req.Identity))
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送注册验证码")
}

func (s *AuthService) ListTrustedDevices(ctx context.Context, req *emptypb.Empty) (*v1.ListTrustedDevicesResponse, error) {
	return s.uc.ListTrustedDevicesFromProto(ctx, req)
}

func (s *AuthService) RemoveTrustedDevice(ctx context.Context, req *v1.RemoveTrustedDeviceRequest) (*emptypb.Empty, error) {
	return s.uc.RemoveTrustedDeviceFromProto(ctx, req)
}

func (s *AuthService) Enable2FA(ctx context.Context, req *v1.Enable2FARequest) (*v1.Enable2FAResponse, error) {
	return s.twoFactor.Enable2FAFromProto(ctx, req, s.account)
}

func (s *AuthService) VerifyAndEnable2FA(ctx context.Context, req *v1.VerifyAndEnable2FARequest) (*v1.VerifyAndEnable2FAResponse, error) {
	return s.twoFactor.VerifyAndEnable2FAFromProto(ctx, req)
}

func (s *AuthService) Verify2FA(ctx context.Context, req *v1.Verify2FARequest) (*v1.Verify2FAResponse, error) {
	return s.twoFactor.Verify2FAFromProto(ctx, req)
}

func (s *AuthService) Disable2FA(ctx context.Context, req *v1.Disable2FARequest) (*emptypb.Empty, error) {
	return s.twoFactor.Disable2FAFromProto(ctx, req)
}

func (s *AuthService) GenerateBackupCodes(ctx context.Context, req *emptypb.Empty) (*v1.BackupCodesResponse, error) {
	return s.twoFactor.GenerateBackupCodesFromProto(ctx, req)
}
