package service

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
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

// EndSessionHTTP 标准 OIDC RP-Initiated Logout HTTP 端点（支持 GET/POST、清除 IdP Cookie 并返回 302 重定向）。
func (s *OIDCService) EndSessionHTTP(w http.ResponseWriter, r *http.Request) {
	req := &biz.EndSessionRequest{}
	if r.Method == http.MethodPost {
		if isFormURLEncoded(r) {
			if err := r.ParseForm(); err != nil {
				writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求表单解析失败"))
				return
			}
			req.IDTokenHint = r.FormValue("id_token_hint")
			req.PostLogoutRedirectURI = r.FormValue("post_logout_redirect_uri")
			req.State = r.FormValue("state")
			req.ClientID = r.FormValue("client_id")
		} else {
			var body struct {
				IDTokenHint           string `json:"id_token_hint"`
				PostLogoutRedirectURI string `json:"post_logout_redirect_uri"`
				State                 string `json:"state"`
				ClientID              string `json:"client_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !stderrors.Is(err, io.EOF) {
				writeOAuthError(w, biz.NewOAuthError(biz.OAuthErrInvalidRequest, "请求体 JSON 解析失败"))
				return
			}
			req.IDTokenHint = body.IDTokenHint
			req.PostLogoutRedirectURI = body.PostLogoutRedirectURI
			req.State = body.State
			req.ClientID = body.ClientID
		}
	} else {
		q := r.URL.Query()
		req.IDTokenHint = q.Get("id_token_hint")
		req.PostLogoutRedirectURI = q.Get("post_logout_redirect_uri")
		req.State = q.Get("state")
		req.ClientID = q.Get("client_id")
	}

	if cookie, err := r.Cookie(biz.IdPSessionCookieName); err == nil {
		req.SessionCookieToken = cookie.Value
	}

	resp, err := s.uc.EndSession(r.Context(), req)
	if err != nil {
		writeOAuthError(w, err)
		return
	}

	if len(w.Header().Values("Set-Cookie")) == 0 {
		http.SetCookie(w, &http.Cookie{
			Name:     biz.IdPSessionCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
			Secure:   strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https"),
			SameSite: http.SameSiteLaxMode,
		})
	}

	w.Header().Set("Cache-Control", "no-store")
	if resp.RedirectURL != "" {
		http.Redirect(w, r, resp.RedirectURL, http.StatusFound)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"logged_out": resp.LoggedOut,
		"user_id":    resp.UserID,
	})
}
