package saml

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"time"

	"github.com/crewjam/saml"
)

// SAMLService SAML 服务封装
type SAMLService struct {
	provider        *SAMLServiceProvider
	sessionStore    SessionStore
	responseIDStore ResponseIDStore
}

// NewSAMLService 创建 SAML 服务
func NewSAMLService(
	provider *SAMLServiceProvider,
	sessionStore SessionStore,
	responseIDStore ResponseIDStore,
) *SAMLService {
	return &SAMLService{
		provider:        provider,
		sessionStore:    sessionStore,
		responseIDStore: responseIDStore,
	}
}

// InitiateSSO 发起 SSO 登录
func (s *SAMLService) InitiateSSO(ctx context.Context, providerID int64, relayState string) (string, error) {
	if s.provider == nil {
		return "", fmt.Errorf("SAML service not configured")
	}
	// 生成 AuthnRequest
	_, redirectURL, err := s.provider.GetAuthnRequest(relayState)
	if err != nil {
		return "", fmt.Errorf("generate authn request failed: %w", err)
	}

	return redirectURL, nil
}

// ProcessResponse 处理 SAML Response
func (s *SAMLService) ProcessResponse(ctx context.Context, response *saml.Response) (*SAMLSession, error) {
	if s.provider == nil {
		return nil, fmt.Errorf("SAML service not configured")
	}
	// 验证 Response
	if err := s.provider.ValidateResponse(ctx, response); err != nil {
		return nil, err
	}

	// 防重放攻击检查
	if s.responseIDStore != nil {
		exists, err := s.responseIDStore.Exists(ctx, response.ID)
		if err != nil {
			return nil, fmt.Errorf("check response ID failed: %w", err)
		}
		if exists {
			return nil, ErrSAMLReplayAttack
		}

		// 记录 Response ID
		if err := s.responseIDStore.Record(ctx, response.ID); err != nil {
			return nil, fmt.Errorf("record response ID failed: %w", err)
		}
	}

	// 提取 Assertion
	if response.Assertion == nil {
		return nil, ErrInvalidSAMLResponse
	}

	assertion := response.Assertion

	// 提取 NameID
	nameID := ExtractNameID(assertion)
	if nameID == "" {
		return nil, ErrInvalidSAMLResponse
	}

	// 提取 SessionIndex
	sessionIndex := ExtractSessionIndex(assertion)

	// 序列化属性
	attributesJSON, err := SerializeAttributes(assertion)
	if err != nil {
		return nil, fmt.Errorf("serialize attributes failed: %w", err)
	}

	// 创建 Session
	session := &SAMLSession{
		NameID:       nameID,
		SessionIndex: sessionIndex,
		Attributes:   attributesJSON,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(DefaultSessionLifetime),
	}

	if s.sessionStore != nil {
		if err := s.sessionStore.Create(ctx, session); err != nil {
			return nil, fmt.Errorf("create session failed: %w", err)
		}
	}

	return session, nil
}

// InitiateSLO 发起 SLO 登出
func (s *SAMLService) InitiateSLO(ctx context.Context, sessionID string, relayState string) (string, error) {
	if s.provider == nil {
		return "", fmt.Errorf("SAML service not configured")
	}
	if s.sessionStore == nil {
		return "", fmt.Errorf("SAML session store not configured")
	}
	// 获取 Session
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return "", err
	}

	// 生成 LogoutRequest
	logoutRequest, err := s.provider.sp.MakeLogoutRequest(
		s.provider.sp.GetSLOBindingLocation(saml.HTTPRedirectBinding),
		saml.HTTPRedirectBinding,
	)
	if err != nil {
		return "", fmt.Errorf("make logout request failed: %w", err)
	}

	// 设置 NameID
	logoutRequest.NameID = &saml.NameID{
		Value: session.NameID,
	}

	// 设置 SessionIndex
	if session.SessionIndex != "" {
		logoutRequest.SessionIndex = &saml.SessionIndex{Value: session.SessionIndex}
	}

	// 生成重定向 URL
	redirectURL := logoutRequest.Redirect(relayState)

	// 删除本地 Session
	if err := s.sessionStore.Delete(ctx, sessionID); err != nil {
		return "", fmt.Errorf("delete session failed: %w", err)
	}

	return redirectURL.String(), nil
}

