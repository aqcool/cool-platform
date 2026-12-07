package biz

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	webAuthnCredentialStatusEnabled  = 1
	webAuthnCredentialStatusDisabled = 0
	webAuthnSessionTTL               = 5 * time.Minute
	webAuthnModeRegister             = "register"
	webAuthnModeLogin                = "login"
	webAuthnModeMFA                  = "mfa"
)

// WebAuthNRepo 定义 Passkey 凭证持久化与 Redis Challenge 临时会话存储边界。
type WebAuthNRepo interface {
	CreateCredential(ctx context.Context, cred *ent.WebauthnCredential) (*ent.WebauthnCredential, error)
	FindCredentialByID(ctx context.Context, id int64) (*ent.WebauthnCredential, error)
	FindCredentialByCredentialID(ctx context.Context, credentialID string) (*ent.WebauthnCredential, error)
	ListCredentialsByUserID(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error)
	UpdateCredentialUsage(ctx context.Context, id int64, signCount int64, flags int32) error
	UpdateCredentialDisplayName(ctx context.Context, id int64, displayName string) error
	DeleteCredential(ctx context.Context, id int64) error
	DeleteCredentialsByUser(ctx context.Context, userID int64) error

	SaveSession(ctx context.Context, challengeID string, payload []byte, ttl time.Duration) error
	ConsumeSession(ctx context.Context, challengeID string) ([]byte, error)
}

type storedWebAuthnSession struct {
	Mode              string               `json:"mode"`
	UserID            int64                `json:"user_id"`
	TenantID          int64                `json:"tenant_id"`
	RPID              string               `json:"rp_id"`
	RPName            string               `json:"rp_name"`
	RPOrigins         []string             `json:"rp_origins"`
	DisplayName       string               `json:"display_name,omitempty"`
	LoginSessionToken string               `json:"login_session_token,omitempty"`
	SessionData       webauthn.SessionData `json:"session_data"`
}

// WebAuthNUsecase 提供符合 FIDO2 / WebAuthN 标准的 Passkey 注册、免密登录、2FA 验证与凭证管理能力。
type WebAuthNUsecase struct {
	credRepo          WebAuthNRepo
	accountRepo       AccountRepo
	configurationRepo ConfigurationRepo
	authUc            *AuthUsecase
	eventPublisher    event.Publisher
	authConf          *conf.Auth
	logger            *slog.Logger
}

// NewWebAuthNUsecase 创建 WebAuthN 用例实例。
func NewWebAuthNUsecase(
	credRepo WebAuthNRepo,
	accountRepo AccountRepo,
	configurationRepo ConfigurationRepo,
	authUc *AuthUsecase,
	eventPublisher event.Publisher,
	authConf *conf.Auth,
	logger *slog.Logger,
) *WebAuthNUsecase {
	return &WebAuthNUsecase{
		credRepo:          credRepo,
		accountRepo:       accountRepo,
		configurationRepo: configurationRepo,
		authUc:            authUc,
		eventPublisher:    eventPublisher,
		authConf:          authConf,
		logger:            logger,
	}
}

type webAuthnUser struct {
	id          int64
	name        string
	displayName string
	credentials []webauthn.Credential
}

func (u *webAuthnUser) WebAuthnID() []byte {
	return encodeWebAuthnUserID(u.id)
}

func (u *webAuthnUser) WebAuthnName() string {
	return u.name
}

func (u *webAuthnUser) WebAuthnDisplayName() string {
	if u.displayName != "" {
		return u.displayName
	}
	return u.name
}

func (u *webAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

func encodeWebAuthnUserID(userID int64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(userID))
	return buf
}

func decodeWebAuthnUserID(handle []byte) (int64, bool) {
	if len(handle) != 8 {
		return 0, false
	}
	uid := int64(binary.BigEndian.Uint64(handle))
	return uid, uid > 0
}

