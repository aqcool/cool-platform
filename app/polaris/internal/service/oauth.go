package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	stderrors "errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/pkg/authn"
	kratosErrors "github.com/go-kratos/kratos/v3/errors"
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

func writeOAuthJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeOAuthError(w http.ResponseWriter, err error) {
	var oauthErr *biz.OAuthError
	if stderrors.As(err, &oauthErr) {
		status := http.StatusBadRequest
		switch oauthErr.ErrorCode {
		case biz.OAuthErrInvalidClient:
			status = http.StatusUnauthorized
		case biz.OAuthErrServerError:
			status = http.StatusInternalServerError
		}
		writeOAuthJSON(w, status, map[string]any{
			"error":             oauthErr.ErrorCode,
			"error_description": oauthErr.ErrorDescription,
			"reason":            strings.ToUpper(oauthErr.ErrorCode),
			"message":           oauthErr.ErrorDescription,
		})
		return
	}
	ke := kratosErrors.FromError(err)
	status := int(ke.Code)
	if status < 400 || status >= 600 {
		status = http.StatusBadRequest
	}
	errCode := strings.ToLower(strings.TrimSpace(ke.Reason))
	if errCode == "" {
		errCode = "invalid_request"
	}
	writeOAuthJSON(w, status, map[string]any{
		"code":              status,
		"reason":            ke.Reason,
		"message":           ke.Message,
		"error":             errCode,
		"error_description": ke.Message,
	})
}

func isFormURLEncoded(r *http.Request) bool {
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	return strings.HasPrefix(ct, "application/x-www-form-urlencoded")
}

func injectBasicAuthIfAbsent(r *http.Request, clientID, clientSecret string) {
	if strings.TrimSpace(r.Header.Get("Authorization")) != "" || strings.TrimSpace(clientID) == "" {
		return
	}
	creds := url.QueryEscape(clientID) + ":" + url.QueryEscape(clientSecret)
	r.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(creds)))
}

// AuthorizeHTTP 标准 OIDC 浏览器授权端点（支持 PAR request_uri、浏览器 302 与一等 SPA JSON）。
func (s *OAuthService) AuthorizeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var req *v1.AuthorizeRequest
	if requestURI := strings.TrimSpace(q.Get("request_uri")); requestURI != "" {
		resolved, err := s.authUsecase.ResolvePushedAuthorizationRequest(r.Context(), q.Get("client_id"), requestURI)
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		req = resolved
	} else {
		clientID := q.Get("client_id")
		if requirePAR, _ := s.authUsecase.CheckClientRequirePAR(r.Context(), clientID); requirePAR {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "该客户端要求使用 PAR（request_uri）发起授权"))
			return
		}
		req = &v1.AuthorizeRequest{
			ClientId:            clientID,
			RedirectUri:         q.Get("redirect_uri"),
			ResponseType:        q.Get("response_type"),
			Scope:               q.Get("scope"),
			State:               q.Get("state"),
			CodeChallenge:       q.Get("code_challenge"),
			CodeChallengeMethod: q.Get("code_challenge_method"),
			Nonce:               q.Get("nonce"),
		}
	}

	claims, hasUser := authn.FromContext(r.Context())
	wantsHTML := strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
	if hasUser && claims.SubjectType == authn.SubjectUser && !wantsHTML {
		resp, err := s.authUsecase.AuthorizeFromProto(r.Context(), req)
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		writeOAuthJSON(w, http.StatusOK, map[string]string{
			"code":         resp.Code,
			"state":        resp.State,
			"redirect_url": resp.RedirectUrl,
		})
		return
	}

	var sessionCookieToken string
	if cookie, err := r.Cookie(biz.IdPSessionCookieName); err == nil {
		sessionCookieToken = cookie.Value
	}

	res, err := s.authUsecase.AuthorizeBrowser(r.Context(), req, sessionCookieToken, r.URL.RawQuery)
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, res.RedirectURL, http.StatusFound)
}