// ProcessSLORequest 处理 IdP 发起的登出请求
func (s *SAMLService) ProcessSLORequest(ctx context.Context, logoutRequest *saml.LogoutRequest) error {
	if s.provider == nil {
		return fmt.Errorf("SAML service not configured")
	}
	if s.sessionStore == nil {
		return fmt.Errorf("SAML session store not configured")
	}
	// 验证 LogoutRequest
	if err := s.validateLogoutRequest(logoutRequest); err != nil {
		return err
	}

	// 根据 SessionIndex 删除 Session
	if logoutRequest.SessionIndex != nil && logoutRequest.SessionIndex.Value != "" {
		if err := s.sessionStore.DeleteBySessionIndex(ctx, logoutRequest.SessionIndex.Value); err != nil {
			return fmt.Errorf("delete session by session index failed: %w", err)
		}
	}

	return nil
}

// ProcessSLOResponse 处理登出响应
func (s *SAMLService) ProcessSLOResponse(ctx context.Context, logoutResponse *saml.LogoutResponse) error {
	if s.provider == nil {
		return fmt.Errorf("SAML service not configured")
	}
	// 验证 LogoutResponse
	if err := s.validateLogoutResponse(logoutResponse); err != nil {
		return err
	}

	// 检查登出状态
	if logoutResponse.Status.StatusCode.Value != saml.StatusSuccess {
		return fmt.Errorf("logout failed: %s", logoutResponse.Status.StatusCode.Value)
	}

	return nil
}

// validateLogoutRequest 验证 LogoutRequest
func (s *SAMLService) validateLogoutRequest(request *saml.LogoutRequest) error {
	// 验证 Destination
	if request.Destination != "" && request.Destination != s.provider.sp.SloURL.String() {
		return ErrSAMLDestinationInvalid
	}

	// 验证时间
	now := time.Now()
	maxClockSkew := 5 * time.Minute

	if request.IssueInstant.Add(maxClockSkew).Before(now) {
		return ErrSAMLTimeInvalid
	}

	return nil
}

// validateLogoutResponse 验证 LogoutResponse
func (s *SAMLService) validateLogoutResponse(response *saml.LogoutResponse) error {
	// 验证 Destination
	if response.Destination != "" && response.Destination != s.provider.sp.SloURL.String() {
		return ErrSAMLDestinationInvalid
	}

	// 验证时间
	now := time.Now()
	maxClockSkew := 5 * time.Minute

	if response.IssueInstant.Add(maxClockSkew).Before(now) {
		return ErrSAMLTimeInvalid
	}

	return nil
}

// GetProvider 获取 ServiceProvider
func (s *SAMLService) GetProvider() *SAMLServiceProvider {
	return s.provider
}

// ParseResponseFromPOST 从 POST 请求解析 SAML Response
func ParseResponseFromPOST(encodedResponse string) (*saml.Response, error) {
	response := &saml.Response{}
	if err := xml.Unmarshal([]byte(encodedResponse), response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}
	return response, nil
}

// ParseLogoutRequestFromPOST 从 POST 请求解析 LogoutRequest
func ParseLogoutRequestFromPOST(encodedRequest string) (*saml.LogoutRequest, error) {
	request := &saml.LogoutRequest{}
	if err := xml.Unmarshal([]byte(encodedRequest), request); err != nil {
		return nil, fmt.Errorf("unmarshal logout request failed: %w", err)
	}
	return request, nil
}

// ParseLogoutResponseFromPOST 从 POST 请求解析 LogoutResponse
func ParseLogoutResponseFromPOST(encodedResponse string) (*saml.LogoutResponse, error) {
	response := &saml.LogoutResponse{}
	if err := xml.Unmarshal([]byte(encodedResponse), response); err != nil {
		return nil, fmt.Errorf("unmarshal logout response failed: %w", err)
	}
	return response, nil
}

// GenerateRelayState 生成 RelayState
func GenerateRelayState() string {
	return url.QueryEscape(fmt.Sprintf("%d", time.Now().UnixNano()))
}