func buildWebAuthnUser(acc *ent.Account, creds []*ent.WebauthnCredential) *webAuthnUser {
	waCreds := make([]webauthn.Credential, 0, len(creds))
	for _, c := range creds {
		if c.Status != webAuthnCredentialStatusEnabled {
			continue
		}
		rawID, err := base64.RawURLEncoding.DecodeString(c.CredentialID)
		if err != nil || len(rawID) == 0 {
			continue
		}
		pubKey, err := base64.RawURLEncoding.DecodeString(c.PublicKey)
		if err != nil || len(pubKey) == 0 {
			continue
		}
		aaguid, _ := hex.DecodeString(c.Aaguid)
		transports := make([]protocol.AuthenticatorTransport, 0, len(c.Transports))
		for _, t := range c.Transports {
			if strings.TrimSpace(t) != "" {
				transports = append(transports, protocol.AuthenticatorTransport(t))
			}
		}
		attType := strings.TrimSpace(c.AttestationType)
		if attType == "" {
			attType = string(protocol.PreferNoAttestation)
		}
		waCreds = append(waCreds, webauthn.Credential{
			ID:              rawID,
			PublicKey:       pubKey,
			AttestationType: attType,
			Transport:       transports,
			Flags:           webauthn.CredentialFlagsFromMsgpByte(byte(c.Flags)),
			Authenticator: webauthn.Authenticator{
				AAGUID:    aaguid,
				SignCount: uint32(c.SignCount),
			},
		})
	}
	displayName := strings.TrimSpace(acc.RealName)
	if displayName == "" {
		displayName = strings.TrimSpace(acc.Name)
	}
	if displayName == "" {
		displayName = acc.Username
	}
	return &webAuthnUser{
		id:          acc.ID,
		name:        acc.Username,
		displayName: displayName,
		credentials: waCreds,
	}
}

func generateWebAuthnChallengeID() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (uc *WebAuthNUsecase) resolveRPConfig(ctx context.Context) (rpID, rpName string, rpOrigins []string, err error) {
	rpName = "Cool Platform"
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.WebAuthnRPName) != "" {
		rpName = strings.TrimSpace(uc.authConf.WebAuthnRPName)
	}
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.WebAuthnRPID) != "" && len(uc.authConf.WebAuthnRPOrigins) > 0 {
		rpID = strings.TrimSpace(uc.authConf.WebAuthnRPID)
		rpOrigins = append([]string(nil), uc.authConf.WebAuthnRPOrigins...)
		return rpID, rpName, rpOrigins, nil
	}

	var issuerHost string
	var issuerOrigin string
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.OidcIssuer) != "" {
		if iu, parseErr := url.Parse(strings.TrimSpace(uc.authConf.OidcIssuer)); parseErr == nil && iu.Host != "" {
			issuerHost = iu.Hostname()
			issuerOrigin = iu.Scheme + "://" + iu.Host
		}
	}

	var reqOrigin string
	if tr, ok := transport.FromServerContext(ctx); ok {
		reqOrigin = strings.TrimSpace(tr.RequestHeader().Get("Origin"))
	}
	if reqOrigin != "" {
		u, parseErr := url.Parse(reqOrigin)
		if parseErr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return "", "", nil, errors.Forbidden("WEBAUTHN_ORIGIN_FORBIDDEN", "不允许的通行密钥请求来源")
		}
		host := u.Hostname()
		isLocal := host == "localhost" || host == "127.0.0.1"
		matchesIssuer := issuerHost != "" && strings.EqualFold(host, issuerHost)
		if !isLocal && !matchesIssuer {
			return "", "", nil, errors.Forbidden("WEBAUTHN_ORIGIN_FORBIDDEN", "不允许的通行密钥请求来源")
		}
		normalized := u.Scheme + "://" + u.Host
		return host, rpName, []string{normalized}, nil
	}

	if issuerHost != "" && issuerOrigin != "" {
		return issuerHost, rpName, []string{issuerOrigin}, nil
	}
	return "localhost", rpName, []string{"http://localhost:8002", "http://127.0.0.1:8002"}, nil
}

