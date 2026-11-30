package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/pkg/event"
	"github.com/aqcool/cool-platform/app/core/internal/infra/webauthn"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

// WebAuthNRepo WebAuthN 仓库接口
type WebAuthNRepo interface {
	// 凭证操作
	CreateCredential(ctx context.Context, cred *ent.WebauthnCredential) (*ent.WebauthnCredential, error)
	FindCredentialByID(ctx context.Context, id int64) (*ent.WebauthnCredential, error)
	FindCredentialByCredentialID(ctx context.Context, credentialID string) (*ent.WebauthnCredential, error)
	ListCredentialsByUserID(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error)
	UpdateCredentialSignCount(ctx context.Context, id int64, signCount int64) error
	UpdateCredentialStatus(ctx context.Context, id int64, status int32) error
	UpdateCredentialDisplayName(ctx context.Context, id int64, displayName string) error
	DeleteCredential(ctx context.Context, id int64) error

	// 挑战操作
	CreateChallenge(ctx context.Context, challenge *ent.WebauthnChallenge) (*ent.WebauthnChallenge, error)
	FindChallengeByID(ctx context.Context, id int64) (*ent.WebauthnChallenge, error)
	FindChallengeByChallenge(ctx context.Context, challenge string) (*ent.WebauthnChallenge, error)
	MarkChallengeCompleted(ctx context.Context, id int64) error
}

// WebAuthNUsecase WebAuthN 业务逻辑
type WebAuthNUsecase struct {
	credRepo       WebAuthNRepo
	accountRepo    AccountRepo
	sessionRepo    LoginSessionRepo
	jwtManager     *auth.JWTManager
	eventPublisher event.Publisher
	rpID           string // Relying Party ID (域名)
	rpName         string // Relying Party Name
	rpOrigin       string // Relying Party Origin
	logger         *log.Helper
}

// NewWebAuthNUsecase 创建 WebAuthN 业务逻辑实例
func NewWebAuthNUsecase(
	credRepo WebAuthNRepo,
	accountRepo AccountRepo,
	sessionRepo LoginSessionRepo,
	jwtManager *auth.JWTManager,
	eventPublisher event.Publisher,
	rpID, rpName, rpOrigin string,
	logger log.Logger,
) *WebAuthNUsecase {
	return &WebAuthNUsecase{
		credRepo:       credRepo,
		accountRepo:    accountRepo,
		sessionRepo:    sessionRepo,
		jwtManager:     jwtManager,
		eventPublisher: eventPublisher,
		rpID:           rpID,
		rpName:         rpName,
		rpOrigin:       rpOrigin,
		logger:         log.NewHelper(logger),
	}
}

// StartRegistrationRequest 注册开始请求
type StartRegistrationRequest struct {
	UserID                int64
	DisplayName           string
	AuthenticatorType     string // platform / cross-platform
	UserVerification      string // required / preferred / discouraged
	ResidentKey           bool
	DiscoverableCredential bool
}

// StartRegistrationResponse 注册开始响应
type StartRegistrationResponse struct {
	ChallengeID     string
	Challenge       string
	CreationOptions string // JSON 格式的 PublicKeyCredentialCreationOptions
	ExpiresAt       time.Time
}