// TokenHTTP 标准 OAuth 2.0 Token 端点（兼容 application/x-www-form-urlencoded、application/json 与 HTTP Basic）。
func (s *OAuthService) TokenHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	req := &v1.TokenRequest{}
	var subjectToken, subjectTokenType, audience, deviceCode string
	if isFormURLEncoded(r) {
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求表单解析失败"))
			return
		}
		req.GrantType = r.FormValue("grant_type")
		req.Code = r.FormValue("code")
		req.ClientId = r.FormValue("client_id")
		req.ClientSecret = r.FormValue("client_secret")
		req.RedirectUri = r.FormValue("redirect_uri")
		req.CodeVerifier = r.FormValue("code_verifier")
		req.RefreshToken = r.FormValue("refresh_token")
		req.Scope = r.FormValue("scope")
		subjectToken = r.FormValue("subject_token")
		subjectTokenType = r.FormValue("subject_token_type")
		audience = r.FormValue("audience")
		deviceCode = r.FormValue("device_code")
	} else {
		var body struct {
			GrantType        string `json:"grant_type"`
			Code             string `json:"code"`
			ClientID         string `json:"client_id"`
			ClientSecret     string `json:"client_secret"`
			RedirectURI      string `json:"redirect_uri"`
			CodeVerifier     string `json:"code_verifier"`
			RefreshToken     string `json:"refresh_token"`
			Scope            string `json:"scope"`
			SubjectToken     string `json:"subject_token"`
			SubjectTokenType string `json:"subject_token_type"`
			Audience         string `json:"audience"`
			DeviceCode       string `json:"device_code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !stderrors.Is(err, io.EOF) {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求体 JSON 解析失败"))
			return
		}
		req.GrantType = body.GrantType
		req.Code = body.Code
		req.ClientId = body.ClientID
		req.ClientSecret = body.ClientSecret
		req.RedirectUri = body.RedirectURI
		req.CodeVerifier = body.CodeVerifier
		req.RefreshToken = body.RefreshToken
		req.Scope = body.Scope
		subjectToken = body.SubjectToken
		subjectTokenType = body.SubjectTokenType
		audience = body.Audience
		deviceCode = body.DeviceCode
	}

	// RFC 9449 DPoP 校验
	dpopHeader := strings.TrimSpace(r.Header.Get("DPoP"))
	if dpopHeader != "" || s.authUsecase.CheckClientRequireDPoP(r.Context(), req.ClientId) {
		if _, err := biz.VerifyDPoPProof(dpopHeader, r.Method, ""); err != nil {
			writeOAuthError(w, err)
			return
		}
	}

	// RFC 8693 Token Exchange
	if req.GrantType == biz.GrantTypeTokenExchange {
		exResp, err := s.authUsecase.ExchangeToken(r.Context(), &biz.TokenExchangeRequest{
			ClientID:         req.ClientId,
			ClientSecret:     req.ClientSecret,
			SubjectToken:     subjectToken,
			SubjectTokenType: subjectTokenType,
			Audience:         audience,
			Scope:            req.Scope,
		})
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		writeOAuthJSON(w, http.StatusOK, exResp)
		return
	}

	// RFC 8628 Device Code Polling
	if req.GrantType == biz.GrantTypeDeviceCode {
		devResp, err := s.authUsecase.PollDeviceToken(r.Context(), req.ClientId, deviceCode)
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		writeOAuthJSON(w, http.StatusOK, devResp)
		return
	}

	resp, err := s.authUsecase.TokenFromProto(r.Context(), req)
	if err != nil {
		writeOAuthError(w, err)
		return
	}

	payload := map[string]any{
		"access_token": resp.AccessToken,
		"token_type":   resp.TokenType,
		"expires_in":   resp.ExpiresIn,
	}
	if resp.RefreshToken != "" {
		payload["refresh_token"] = resp.RefreshToken
	}
	if resp.Scope != "" {
		payload["scope"] = resp.Scope
	}
	if resp.IdToken != "" {
		payload["id_token"] = resp.IdToken
	}
	writeOAuthJSON(w, http.StatusOK, payload)
}

// PARHTTP 实现 RFC 9126 Pushed Authorization Requests 端点（POST /oauth/par）。
func (s *OAuthService) PARHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "PAR 请求表单解析失败"))
		return
	}
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")
	if u, p, ok := r.BasicAuth(); ok {
		clientID, clientSecret = u, p
	}
	resp, err := s.authUsecase.PushAuthorizationRequest(r.Context(), clientID, clientSecret, &v1.AuthorizeRequest{
		ClientId:            clientID,
		RedirectUri:         r.FormValue("redirect_uri"),
		ResponseType:        r.FormValue("response_type"),
		Scope:               r.FormValue("scope"),
		State:               r.FormValue("state"),
		CodeChallenge:       r.FormValue("code_challenge"),
		CodeChallengeMethod: r.FormValue("code_challenge_method"),
		Nonce:               r.FormValue("nonce"),
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusCreated, resp)
}

// DeviceAuthorizationHTTP 实现 RFC 8628 设备授权请求端点（POST /oauth/device_authorization）。
func (s *OAuthService) DeviceAuthorizationHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	_ = r.ParseForm()
	clientID := r.FormValue("client_id")
	scope := r.FormValue("scope")
	if clientID == "" {
		var body struct {
			ClientID string `json:"client_id"`
			Scope    string `json:"scope"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		clientID, scope = body.ClientID, body.Scope
	}
	resp, err := s.authUsecase.CreateDeviceAuthorization(r.Context(), clientID, scope)
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusOK, resp)
}