func newWebAuthnInstance(rpID, rpName string, rpOrigins []string) (*webauthn.WebAuthn, error) {
	return webauthn.New(&webauthn.Config{
		RPID:          rpID,
		RPDisplayName: rpName,
		RPOrigins:     rpOrigins,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		},
	})
}

func (uc *WebAuthNUsecase) isPasskeyLoginEnabled(ctx context.Context, tenantID int64) bool {
	if uc.configurationRepo == nil || tenantID <= 0 {
		return false
	}
	if cfg, err := uc.configurationRepo.FindByKey(ctx, tenantID, ConfigLoginPasskeyEnable); err == nil && cfg != nil {
		val := strings.TrimSpace(effectiveConfigurationValue(cfg))
		if val != "" {
			return parsePublicBool(val)
		}
	}
	return false
}

// StartRegistrationFromProto 开始 Passkey 注册流程（仅已认证用户）。
func (uc *WebAuthNUsecase) StartRegistrationFromProto(ctx context.Context, req *v1.StartRegistrationRequest) (*v1.StartRegistrationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	acc, err := uc.accountRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	existing, err := uc.credRepo.ListCredentialsByUserID(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	waUser := buildWebAuthnUser(acc, existing)

	rpID, rpName, rpOrigins, err := uc.resolveRPConfig(ctx)
	if err != nil {
		return nil, err
	}
	wa, err := newWebAuthnInstance(rpID, rpName, rpOrigins)
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_INIT_FAILED", "初始化通行密钥服务失败")
	}

	exclusions := make([]protocol.CredentialDescriptor, 0, len(waUser.credentials))
	for _, c := range waUser.credentials {
		exclusions = append(exclusions, c.Descriptor())
	}

	authSelection := protocol.AuthenticatorSelection{
		ResidentKey:      protocol.ResidentKeyRequirementPreferred,
		UserVerification: protocol.VerificationPreferred,
	}

	creation, sessionData, err := wa.BeginRegistration(
		waUser,
		webauthn.WithExclusions(exclusions),
		webauthn.WithAuthenticatorSelection(authSelection),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
	)
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_BEGIN_FAILED", "构建通行密钥注册选项失败")
	}

	optionsJSON, err := json.Marshal(creation)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "序列化通行密钥选项失败")
	}

	challengeID, err := generateWebAuthnChallengeID()
	if err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "生成挑战标识失败")
	}

	payload, err := json.Marshal(&storedWebAuthnSession{
		Mode:        webAuthnModeRegister,
		UserID:      acc.ID,
		TenantID:    acc.TenantID,
		RPID:        rpID,
		RPName:      rpName,
		RPOrigins:   rpOrigins,
		DisplayName: strings.TrimSpace(req.DisplayName),
		SessionData: *sessionData,
	})
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_SESSION_FAILED", "序列化通行密钥会话失败")
	}
	if err := uc.credRepo.SaveSession(ctx, challengeID, payload, webAuthnSessionTTL); err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "保存通行密钥挑战失败")
	}

	return &v1.StartRegistrationResponse{
		ChallengeId:     challengeID,
		CreationOptions: string(optionsJSON),
	}, nil
}

