package service

import (
	"context"
	"fmt"
	"time"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthService 认证服务
type AuthService struct {
	v1.UnimplementedAuthServiceServer

	uc        *biz.AuthUsecase
	twoFactor *biz.TwoFactorUsecase
}

// NewAuthService 创建认证服务实例
func NewAuthService(uc *biz.AuthUsecase, twoFactor *biz.TwoFactorUsecase) *AuthService {
	return &AuthService{uc: uc, twoFactor: twoFactor}
}

// Login 用户登录
func (s *AuthService) Login(ctx context.Context, req *v1.AuthLoginRequest) (*v1.AuthLoginResponse, error) {
	var deviceInfo, ipAddress, userAgent string
	if tr, ok := transport.FromServerContext(ctx); ok {
		ipAddress = tr.RequestHeader().Get("X-Real-IP")
		if ipAddress == "" {
			ipAddress = tr.RequestHeader().Get("X-Forwarded-For")
		}
		userAgent = tr.RequestHeader().Get("User-Agent")
	}
	if req.DeviceInfo != "" {
		deviceInfo = req.DeviceInfo
	}

	loginReq := &biz.LoginRequest{
		Identity:             req.Identity,
		SessionToken:         req.SessionToken,
		Password:             req.Password,
		DeviceInfo:           deviceInfo,
		IPAddress:            ipAddress,
		UserAgent:            userAgent,
		CaptchaType:          req.CaptchaType,
		CaptchaKey:           req.CaptchaKey,
		CaptchaValue:         req.CaptchaValue,
		VerificationCodeType: convertProtoCodeType(req.VerificationCodeType),
		VerificationCode:     req.VerificationCode,
		RememberDevice:       req.RememberDevice,
		DeviceFingerprint:    req.DeviceFingerprint,
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "tenant ID is required")
	}
	loginReq.TenantID = tenantID

	resp, err := s.uc.Login(ctx, loginReq)
	if err != nil {
		log.Errorf("Login failed: %v", err)
		return nil, err
	}

	if resp.Status == "success" && resp.Account != nil {
		if err := auth.SetCookie(ctx, resp.Account.ID, resp.Account.TenantID, auth.Access(resp.Account.Access), resp.ExpiresAt); err != nil {
			log.Errorf("Failed to set cookie: %v", err)
			return nil, err
		}
	}

	return &v1.AuthLoginResponse{
		Status:       resp.Status,
		NextStep:     v1.VerificationStep(convertNextStep(resp.NextStep)),
		Message:      resp.Message,
		AccessToken:  resp.AccessToken,
		TokenType:    resp.TokenType,
		ExpiresIn:    resp.ExpiresIn,
		RefreshToken: resp.RefreshToken,
		SessionId:    resp.SessionID,
	}, nil
}