// DeviceApproveHTTP 处理已登录用户在 /auth/device 页面提交的确认/拒绝动作（POST /v1/oauth/device/approve）。
func (s *OAuthService) DeviceApproveHTTP(w http.ResponseWriter, r *http.Request) {
	claims, ok := authn.FromContext(r.Context())
	if !ok || claims.UserID <= 0 {
		writeOAuthError(w, authn.ErrUnauthorized)
		return
	}
	var body struct {
		UserCode string `json:"user_code"`
		Approve  bool   `json:"approve"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.UserCode) == "" {
		writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "缺少 user_code"))
		return
	}
	if err := s.authUsecase.ApproveDeviceAuthorization(r.Context(), body.UserCode, claims.UserID, claims.TenantID, body.Approve); err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// IntrospectHTTP 标准 RFC 7662 Token 内省端点（兼容 form-urlencoded / JSON 与 HTTP Basic / Post 客户端凭据）。
func (s *OAuthService) IntrospectHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	req := &v1.IntrospectRequest{}
	var formClientID, formClientSecret string
	if isFormURLEncoded(r) {
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求表单解析失败"))
			return
		}
		req.Token = r.FormValue("token")
		req.TokenTypeHint = r.FormValue("token_type_hint")
		formClientID = r.FormValue("client_id")
		formClientSecret = r.FormValue("client_secret")
	} else {
		var body struct {
			Token         string `json:"token"`
			TokenTypeHint string `json:"token_type_hint"`
			ClientID      string `json:"client_id"`
			ClientSecret  string `json:"client_secret"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !stderrors.Is(err, io.EOF) {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求体 JSON 解析失败"))
			return
		}
		req.Token = body.Token
		req.TokenTypeHint = body.TokenTypeHint
		formClientID = body.ClientID
		formClientSecret = body.ClientSecret
	}
	injectBasicAuthIfAbsent(r, formClientID, formClientSecret)

	resp, err := s.authUsecase.IntrospectFromProto(r.Context(), req)
	if err != nil {
		writeOAuthError(w, err)
		return
	}

	payload := struct {
		Active    bool   `json:"active"`
		Scope     string `json:"scope,omitempty"`
		ClientID  string `json:"client_id,omitempty"`
		Username  string `json:"username,omitempty"`
		TokenType string `json:"token_type,omitempty"`
		Exp       int64  `json:"exp,omitempty"`
		Iat       int64  `json:"iat,omitempty"`
		Nbf       int64  `json:"nbf,omitempty"`
		Sub       string `json:"sub,omitempty"`
		Aud       string `json:"aud,omitempty"`
		Iss       string `json:"iss,omitempty"`
		Jti       string `json:"jti,omitempty"`
		UserID    int64  `json:"user_id,omitempty"`
		TenantID  int64  `json:"tenant_id,omitempty"`
		IsSuper   bool   `json:"is_super,omitempty"`
		ACR       string `json:"acr,omitempty"`
		AuthTime  int64  `json:"auth_time,omitempty"`
	}{
		Active:    resp.Active,
		Scope:     resp.Scope,
		ClientID:  resp.ClientId,
		Username:  resp.Username,
		TokenType: resp.TokenType,
		Exp:       resp.Exp,
		Iat:       resp.Iat,
		Nbf:       resp.Nbf,
		Sub:       resp.Sub,
		Aud:       resp.Aud,
		Iss:       resp.Iss,
		Jti:       resp.Jti,
		UserID:    resp.UserId,
		TenantID:  resp.TenantId,
		IsSuper:   resp.IsSuper,
		ACR:       resp.Acr,
		AuthTime:  resp.AuthTime,
	}
	writeOAuthJSON(w, http.StatusOK, payload)
}

// RevokeHTTP 标准 RFC 7009 Token 吊销端点（兼容 form-urlencoded / JSON 与 HTTP Basic / Post 客户端凭据）。
func (s *OAuthService) RevokeHTTP(w http.ResponseWriter, r *http.Request) {
	req := &v1.RevokeRequest{}
	var formClientID, formClientSecret string
	if isFormURLEncoded(r) {
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求表单解析失败"))
			return
		}
		req.Token = r.FormValue("token")
		req.TokenTypeHint = r.FormValue("token_type_hint")
		formClientID = r.FormValue("client_id")
		formClientSecret = r.FormValue("client_secret")
	} else {
		var body struct {
			Token         string `json:"token"`
			TokenTypeHint string `json:"token_type_hint"`
			ClientID      string `json:"client_id"`
			ClientSecret  string `json:"client_secret"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !stderrors.Is(err, io.EOF) {
			writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求体 JSON 解析失败"))
			return
		}
		req.Token = body.Token
		req.TokenTypeHint = body.TokenTypeHint
		formClientID = body.ClientID
		formClientSecret = body.ClientSecret
	}
	injectBasicAuthIfAbsent(r, formClientID, formClientSecret)

	if _, err := s.authUsecase.RevokeFromProto(r.Context(), req); err != nil {
		writeOAuthError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