// FinishRegistrationFromProto 完成 Passkey 注册校验并落库。
func (uc *WebAuthNUsecase) FinishRegistrationFromProto(ctx context.Context, req *v1.FinishRegistrationRequest) (*v1.FinishRegistrationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if strings.TrimSpace(req.ChallengeId) == "" || strings.TrimSpace(req.CredentialJson) == "" {
		return nil, errors.BadRequest("WEBAUTHN_INVALID_REQUEST", "缺少通行密钥注册挑战或响应数据")
	}

	rawSession, err := uc.credRepo.ConsumeSession(ctx, req.ChallengeId)
	if err != nil {
		if stderrors.Is(err, ErrChallengeInvalid) {
			return nil, ErrChallengeExpired
		}
		return nil, errors.InternalServer("CONSUME_CHALLENGE_FAILED", "读取通行密钥挑战失败")
	}
	var stored storedWebAuthnSession
	if err := json.Unmarshal(rawSession, &stored); err != nil {
		return nil, ErrChallengeInvalid
	}
	if stored.Mode != webAuthnModeRegister || stored.UserID != claims.UserID {
		return nil, ErrChallengeInvalid
	}

	acc, err := uc.accountRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	existing, err := uc.credRepo.ListCredentialsByUserID(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	waUser := buildWebAuthnUser(acc, existing)

	rpName := strings.TrimSpace(stored.RPName)
	if rpName == "" {
		rpName = "Cool Platform"
	}
	wa, err := newWebAuthnInstance(stored.RPID, rpName, stored.RPOrigins)
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_INIT_FAILED", "初始化通行密钥验证器失败")
	}
	parsedResp, err := protocol.ParseCredentialCreationResponseBody(strings.NewReader(req.CredentialJson))
	if err != nil {
		return nil, errors.BadRequest("WEBAUTHN_INVALID_PAYLOAD", fmt.Sprintf("通行密钥响应格式无效: %v", err))
	}
	waCred, err := wa.CreateCredential(waUser, stored.SessionData, parsedResp)
	if err != nil {
		if uc.logger != nil {
			uc.logger.Warn("webauthn_register_verify_failed",
				slog.Int64("user_id", acc.ID),
				slog.Any("error", err),
			)
		}
		return nil, errors.BadRequest("WEBAUTHN_VERIFY_FAILED", "通行密钥注册校验失败")
	}

	credIDEncoded := base64.RawURLEncoding.EncodeToString(waCred.ID)
	if _, findErr := uc.credRepo.FindCredentialByCredentialID(ctx, credIDEncoded); findErr == nil {
		return nil, ErrCredentialAlreadyExists
	}

	transports := make([]string, 0, len(waCred.Transport))
	for _, t := range waCred.Transport {
		transports = append(transports, string(t))
	}

	ipAddress, userAgent := extractTransportInfo(ctx)
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = stored.DisplayName
	}
	if displayName == "" {
		displayName = formatPasskeyDefaultName(userAgent)
	}

	created, err := uc.credRepo.CreateCredential(ctx, &ent.WebauthnCredential{
		TenantID:        acc.TenantID,
		UserID:          acc.ID,
		CredentialID:    credIDEncoded,
		PublicKey:       base64.RawURLEncoding.EncodeToString(waCred.PublicKey),
		SignCount:       int64(waCred.Authenticator.SignCount),
		Aaguid:          hex.EncodeToString(waCred.Authenticator.AAGUID),
		AttestationType: waCred.AttestationType,
		CredentialType:  "public-key",
		Transports:      transports,
		DisplayName:     &displayName,
		Flags:           int32(waCred.Flags.MsgpByte()),
		Status:          webAuthnCredentialStatusEnabled,
	})
	if err != nil {
		return nil, errors.InternalServer("SAVE_CREDENTIAL_FAILED", "保存通行密钥失败")
	}

	RecordUserSecurityEvent(ctx, event.EventWebAuthNChecked, acc.ID, acc.TenantID, ipAddress, map[string]any{
		"action":        "passkey_registered",
		"credential_id": fmt.Sprintf("%d", created.ID),
		"display_name":  displayName,
		"user_agent":    userAgent,
	})

	return &v1.FinishRegistrationResponse{
		Credential: credentialToProto(created),
	}, nil
}