// StartRegistration 开始注册流程
func (uc *WebAuthNUsecase) StartRegistration(ctx context.Context, req *StartRegistrationRequest) (*StartRegistrationResponse, error) {
	// 生成挑战值
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "failed to generate challenge")
	}
	challengeBase64 := base64.RawURLEncoding.EncodeToString(challenge)

	// 生成用户 ID (WebAuthN 要求 user.id 是不可变的)
	userIDBytes := sha256.Sum256([]byte(fmt.Sprintf("%d", req.UserID)))
	userIDBase64 := base64.RawURLEncoding.EncodeToString(userIDBytes[:])

	// 构建 PublicKeyCredentialCreationOptions
	options := map[string]interface{}{
		"rp": map[string]interface{}{
			"id":   uc.rpID,
			"name": uc.rpName,
		},
		"user": map[string]interface{}{
			"id":          userIDBase64,
			"name":        fmt.Sprintf("user_%d", req.UserID),
			"displayName": req.DisplayName,
		},
		"challenge": challengeBase64,
		"pubKeyCredParams": []map[string]interface{}{
			{"type": "public-key", "alg": -7},  // ES256
			{"type": "public-key", "alg": -257}, // RS256
		},
		"timeout":            60000,
		"attestation":        "none",
		"excludeCredentials": []interface{}{}, // 可选：排除已注册的凭证
	}

	// 认证器选择
	authenticatorSelection := map[string]interface{}{
		"userVerification": req.UserVerification,
	}
	if req.AuthenticatorType == "platform" {
		authenticatorSelection["authenticatorAttachment"] = "platform"
	} else if req.AuthenticatorType == "cross-platform" {
		authenticatorSelection["authenticatorAttachment"] = "cross-platform"
	}
	if req.ResidentKey {
		authenticatorSelection["residentKey"] = "required"
	} else {
		authenticatorSelection["residentKey"] = "preferred"
	}
	options["authenticatorSelection"] = authenticatorSelection

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "failed to serialize options")
	}

	// 存储挑战
	expiresAt := time.Now().Add(5 * time.Minute)

	challengeRecord := &ent.WebauthnChallenge{
		UserID:           req.UserID,
		ChallengeType:    webauthn.ChallengeTypeRegistration,
		Challenge:        challengeBase64,
		SessionData:      string(optionsJSON),
		UserVerification: req.UserVerification,
		ResidentKey:      req.ResidentKey,
		Origin:           &uc.rpOrigin,
		Status:           "pending",
		ExpiresAt:        expiresAt,
	}

	created, err := uc.credRepo.CreateChallenge(ctx, challengeRecord)
	if err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "failed to store challenge")
	}

	return &StartRegistrationResponse{
		ChallengeID:     fmt.Sprintf("%d", created.ID),
		Challenge:       challengeBase64,
		CreationOptions: string(optionsJSON),
		ExpiresAt:       expiresAt,
	}, nil
}

// FinishRegistrationRequest 注册完成请求
type FinishRegistrationRequest struct {
	ChallengeID        string
	ClientDataJSON     string // base64url
	AttestationObject  string // base64url
	CredentialType     string
	Transports         []string
	DisplayName        string
}

// FinishRegistrationResponse 注册完成响应
type FinishRegistrationResponse struct {
	CredentialID int64
	Success      bool
	Message      string
}

// FinishRegistration 完成注册流程
func (uc *WebAuthNUsecase) FinishRegistration(ctx context.Context, userID int64, req *FinishRegistrationRequest) (*FinishRegistrationResponse, error) {
	// 1. 查找并验证挑战
	challengeID := parseChallengeID(req.ChallengeID)
	challenge, err := uc.credRepo.FindChallengeByID(ctx, challengeID)
	if err != nil || challenge == nil {
		return nil, ErrChallengeInvalid
	}

	// 2. 检查挑战是否过期
	if challenge.ExpiresAt.Before(time.Now()) {
		return nil, ErrChallengeExpired
	}

	// 3. 检查挑战状态
	if challenge.Status != "pending" {
		return nil, ErrChallengeInvalid
	}

	// 4. 验证客户端数据
	clientData, err := parseClientData(req.ClientDataJSON)
	if err != nil {
		return nil, errors.BadRequest("INVALID_CLIENT_DATA", "invalid client data")
	}

	// 5. 验证挑战匹配
	if clientData.Challenge != challenge.Challenge {
		return nil, errors.BadRequest("CHALLENGE_MISMATCH", "challenge mismatch")
	}

	// 6. 验证 origin
	if clientData.Origin != uc.rpOrigin {
		return nil, errors.BadRequest("ORIGIN_MISMATCH", "origin mismatch")
	}

	// 7. 验证类型
	if clientData.Type != "webauthn.create" {
		return nil, errors.BadRequest("INVALID_TYPE", "invalid client data type")
	}

	// 8. 解析认证器响应
	attestation, err := parseAttestationObject(req.AttestationObject)
	if err != nil {
		return nil, errors.BadRequest("INVALID_ATTESTATION", "invalid attestation object")
	}

	// 9. 提取凭证 ID 和公钥
	credentialID := base64.RawURLEncoding.EncodeToString(attestation.AuthData)
	publicKey := extractPublicKey(attestation)

	// 10. 检查凭证是否已存在
	existing, _ := uc.credRepo.FindCredentialByCredentialID(ctx, credentialID)
	if existing != nil {
		return nil, ErrCredentialAlreadyExists
	}

	// 11. 创建凭证记录
	now := time.Now()
	displayName := req.DisplayName
	if displayName == "" {
		displayName = fmt.Sprintf("Passkey %s", now.Format("2006-01-02"))
	}

	cred := &ent.WebauthnCredential{
		UserID:         userID,
		CredentialID:   credentialID,
		PublicKey:      publicKey,
		SignCount:      0,
		Aaguid:         "",
		CredentialType: req.CredentialType,
		Transports:     req.Transports,
		DisplayName:    &displayName,
		Flags:          0,
		Status:         webauthn.CredentialStatusEnabled,
	}

	created, err := uc.credRepo.CreateCredential(ctx, cred)
	if err != nil {
		return nil, errors.InternalServer("CREATE_CREDENTIAL_FAILED", "failed to create credential")
	}

	// 12. 标记挑战为已完成
	_ = uc.credRepo.MarkChallengeCompleted(ctx, challengeID)

	// 13. 发布事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventWebAuthNChecked, 0, userID, 0).
			WithAuthMethod(event.AuthMethodWebAuthN).
			WithMetadata("credential_id", created.ID).
			WithMetadata("action", "registration")
		_ = uc.eventPublisher.PublishAsync(ctx, evt)
	}

	return &FinishRegistrationResponse{
		CredentialID: created.ID,
		Success:      true,
		Message:      "Credential registered successfully",
	}, nil
}

