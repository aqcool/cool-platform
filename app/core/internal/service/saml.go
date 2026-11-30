package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/pkg/auth"
	pkgsaml "github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// SAMLService SAML RPC 服务
type SAMLService struct {
	v1.UnimplementedSAMLServiceServer

	binding *biz.SAMLBindingUsecase
}

// NewSAMLService 创建 SAML 服务
func NewSAMLService(binding *biz.SAMLBindingUsecase) *SAMLService {
	return &SAMLService{binding: binding}
}

// ==================== Binding 管理 ====================

// GetUserBindings 获取用户 SAML 绑定
func (s *SAMLService) GetUserBindings(ctx context.Context, req *v1.GetUserBindingsRequest) (*v1.GetUserBindingsResponse, error) {
	return s.binding.GetUserBindingsWithAuth(ctx, req)
}

// DeleteBinding 删除 SAML 绑定
func (s *SAMLService) DeleteBinding(ctx context.Context, req *v1.DeleteBindingRequest) (*emptypb.Empty, error) {
	return s.binding.DeleteBindingWithAuth(ctx, req)
}

// ListBindings 列出 SAML 绑定
func (s *SAMLService) ListBindings(ctx context.Context, req *v1.ListBindingsRequest) (*v1.ListSAMLBindingsResponse, error) {
	return s.binding.ListBindingsWithAuth(ctx, req)
}

// ==================== SAMLHandler 协议端点 ====================

// SAMLHandler SAML 协议端点处理器
type SAMLHandler struct {
	authUsecase     *biz.SAMLAuthUsecase
	providerUsecase *biz.SAMLProviderUsecase
	samlService     *pkgsaml.SAMLService
	jwtManager      *auth.JWTManager
	log             *log.Helper
}

// NewSAMLHandler 创建 SAML Handler
func NewSAMLHandler(
	authUsecase *biz.SAMLAuthUsecase,
	providerUsecase *biz.SAMLProviderUsecase,
	samlService *pkgsaml.SAMLService,
	jwtManager *auth.JWTManager,
	logger log.Logger,
) *SAMLHandler {
	return &SAMLHandler{
		authUsecase:     authUsecase,
		providerUsecase: providerUsecase,
		samlService:     samlService,
		jwtManager:      jwtManager,
		log:             log.NewHelper(logger),
	}
}

// MetadataHandler 返回 SAML 元数据
func (h *SAMLHandler) MetadataHandler(ctx kratoshttp.Context) error {
	w := ctx.Response()
	if h.samlService == nil || h.samlService.GetProvider() == nil {
		writeSAMLJSON(w, 503, map[string]string{"message": "SAML service not configured"})
		return nil
	}
	metadata, err := h.samlService.GetProvider().GenerateMetadata()
	if err != nil {
		writeSAMLJSON(w, 500, map[string]string{"message": err.Error()})
		return nil
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml; charset=utf-8")
	w.WriteHeader(200)
	_, _ = w.Write([]byte(metadata))
	return nil
}

// SSOHandler 处理 SSO 登录请求
func (h *SAMLHandler) SSOHandler(ctx kratoshttp.Context) error {
	w := ctx.Response()
	r := ctx.Request()
	providerID, _ := strconv.ParseInt(r.URL.Query().Get("provider_id"), 10, 64)
	redirectURL, err := h.authUsecase.InitiateSSO(r.Context(), providerID, r.URL.Query().Get("relay_state"))
	if err != nil {
		writeSAMLJSON(w, 412, map[string]string{"message": err.Error()})
		return nil
	}
	http.Redirect(w, r, redirectURL, 302)
	return nil
}

// ACSHandler 处理 Assertion Consumer Service 响应
func (h *SAMLHandler) ACSHandler(ctx kratoshttp.Context) error {
	w := ctx.Response()
	r := ctx.Request()
	if err := r.ParseForm(); err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	rawResponse, err := decodeSAMLMessage(r.FormValue("SAMLResponse"))
	if err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	response, err := pkgsaml.ParseResponseFromPOST(rawResponse)
	if err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	// tenant_id 从 URL 参数获取，为 0 时使用 Provider 配置的 tenant_id
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	authInfo, err := h.authUsecase.HandleACS(r.Context(), response, tenantID)
	if err != nil {
		writeSAMLJSON(w, 401, map[string]string{"message": err.Error()})
		return nil
	}
	accessLevel := authInfo.Access
	if accessLevel == "" {
		accessLevel = auth.AccessUser
	}
	tokenPair, err := h.jwtManager.GenerateTokenPair(authInfo.UserID, authInfo.TenantID, accessLevel)
	if err != nil {
		writeSAMLJSON(w, 500, map[string]string{"message": err.Error()})
		return nil
	}
	writeSAMLJSON(w, 200, map[string]any{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"token_type":    "Bearer",
		"expires_in":    int64(h.jwtManager.GetAccessExpireDuration().Seconds()),
		"relay_state":   r.FormValue("RelayState"),
	})
	return nil
}

// SLOHandler 处理 Single Logout 请求
func (h *SAMLHandler) SLOHandler(ctx kratoshttp.Context) error {
	w := ctx.Response()
	r := ctx.Request()
	redirectURL, err := h.authUsecase.InitiateSLO(r.Context(), r.URL.Query().Get("session_id"), r.URL.Query().Get("relay_state"))
	if err != nil {
		writeSAMLJSON(w, 412, map[string]string{"message": err.Error()})
		return nil
	}
	http.Redirect(w, r, redirectURL, 302)
	return nil
}

// SLSHandler 处理 Single Logout Service 响应
func (h *SAMLHandler) SLSHandler(ctx kratoshttp.Context) error {
	w := ctx.Response()
	r := ctx.Request()
	if err := r.ParseForm(); err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	if encodedRequest := r.FormValue("SAMLRequest"); encodedRequest != "" {
		rawRequest, err := decodeSAMLMessage(encodedRequest)
		if err != nil {
			writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
			return nil
		}
		logoutRequest, err := pkgsaml.ParseLogoutRequestFromPOST(rawRequest)
		if err != nil {
			writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
			return nil
		}
		if err := h.authUsecase.HandleSLO(r.Context(), logoutRequest); err != nil {
			writeSAMLJSON(w, 401, map[string]string{"message": err.Error()})
			return nil
		}
		writeSAMLJSON(w, 200, map[string]string{"message": "ok"})
		return nil
	}
	rawResponse, err := decodeSAMLMessage(r.FormValue("SAMLResponse"))
	if err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	logoutResponse, err := pkgsaml.ParseLogoutResponseFromPOST(rawResponse)
	if err != nil {
		writeSAMLJSON(w, 400, map[string]string{"message": err.Error()})
		return nil
	}
	if err := h.samlService.ProcessSLOResponse(r.Context(), logoutResponse); err != nil {
		writeSAMLJSON(w, 401, map[string]string{"message": err.Error()})
		return nil
	}
	writeSAMLJSON(w, 200, map[string]string{"message": "ok"})
	return nil
}

func decodeSAMLMessage(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeSAMLJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