// Logout 用户登出
func (s *AuthService) Logout(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	// 从上下文获取用户信息
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 获取 JTI
	jti := auth.GetJTI(ctx)
	if jti == "" {
		return nil, auth.ErrUnauthorized
	}

	// 执行登出
	if err := s.uc.Logout(ctx, a.UserID, jti, "", a.ExpiresAt.Time); err != nil {
		return nil, err
	}

	// 清除 Cookie
	if err := auth.DeleteCookie(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// LogoutAll 登出所有设备
func (s *AuthService) LogoutAll(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	// 从上下文获取用户信息
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 执行登出所有设备
	if err := s.uc.LogoutAll(ctx, a.UserID); err != nil {
		return nil, err
	}

	// 清除 Cookie
	if err := auth.DeleteCookie(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(ctx context.Context, req *v1.RefreshTokenRequest) (*v1.RefreshTokenResponse, error) {
	// 执行刷新令牌
	resp, err := s.uc.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 设置新的 Refresh Token Cookie
	if err := auth.SetCookie(ctx, resp.Account.ID, resp.Account.TenantID, auth.Access(resp.Account.Access), resp.ExpiresAt); err != nil {
		return nil, err
	}

	// 计算过期秒数
	expiresIn := int64(time.Until(resp.ExpiresAt).Seconds())

	return &v1.RefreshTokenResponse{
		AccessToken:  resp.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		RefreshToken: resp.RefreshToken,
	}, nil
}

// ListSessions 获取会话列表
func (s *AuthService) ListSessions(ctx context.Context, req *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	// 从上下文获取用户信息
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 确定查询的用户 ID
	userID := a.UserID
	if req.UserId > 0 && a.HasAdminAccess() {
		userID = req.UserId
	}

	// 获取会话列表
	sessions, err := s.uc.ListSessions(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 转换为 Proto 消息
	sessionSet := &v1.ListSessionsResponse{
		Items: make([]*v1.LoginSession, 0, len(sessions)),
	}
	for _, session := range sessions {
		sessionSet.Items = append(sessionSet.Items, convertLoginSession(session))
	}

	return sessionSet, nil
}

// RevokeSession 撤销会话
func (s *AuthService) RevokeSession(ctx context.Context, req *v1.RevokeSessionRequest) (*emptypb.Empty, error) {
	// 从上下文获取用户信息
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 执行撤销会话
	if err := s.uc.RevokeSession(ctx, a.UserID, req.SessionId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// convertLoginSession 转换会话为 Proto 消息
func convertLoginSession(session *ent.LoginSession) *v1.LoginSession {
	return &v1.LoginSession{
		Id:           session.ID,
		UserId:       session.UserID,
		TenantId:     session.TenantID,
		DeviceInfo:   session.DeviceInfo,
		IpAddress:    session.IPAddress,
		UserAgent:    session.UserAgent,
		LastActiveAt: timestamppb.New(session.LastActiveAt),
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		Status:       int32(session.Status),
		CreatedAt:    timestamppb.New(session.CreatedAt),
		UpdatedAt:    timestamppb.New(session.UpdatedAt),
	}
}

// ==================== 渐进式登录相关方法 ====================

// CheckIdentity 账号检查
func (s *AuthService) CheckIdentity(ctx context.Context, req *v1.CheckIdentityRequest) (*v1.CheckIdentityResponse, error) {
	log.Infof("[CheckIdentity] Start: identity=%s", req.Identity)

	// 获取请求信息
	var ipAddress, userAgent string
	if tr, ok := transport.FromServerContext(ctx); ok {
		ipAddress = tr.RequestHeader().Get("X-Real-IP")
		if ipAddress == "" {
			ipAddress = tr.RequestHeader().Get("X-Forwarded-For")
		}
		userAgent = tr.RequestHeader().Get("User-Agent")
	}
	log.Infof("[CheckIdentity] IP=%s, UA=%s", ipAddress, userAgent)

	// 构建检查请求
	checkReq := &biz.CheckIdentityRequest{
		Identity:          req.Identity,
		CaptchaKey:        req.CaptchaKey,
		CaptchaValue:      req.CaptchaValue,
		IPAddress:         ipAddress,
		UserAgent:         userAgent,
		DeviceFingerprint: req.DeviceFingerprint,
	}

	// 执行检查
	resp, err := s.uc.CheckIdentity(ctx, checkReq)
	if err != nil {
		log.Errorf("[CheckIdentity] Failed: %v", err)
		return nil, err
	}

	// 转换为 Proto 消息
	// 安全设计：仅返回 session_token 和 next_step，不暴露任何身份关联信息
	return &v1.CheckIdentityResponse{
		SessionToken: resp.SessionToken,
		NextStep:     v1.VerificationStep(convertNextStep(resp.NextStep)),
	}, nil
}

// convertNextStep 转换下一步步骤
func convertNextStep(step string) int {
	switch step {
	case "password":
		return 0 // STEP_PASSWORD
	case "captcha":
		return 1 // STEP_CAPTCHA
	case "email_code":
		return 2 // STEP_EMAIL_CODE
	case "sms_code":
		return 3 // STEP_SMS_CODE
	case "2fa":
		return 4 // STEP_2FA
	default:
		return 0
	}
}

// convertProtoCodeType 转换Proto验证码类型
func convertProtoCodeType(codeType v1.VerificationCodeType) risk.CodeType {
	switch codeType {
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_SMS:
		return risk.CodeTypeSMS
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_EMAIL:
		return risk.CodeTypeEmail
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_TOTP:
		return risk.CodeTypeTOTP
	case v1.VerificationCodeType_VERIFICATION_CODE_TYPE_BACKUP_CODE:
		return risk.CodeTypeBackup
	default:
		return ""
	}
}

// ==================== 验证码发送相关方法（预留，后续集成message服务） ====================

// SendSmsCode 发送短信验证码
func (s *AuthService) SendSmsCode(ctx context.Context, req *v1.SendSmsCodeRequest) (*v1.SendSmsCodeResponse, error) {
	log.Infof("SendSmsCode called: mobile=%s, event=%s", req.Mobile, req.Event)

	if req.Event == "login" {
		_, maskedMobile, expiresIn, err := s.uc.SendLoginVerificationCode(ctx, req.SessionToken, req.Mobile, risk.CodeTypeSMS)
		if err != nil {
			return nil, err
		}
		log.Infof("SendSmsCode generated login code: mobile=%s", maskedMobile)
		return &v1.SendSmsCodeResponse{
			CodeType:     v1.VerificationCodeType_VERIFICATION_CODE_TYPE_SMS,
			ExpiresIn:    expiresIn,
			MaskedMobile: maskedMobile,
		}, nil
	}

	// 非 login 事件暂不支持
	return nil, errors.New(400, "UNSUPPORTED_EVENT", fmt.Sprintf("事件类型 '%s' 暂不支持，当前仅支持 login 事件", req.Event))
}

// SendEmailCode 发送邮箱验证码
func (s *AuthService) SendEmailCode(ctx context.Context, req *v1.SendEmailCodeRequest) (*v1.SendEmailCodeResponse, error) {
	log.Infof("SendEmailCode called: email=%s, event=%s", req.Email, req.Event)

	if req.Event == "login" {
		_, maskedEmail, expiresIn, err := s.uc.SendLoginVerificationCode(ctx, req.SessionToken, req.Email, risk.CodeTypeEmail)
		if err != nil {
			return nil, err
		}
		log.Infof("SendEmailCode generated login code: email=%s", maskedEmail)
		return &v1.SendEmailCodeResponse{
			CodeType:    v1.VerificationCodeType_VERIFICATION_CODE_TYPE_EMAIL,
			ExpiresIn:   expiresIn,
			MaskedEmail: maskedEmail,
		}, nil
	}

	// 非 login 事件暂不支持
	return nil, errors.New(400, "UNSUPPORTED_EVENT", fmt.Sprintf("事件类型 '%s' 暂不支持，当前仅支持 login 事件", req.Event))
}

// ResetPassword 重置密码
func (s *AuthService) ResetPassword(ctx context.Context, req *v1.ResetPasswordRequest) (*emptypb.Empty, error) {
	log.Infof("ResetPassword called: identity=%s", req.Identity)
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法重置密码")
}

// SendResetCode 发送重置密码验证码
func (s *AuthService) SendResetCode(ctx context.Context, req *v1.SendResetCodeRequest) (*emptypb.Empty, error) {
	log.Infof("SendResetCode called: identity=%s", req.Identity)
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送重置验证码")
}

// UnlockAccount 解锁账号
func (s *AuthService) UnlockAccount(ctx context.Context, req *v1.UnlockAccountRequest) (*emptypb.Empty, error) {
	log.Infof("UnlockAccount called")
	return nil, errors.New(412, "ACCOUNT_UNLOCK_NOT_CONFIGURED", "账号解锁服务未配置")
}

// Register 注册
func (s *AuthService) Register(ctx context.Context, req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
	log.Infof("Register called: identity=%s", req.Identity)
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法完成注册验证码校验")
}

// SendRegisterCode 发送注册验证码
func (s *AuthService) SendRegisterCode(ctx context.Context, req *v1.SendRegisterCodeRequest) (*emptypb.Empty, error) {
	log.Infof("SendRegisterCode called: identity=%s", req.Identity)
	return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，暂时无法发送注册验证码")
}

// ListTrustedDevices 获取信任设备列表
func (s *AuthService) ListTrustedDevices(ctx context.Context, req *emptypb.Empty) (*v1.ListTrustedDevicesResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	devices, err := s.uc.ListTrustedDevices(ctx, a.UserID)
	if err != nil {
		return nil, err
	}

	resp := &v1.ListTrustedDevicesResponse{
		Devices: make([]*v1.TrustedDevice, 0, len(devices)),
	}
	for _, device := range devices {
		resp.Devices = append(resp.Devices, &v1.TrustedDevice{
			Id:         device.ID,
			DeviceName: device.DeviceName,
			IpAddress:  device.IPAddress,
			UserAgent:  device.UserAgent,
			TrustLevel: int32(device.TrustLevel),
			LastUsedAt: timestamppb.New(time.Unix(device.LastUsedAt, 0)),
			ExpiresAt:  timestamppb.New(time.Unix(device.ExpiresAt, 0)),
		})
	}

	return resp, nil
}

// RemoveTrustedDevice 移除信任设备
func (s *AuthService) RemoveTrustedDevice(ctx context.Context, req *v1.RemoveTrustedDeviceRequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if err := s.uc.RemoveTrustedDevice(ctx, a.UserID, req.DeviceId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}



// ==================== 2FA 管理方法 ====================

// Enable2FA 启用 2FA（第一阶段：生成临时 secret 和 QR Code）
func (s *AuthService) Enable2FA(ctx context.Context, req *v1.Enable2FARequest) (*v1.Enable2FAResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	account, err := s.uc.Account(ctx, a.UserID)
	if err != nil {
		return nil, err
	}

	secret, qrCodePNG, err := s.twoFactor.EnableTOTP(ctx, a.UserID, account.Username)
	if err != nil {
		return nil, err
	}

	return &v1.Enable2FAResponse{
		Secret:     secret,
		QrCodePng:  qrCodePNG,
	}, nil
}

// VerifyAndEnable2FA 验证 TOTP 验证码并启用 2FA（第二阶段）
func (s *AuthService) VerifyAndEnable2FA(ctx context.Context, req *v1.VerifyAndEnable2FARequest) (*v1.VerifyAndEnable2FAResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	backupCodes, err := s.twoFactor.VerifyAndEnableTOTP(ctx, a.UserID, req.TotpCode, req.TempSecret)
	if err != nil {
		return nil, err
	}

	return &v1.VerifyAndEnable2FAResponse{
		BackupCodes: backupCodes,
	}, nil
}

// Verify2FA 验证 2FA
func (s *AuthService) Verify2FA(ctx context.Context, req *v1.Verify2FARequest) (*v1.Verify2FAResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	valid, err := s.twoFactor.VerifyCode(ctx, a.UserID, req.GetTotpCode(), req.GetBackupCode())
	if err != nil {
		return nil, err
	}

	return &v1.Verify2FAResponse{
		Success: valid,
		Message: map[bool]string{true: "验证成功", false: "验证失败"}[valid],
	}, nil
}

// Disable2FA 禁用 2FA
func (s *AuthService) Disable2FA(ctx context.Context, req *v1.Disable2FARequest) (*emptypb.Empty, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if err := s.twoFactor.Disable(ctx, a.UserID, req.Code); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// GenerateBackupCodes 生成备用码
func (s *AuthService) GenerateBackupCodes(ctx context.Context, _ *emptypb.Empty) (*v1.BackupCodesResponse, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	backupCodes, err := s.twoFactor.GenerateBackupCodes(ctx, a.UserID)
	if err != nil {
		return nil, err
	}

	return &v1.BackupCodesResponse{
		BackupCodes: backupCodes,
	}, nil
}