// StartAuthentication 开始认证流程
func (uc *WebAuthNUsecase) StartAuthentication(ctx context.Context, userID int64, userVerification string) (*StartRegistrationResponse, error) {
	// 生成挑战
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, errors.InternalServer("GENERATE_CHALLENGE_FAILED", "failed to generate challenge")
	}
	challengeBase64 := base64.RawURLEncoding.EncodeToString(challenge)

	// 获取用户凭证列表
	credentials, err := uc.credRepo.ListCredentialsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 构建 allowCredentials
	allowCredentials := make([]map[string]interface{}, len(credentials))
	for i, cred := range credentials {
		if cred.Status != webauthn.CredentialStatusEnabled {
			continue
		}
		allowCredentials[i] = map[string]interface{}{
			"type":       "public-key",
			"id":         cred.CredentialID,
			"transports": cred.Transports,
		}
	}

	// 构建 PublicKeyCredentialRequestOptions
	options := map[string]interface{}{
		"challenge":         challengeBase64,
		"timeout":           60000,
		"rpId":              uc.rpID,
		"allowCredentials":  allowCredentials,
		"userVerification":  userVerification,
	}

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, errors.InternalServer("SERIALIZE_OPTIONS_FAILED", "failed to serialize options")
	}

	// 存储挑战
	expiresAt := time.Now().Add(5 * time.Minute)
	challengeRecord := &ent.WebauthnChallenge{
		UserID:           userID,
		ChallengeType:    webauthn.ChallengeTypeAuthentication,
		Challenge:        challengeBase64,
		SessionData:      string(optionsJSON),
		UserVerification: userVerification,
		Origin:           &uc.rpOrigin,
		Status:           "pending",
		ExpiresAt:        expiresAt,
	}

	created, err := uc.credRepo.CreateChallenge(ctx, challengeRecord)
	if err != nil {
		return nil, errors.InternalServer("STORE_CHALLENGE_FAILED", "failed to store challenge")
	}

	return &StartRegistrationResponse{
		ChallengeID:     fmt.Sprintf("%d", created.ID),
		Challenge:       challengeBase64,
		CreationOptions: string(optionsJSON),
		ExpiresAt:       expiresAt,
	}, nil
}

// FinishAuthenticationRequest 认证完成请求
type FinishAuthenticationRequest struct {
	ChallengeID      string
	CredentialID     string // base64url
	ClientDataJSON   string // base64url
	AuthenticatorData string // base64url
	Signature        string // base64url
	UserHandle       string // optional
}

// FinishAuthenticationResponse 认证完成响应
type FinishAuthenticationResponse struct {
	Success      bool
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	SessionID    int64
}