// StartAuthenticationFromProto 开始 Passkey 认证流程（支持一键免密登录与 2FA 因子验证）。
func (uc *WebAuthNUsecase) StartAuthenticationFromProto(ctx context.Context, req *v1.StartAuthenticationRequest) (*v1.StartAuthenticationResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "租户 ID 不能为空")
	}

	rpID, rpName, rpOrigins, err := uc.resolveRPConfig(ctx)
	if err != nil {
		return nil, err
	}
	wa, err := newWebAuthnInstance(rpID, rpName, rpOrigins)
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_INIT_FAILED", "初始化通行密钥服务失败")
	}

	opts := []webauthn.LoginOption{
		webauthn.WithUserVerification(protocol.VerificationPreferred),
	}

	var (
		mode           = webAuthnModeLogin
		targetAccount  *ent.Account
		assertion      *protocol.CredentialAssertion
		sessionData    *webauthn.SessionData
		loginFlowToken = strings.TrimSpace(req.LoginSessionToken)
		resolvedUserID int64
	)

	if loginFlowToken != "" {
		if uc.authUc == nil {
			return nil, errors.InternalServer("AUTH_UNAVAILABLE", "认证服务不可用")
		}
		acc, verifyErr := uc.authUc.LoadVerified2FAAccount(ctx, loginFlowToken)
		if verifyErr != nil {
			return nil, verifyErr
		}
		mode = webAuthnModeMFA
		targetAccount = acc
		tenantID = acc.TenantID
	} else {
		if !uc.isPasskeyLoginEnabled(ctx, tenantID) {
			return nil, errors.Forbidden("PASSKEY_DISABLED", "当前租户未启用通行密钥登录")
		}
		if identity := strings.TrimSpace(req.Identity); identity != "" {
			acc := uc.findAccountByIdentity(ctx, identity)
			if acc == nil || acc.Status != 1 || (acc.TenantID != tenantID && !acc.IsSuper) {
				return nil, errors.NotFound("ACCOUNT_OR_PASSKEY_NOT_FOUND", "未找到可用通行密钥")
			}
			targetAccount = acc
		}
	}

	if targetAccount != nil {
		creds, listErr := uc.credRepo.ListCredentialsByUserID(ctx, targetAccount.ID)
		if listErr != nil {
			return nil, listErr
		}
		waUser := buildWebAuthnUser(targetAccount, creds)
		if len(waUser.credentials) == 0 {
			return nil, errors.BadRequest("WEBAUTHN_NO_CREDENTIALS", "当前账号未绑定可用通行密钥")
		}
		resolvedUserID = targetAccount.ID
		assertion, sessionData, err = wa.BeginLogin(waUser, opts...)
	} else {
		assertion, sessionData, err = wa.BeginDiscoverableLogin(opts...)
	}
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_BEGIN_LOGIN_FAILED", "生成通行密钥验证挑战失败")
	}

	optionsJSON, err := json.Marshal(assertion)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "序列化通行密钥选项失败")
	}
	challengeID, err := generateWebAuthnChallengeID()
	if err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "生成挑战标识失败")
	}

	payload, err := json.Marshal(&storedWebAuthnSession{
		Mode:              mode,
		UserID:            resolvedUserID,
		TenantID:          tenantID,
		RPID:              rpID,
		RPName:            rpName,
		RPOrigins:         rpOrigins,
		LoginSessionToken: loginFlowToken,
		SessionData:       *sessionData,
	})
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_SESSION_FAILED", "序列化通行密钥会话失败")
	}
	if err := uc.credRepo.SaveSession(ctx, challengeID, payload, webAuthnSessionTTL); err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "保存通行密钥挑战失败")
	}

	return &v1.StartAuthenticationResponse{
		ChallengeId:    challengeID,
		RequestOptions: string(optionsJSON),
	}, nil
}

