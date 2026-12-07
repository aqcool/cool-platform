package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/pkg/authn"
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

// TouchCurrentSession 按节流间隔推进当前已认证请求的会话最后活跃时间。
func (s *AuthService) TouchCurrentSession(ctx context.Context) {
	if s == nil || s.uc == nil {
		return
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.TokenID != "" {
		s.uc.TouchSessionByAccessJTI(ctx, claims.TokenID)
	}
}

func (s *AuthService) Login(ctx context.Context, req *v1.AuthLoginRequest) (*v1.AuthLoginResponse, error) {
	return s.uc.LoginWithAccountFromProto(ctx, req, s.account)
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
	return s.uc.ResetPasswordFromProto(ctx, req, s.account)
}

func (s *AuthService) SendResetCode(ctx context.Context, req *v1.SendResetCodeRequest) (*emptypb.Empty, error) {
	return s.uc.SendResetCodeFromProto(ctx, req)
}

func (s *AuthService) GetActivationInfo(ctx context.Context, req *v1.GetActivationInfoRequest) (*v1.GetActivationInfoResponse, error) {
	return s.uc.GetActivationInfoFromProto(ctx, req)
}

func (s *AuthService) ActivateAccount(ctx context.Context, req *v1.ActivateAccountRequest) (*v1.AuthLoginResponse, error) {
	return s.uc.ActivateAccountFromProto(ctx, req, s.account)
}

func (s *AuthService) Register(ctx context.Context, req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
	return s.uc.RegisterFromProto(ctx, req, s.account)
}

func (s *AuthService) SendRegisterCode(ctx context.Context, req *v1.SendRegisterCodeRequest) (*emptypb.Empty, error) {
	return s.uc.SendRegisterCodeFromProto(ctx, req)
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

func (s *AuthService) ImpersonateAccount(ctx context.Context, req *v1.ImpersonateAccountRequest) (*v1.ImpersonateAccountResponse, error) {
	return s.uc.ImpersonateAccountFromProto(ctx, req)
}

func (s *AuthService) SendMagicLink(ctx context.Context, req *v1.SendMagicLinkRequest) (*v1.SendMagicLinkResponse, error) {
	return s.uc.SendMagicLinkFromProto(ctx, req)
}

func (s *AuthService) VerifyMagicLink(ctx context.Context, req *v1.VerifyMagicLinkRequest) (*v1.AuthLoginResponse, error) {
	return s.uc.VerifyMagicLinkFromProto(ctx, req)
}