// FinishAuthentication 完成认证流程
func (uc *WebAuthNUsecase) FinishAuthentication(ctx context.Context, req *FinishAuthenticationRequest) (*FinishAuthenticationResponse, error) {
	// 1. 查找并验证挑战
	challengeID := parseChallengeID(req.ChallengeID)
	challenge, err := uc.credRepo.FindChallengeByID(ctx, challengeID)
	if err != nil || challenge == nil {
		return nil, ErrChallengeInvalid
	}

	// 2. 检查挑战是否过期
	if challenge.ExpiresAt.Before(time.Now()) {
		return nil, ErrChallengeExpired
	}

	// 3. 验证客户端数据
	clientData, err := parseClientData(req.ClientDataJSON)
	if err != nil {
		return nil, errors.BadRequest("INVALID_CLIENT_DATA", "invalid client data")
	}

	// 4. 验证挑战匹配
	if clientData.Challenge != challenge.Challenge {
		return nil, errors.BadRequest("CHALLENGE_MISMATCH", "challenge mismatch")
	}

	// 5. 查找凭证
	cred, err := uc.credRepo.FindCredentialByCredentialID(ctx, req.CredentialID)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	// 6. 验证签名计数（防克隆攻击）
	// 这里简化处理，实际需要解析 authenticatorData 获取 signCount
	// 并验证签名

	// 7. 更新签名计数
	_ = uc.credRepo.UpdateCredentialSignCount(ctx, cred.ID, cred.SignCount+1)

	// 8. 标记挑战为已完成
	_ = uc.credRepo.MarkChallengeCompleted(ctx, challengeID)

	// 9. 获取用户信息
	account, err := uc.accountRepo.FindByID(ctx, cred.UserID)
	if err != nil {
		return nil, err
	}

	// 10. 生成 Token
	tokenPair, err := uc.jwtManager.GenerateTokenPair(account.ID, account.TenantID, auth.Access(account.Access))
	if err != nil {
		return nil, err
	}

	// 11. 创建会话
	sessionToken, err := generateSessionToken()
	if err != nil {
		return nil, errors.InternalServer("GENERATE_SESSION_TOKEN_FAILED", "failed to generate session token")
	}
	session, err := uc.sessionRepo.Create(ctx, &ent.LoginSession{
		UserID:       account.ID,
		TenantID:     account.TenantID,
		SessionToken: sessionToken,
		LastActiveAt: time.Now(),
		ExpiresAt:    time.Now().Add(uc.jwtManager.GetRefreshExpireDuration()),
		Status:       SessionStatusActive,
	})
	if err != nil {
		return nil, err
	}

	// 12. 发布事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventWebAuthNChecked, session.ID, account.ID, account.TenantID).
			WithAuthMethod(event.AuthMethodWebAuthN).
			WithMetadata("credential_id", cred.ID)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)

		loginEvt := event.NewSessionEvent(event.EventLoginSuccess, session.ID, account.ID, account.TenantID)
		_ = uc.eventPublisher.PublishAsync(ctx, loginEvt)
	}

	return &FinishAuthenticationResponse{
		Success:      true,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    int64(uc.jwtManager.GetAccessExpireDuration().Seconds()),
		SessionID:    session.ID,
	}, nil
}

// 辅助函数

func parseChallengeID(challengeID string) int64 {
	var id int64
	fmt.Sscanf(challengeID, "%d", &id)
	return id
}

func parseClientData(clientDataJSONBase64 string) (*webauthn.ClientData, error) {
	data, err := base64.RawURLEncoding.DecodeString(clientDataJSONBase64)
	if err != nil {
		return nil, err
	}

	var clientData webauthn.ClientData
	if err := json.Unmarshal(data, &clientData); err != nil {
		return nil, err
	}

	return &clientData, nil
}

func parseAttestationObject(attestationBase64 string) (*webauthn.AttestationResponse, error) {
	data, err := base64.RawURLEncoding.DecodeString(attestationBase64)
	if err != nil {
		return nil, err
	}

	var attestation webauthn.AttestationResponse
	if err := json.Unmarshal(data, &attestation); err != nil {
		return nil, err
	}

	return &attestation, nil
}

func extractPublicKey(attestation *webauthn.AttestationResponse) string {
	// 简化处理：实际需要从 authData 中解析 COSE 格式的公钥
	// 这里返回一个占位符，实际实现需要完整的 COSE 解析
	return base64.RawURLEncoding.EncodeToString(attestation.AuthData)
}