// FinishAuthenticationFromProto 完成 Passkey 签名验证并签发登录会话与令牌。
func (uc *WebAuthNUsecase) FinishAuthenticationFromProto(ctx context.Context, req *v1.FinishAuthenticationRequest) (*v1.FinishAuthenticationResponse, error) {
	if strings.TrimSpace(req.ChallengeId) == "" || strings.TrimSpace(req.CredentialJson) == "" {
		return nil, errors.BadRequest("WEBAUTHN_INVALID_REQUEST", "缺少通行密钥认证挑战或签名响应")
	}

	rawSession, err := uc.credRepo.ConsumeSession(ctx, req.ChallengeId)
	if err != nil {
		if stderrors.Is(err, ErrChallengeInvalid) {
			return nil, ErrChallengeExpired
		}
		return nil, errors.InternalServer("CONSUME_CHALLENGE_FAILED", "读取通行密钥挑战失败")
	}
	var stored storedWebAuthnSession
	if err := json.Unmarshal(rawSession, &stored); err != nil {
		return nil, ErrChallengeInvalid
	}

	if stored.Mode == webAuthnModeLogin && !uc.isPasskeyLoginEnabled(ctx, stored.TenantID) {
		return nil, errors.Forbidden("PASSKEY_DISABLED", "当前租户未启用通行密钥登录")
	}

	rpName := strings.TrimSpace(stored.RPName)
	if rpName == "" {
		rpName = "Cool Platform"
	}
	wa, err := newWebAuthnInstance(stored.RPID, rpName, stored.RPOrigins)
	if err != nil {
		return nil, errors.InternalServer("WEBAUTHN_INIT_FAILED", "初始化通行密钥验证器失败")
	}
	parsedResp, err := protocol.ParseCredentialRequestResponseBody(strings.NewReader(req.CredentialJson))
	if err != nil {
		return nil, errors.BadRequest("WEBAUTHN_INVALID_PAYLOAD", fmt.Sprintf("通行密钥响应格式无效: %v", err))
	}

	var (
		matchedAccount *ent.Account
		waCred         *webauthn.Credential
	)
	if stored.UserID > 0 {
		scopedCtx := middleware.WithTenantID(ctx, stored.TenantID)
		acc, findErr := uc.accountRepo.FindByID(scopedCtx, stored.UserID)
		if findErr != nil || (acc.TenantID != stored.TenantID && !acc.IsSuper) {
			return nil, ErrAccountNotFound
		}
		creds, listErr := uc.credRepo.ListCredentialsByUserID(ctx, acc.ID)
		if listErr != nil {
			return nil, listErr
		}
		waUser := buildWebAuthnUser(acc, creds)
		waCred, err = wa.ValidateLogin(waUser, stored.SessionData, parsedResp)
		matchedAccount = acc
	} else {
		var resolvedAcc *ent.Account
		handler := func(rawID, userHandle []byte) (webauthn.User, error) {
			var uid int64
			if id, ok := decodeWebAuthnUserID(userHandle); ok {
				uid = id
			} else if len(rawID) > 0 {
				if dbCred, credErr := uc.credRepo.FindCredentialByCredentialID(ctx, base64.RawURLEncoding.EncodeToString(rawID)); credErr == nil && dbCred != nil {
					uid = dbCred.UserID
				}
			}
			if uid <= 0 {
				return nil, ErrAccountNotFound
			}
			scopedCtx := middleware.WithTenantID(ctx, stored.TenantID)
			acc, accErr := uc.accountRepo.FindByID(scopedCtx, uid)
			if accErr != nil {
				return nil, ErrAccountNotFound
			}
			if acc.TenantID != stored.TenantID && !acc.IsSuper {
				return nil, ErrAccountNotFound
			}
			creds, listErr := uc.credRepo.ListCredentialsByUserID(ctx, acc.ID)
			if listErr != nil {
				return nil, listErr
			}
			resolvedAcc = acc
			return buildWebAuthnUser(acc, creds), nil
		}
		_, waCred, err = wa.ValidatePasskeyLogin(handler, stored.SessionData, parsedResp)
		matchedAccount = resolvedAcc
	}

	ipAddress, userAgent := extractTransportInfo(ctx)
	if err != nil || waCred == nil || matchedAccount == nil {
		if uc.logger != nil {
			var uid int64
			if matchedAccount != nil {
				uid = matchedAccount.ID
			}
			uc.logger.Warn("webauthn_auth_verify_failed",
				slog.Int64("user_id", uid),
				slog.String("mode", stored.Mode),
				slog.Any("error", err),
			)
		}
		if uc.eventPublisher != nil && matchedAccount != nil {
			evt := event.NewSessionEvent(event.EventWebAuthNFailed, 0, matchedAccount.ID, matchedAccount.TenantID).
				WithIPAddress(ipAddress).
				WithUserAgent(userAgent).
				WithAuthMethod(event.AuthMethodWebAuthN)
			_ = uc.eventPublisher.PublishAsync(ctx, evt)
		}
		return nil, errors.Unauthorized("WEBAUTHN_VERIFY_FAILED", "通行密钥验证失败")
	}

	if waCred.Authenticator.CloneWarning {
		return nil, errors.Forbidden("WEBAUTHN_CLONE_DETECTED", "检测到异常凭据计数器，已拒绝本次登录")
	}

	if matchedAccount.Status != 1 {
		return nil, errors.Forbidden("ACCOUNT_DISABLED", "账号已被禁用")
	}
	if matchedAccount.LockedUntil != nil && matchedAccount.LockedUntil.After(time.Now()) {
		return nil, errors.Forbidden("ACCOUNT_LOCKED", "账号已被锁定，请稍后再试")
	}

	credIDEncoded := base64.RawURLEncoding.EncodeToString(waCred.ID)
	if dbCred, findErr := uc.credRepo.FindCredentialByCredentialID(ctx, credIDEncoded); findErr == nil && dbCred != nil {
		_ = uc.credRepo.UpdateCredentialUsage(ctx, dbCred.ID, int64(waCred.Authenticator.SignCount), int32(waCred.Flags.MsgpByte()))
	}

	var clearFlowToken string
	if stored.Mode == webAuthnModeMFA {
		token := strings.TrimSpace(req.LoginSessionToken)
		if token == "" || token != stored.LoginSessionToken {
			return nil, ErrChallengeInvalid
		}
		if _, verifyErr := uc.authUc.LoadVerified2FAAccount(ctx, token); verifyErr != nil {
			return nil, verifyErr
		}
		clearFlowToken = token
	}

	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventWebAuthNChecked, 0, matchedAccount.ID, matchedAccount.TenantID).
			WithIPAddress(ipAddress).
			WithUserAgent(userAgent).
			WithAuthMethod(event.AuthMethodWebAuthN)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	if uc.authUc == nil {
		return nil, errors.InternalServer("AUTH_UNAVAILABLE", "认证服务不可用")
	}
	if err := uc.authUc.EnforceLoginIPPolicy(ctx, matchedAccount.TenantID, ipAddress, matchedAccount.Username, userAgent); err != nil {
		return nil, err
	}
	loginResp, err := uc.authUc.IssueAuthenticatedSession(ctx, matchedAccount, SessionIssueOptions{
		ClearFlowToken: clearFlowToken,
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		AuthMethod:     event.AuthMethodWebAuthN,
		AuthMethods:    []string{"hwk", "mfa"},
	})
	if err != nil {
		return nil, err
	}

	return &v1.FinishAuthenticationResponse{
		AccessToken:  loginResp.AccessToken,
		RefreshToken: loginResp.RefreshToken,
		TokenType:    loginResp.TokenType,
		ExpiresIn:    loginResp.ExpiresIn,
		SessionId:    fmt.Sprintf("%d", loginResp.SessionID),
	}, nil
}

