package server

import (
	"encoding/json"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/service"
	pkgapikey "github.com/aqcool/cool-platform/app/core/internal/infra/apikey"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/pkg/config"
	kratosjson "github.com/go-kratos/kratos/v2/encoding/json"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	tenantConf *conf.Tenant,
	authzClient *authz.Client,
	tenantResolver pkgMiddleware.TenantResolver,
	apikeyValidator *pkgapikey.Validator,
	apikeyLoader pkgapikey.APIKeyLoader,
	logger log.Logger,
	account *service.AccountService,
	auth *service.AuthService,
	role *service.RoleService,
	menu *service.MenuService,
	dept *service.DeptService,
	post *service.PostService,
	configuration *service.ConfigurationService,
	oauthClient *service.OAuthClientService,
	oauthService *service.OAuthService,
	oidcService *service.OIDCService,
	apikey *service.APIKeyService,
	samlHandler *service.SAMLHandler,
	samlSvc *service.SAMLService,
	dict *service.DictService,
	captcha *service.CaptchaService,
	tenant *service.TenantService,
	blacklist *service.BlacklistService,
	permission *service.PermissionService,
	observability *service.ObservabilityService,
	mfaPolicy *service.MfaPolicyService,
	authAction *service.AuthActionService,
) (*http.Server, error) {
	kratosjson.MarshalOptions.UseProtoNames = true

	// 创建 IP 验证器（用于从受信任代理获取真实客户端 IP）
	ipValidator := pkgMiddleware.NewDefaultIPValidator()

	var opts = []http.ServerOption{
		http.Filter(
			authz.Middleware(authzClient),
			ipValidator.Middleware,
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TenantMiddleware(tenantResolver, tenantConf.DefaultTenantSlug),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
			utils.Middleware(),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout.Duration > 0 {
		opts = append(opts, http.Timeout(c.Http.Timeout.Duration))
	}
	srv := http.NewServer(opts...)

	// 注册 gRPC-HTTP 服务
	v1.RegisterAccountServiceHTTPServer(srv, account)
	v1.RegisterAuthServiceHTTPServer(srv, auth)
	v1.RegisterRoleServiceHTTPServer(srv, role)
	v1.RegisterMenuServiceHTTPServer(srv, menu)
	v1.RegisterDeptServiceHTTPServer(srv, dept)
	v1.RegisterPostServiceHTTPServer(srv, post)
	v1.RegisterConfigurationServiceHTTPServer(srv, configuration)
	v1.RegisterOAuthClientServiceHTTPServer(srv, oauthClient)
	v1.RegisterOAuthServiceHTTPServer(srv, oauthService)
	v1.RegisterAPIKeyServiceHTTPServer(srv, apikey)
	v1.RegisterDictServiceHTTPServer(srv, dict)
	v1.RegisterCaptchaServiceHTTPServer(srv, captcha)
	v1.RegisterTenantServiceHTTPServer(srv, tenant)
	v1.RegisterBlacklistServiceHTTPServer(srv, blacklist)
	v1.RegisterPermissionServiceHTTPServer(srv, permission)
	v1.RegisterMfaPolicyServiceHTTPServer(srv, mfaPolicy)
	v1.RegisterAuthActionServiceHTTPServer(srv, authAction)
	srv.Route("/v1/public/configuration").GET("/login", configuration.PublicLoginConfigHandler)

	// 注册可观测性路由
	audit := srv.Route("/v1/audit-log")
	audit.GET("/list", observability.LogListHandler("audit"))
	audit.GET("/detail", observability.LogDetailHandler("audit"))
	audit.GET("/export", observability.LogExportHandler("audit"))

	login := srv.Route("/v1/login-log")
	login.GET("/list", observability.LogListHandler("login"))
	login.GET("/export", observability.LogExportHandler("login"))

	serve := srv.Route("/v1/serve-log")
	serve.GET("/list", observability.LogListHandler("serve"))
	serve.GET("/detail", observability.LogDetailHandler("serve"))
	serve.GET("/export", observability.LogExportHandler("serve"))

	srv.Route("/v1/console").GET("/stat", observability.ConsoleStatHandler())

	// OAuth Client 别名路由（兼容前端）
	srv.Route("/v1/oauth-client").POST("/create", func(ctx http.Context) error {
		var req v1.CreateOAuthClientRequest
		if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
			writeJSON(ctx.Response(), 400, map[string]string{"message": err.Error()})
			return nil
		}
		resp, err := oauthClient.CreateOAuthClient(ctx.Request().Context(), &req)
		if err != nil {
			writeJSON(ctx.Response(), 500, map[string]string{"message": err.Error()})
			return nil
		}
		writeJSON(ctx.Response(), 200, resp)
		return nil
	})

	// 注册 OIDC 端点（使用数据库密钥）
	srv.Route("/.well-known").GET("/openid-configuration", oidcService.DiscoveryHandler)
	srv.Route("/.well-known").GET("/jwks.json", oidcService.JWKSHandler)
	srv.Route("/oauth").GET("/jwks", oidcService.JWKSHandler)
	srv.Route("/oauth").GET("/userinfo", oidcService.UserInfoHandler)
	srv.Route("/oauth").GET("/logout", oidcService.EndSessionHandler) // RP-Initiated Logout
	srv.Route("/oauth").POST("/device_authorization", oidcService.DeviceAuthorizationHandler) // RFC 8628

	// 注册 SAML HTTP 端点
	if samlHandler != nil {
		srv.Route("/saml").GET("/metadata", samlHandler.MetadataHandler)
		srv.Route("/saml").GET("/sso", samlHandler.SSOHandler)
		srv.Route("/saml").POST("/acs", samlHandler.ACSHandler)
		srv.Route("/saml").GET("/slo", samlHandler.SLOHandler)
		srv.Route("/saml").POST("/sls", samlHandler.SLSHandler)
	}

	// 注册 SAML RPC 服务
	if samlSvc != nil {
		v1.RegisterSAMLServiceHTTPServer(srv, samlSvc)
	}

	_ = apikeyValidator // API Key 验证器
	_ = apikeyLoader    // API Key 加载器

	return srv, nil
}

// writeJSON 辅助函数
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