func (uc *WebAuthNUsecase) findAccountByIdentity(ctx context.Context, identity string) *ent.Account {
	if strings.Contains(identity, "@") {
		if acc, err := uc.accountRepo.FindByEmail(ctx, identity); err == nil {
			return acc
		}
	}
	if acc, err := uc.accountRepo.FindByName(ctx, identity); err == nil {
		return acc
	}
	if acc, err := uc.accountRepo.FindByMobile(ctx, identity); err == nil {
		return acc
	}
	return nil
}

// ListCredentialsFromProto 列出当前用户所有通行密钥。
func (uc *WebAuthNUsecase) ListCredentialsFromProto(ctx context.Context, _ *emptypb.Empty) (*v1.ListCredentialsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	credentials, err := uc.credRepo.ListCredentialsByUserID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.InternalServer("LIST_CREDENTIALS_FAILED", "获取通行密钥列表失败")
	}
	result := make([]*v1.Credential, len(credentials))
	for i, cred := range credentials {
		result[i] = credentialToProto(cred)
	}
	return &v1.ListCredentialsResponse{
		Credentials: result,
	}, nil
}

func canAccessCredential(claims authn.Claims, cred *ent.WebauthnCredential) bool {
	if cred == nil || cred.UserID != claims.UserID {
		return false
	}
	if claims.IsSuper || cred.TenantID == 0 || claims.TenantID == 0 {
		return true
	}
	return cred.TenantID == claims.TenantID
}

// UpdateCredentialFromProto 重命名当前用户通行密钥。
func (uc *WebAuthNUsecase) UpdateCredentialFromProto(ctx context.Context, req *v1.UpdateCredentialRequest) (*v1.UpdateCredentialResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	name := strings.TrimSpace(req.DisplayName)
	if name == "" {
		return nil, errors.BadRequest("WEBAUTHN_INVALID_DISPLAY_NAME", "通行密钥名称不能为空")
	}
	cred, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil || !canAccessCredential(claims, cred) {
		return nil, ErrCredentialNotFound
	}
	if err := uc.credRepo.UpdateCredentialDisplayName(ctx, req.Id, name); err != nil {
		return nil, errors.InternalServer("UPDATE_CREDENTIAL_FAILED", "更新通行密钥名称失败")
	}

	updated, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}
	return &v1.UpdateCredentialResponse{
		Credential: credentialToProto(updated),
	}, nil
}

// DeleteCredentialFromProto 删除当前用户通行密钥。
func (uc *WebAuthNUsecase) DeleteCredentialFromProto(ctx context.Context, req *v1.DeleteCredentialRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	cred, err := uc.credRepo.FindCredentialByID(ctx, req.Id)
	if err != nil || !canAccessCredential(claims, cred) {
		return nil, ErrCredentialNotFound
	}
	if err := uc.credRepo.DeleteCredential(ctx, req.Id); err != nil {
		return nil, errors.InternalServer("DELETE_CREDENTIAL_FAILED", "删除通行密钥失败")
	}
	return &emptypb.Empty{}, nil
}

func formatPasskeyDefaultName(userAgent string) string {
	var browser, osName string
	switch {
	case strings.Contains(userAgent, "Edg/"):
		browser = "Edge"
	case strings.Contains(userAgent, "Chrome/"):
		browser = "Chrome"
	case strings.Contains(userAgent, "Firefox/"):
		browser = "Firefox"
	case strings.Contains(userAgent, "Safari/"):
		browser = "Safari"
	}
	switch {
	case strings.Contains(userAgent, "iPhone"), strings.Contains(userAgent, "iPad"):
		osName = "iOS"
	case strings.Contains(userAgent, "Android"):
		osName = "Android"
	case strings.Contains(userAgent, "Mac OS X"), strings.Contains(userAgent, "Macintosh"):
		osName = "macOS"
	case strings.Contains(userAgent, "Windows"):
		osName = "Windows"
	case strings.Contains(userAgent, "Linux"):
		osName = "Linux"
	}
	if browser != "" && osName != "" {
		return browser + " / " + osName
	}
	if osName != "" {
		return osName + " 通行密钥"
	}
	if browser != "" {
		return browser + " 通行密钥"
	}
	return "通行密钥"
}

func credentialToProto(c *ent.WebauthnCredential) *v1.Credential {
	proto := &v1.Credential{
		Id:         c.ID,
		Transports: c.Transports,
		CreatedAt:  timestamppb.New(c.CreatedAt),
	}
	if c.DisplayName != nil {
		proto.DisplayName = *c.DisplayName
	}
	if c.LastUsedAt != nil {
		proto.LastUsedAt = timestamppb.New(*c.LastUsedAt)
	}
	return proto
}
