package server

import (
	"context"
	"log/slog"
	stdhttp "net/http"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/app/polaris/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	tenantConf *conf.Tenant,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
	tenantResolver pkgMiddleware.TenantResolver,
	logger *slog.Logger,
	account *service.AccountService,
	auth *service.AuthService,
	webauthn *service.WebAuthNService,
	role *service.RoleService,
	group *service.GroupService,
	configuration *service.ConfigurationService,
	oauthClient *service.OAuthClientService,
	oauthService *service.OAuthService,
	oidcService *service.OIDCService,
	apikey *service.APIKeyService,

	captcha *service.CaptchaService,
	tenant *service.TenantService,
	permission *service.PermissionService,
	audit *service.AuditService,
	asset *service.AssetService,
	certificate *service.CertificateService,
	invitation *service.InvitationService,
	attributeSchema *service.AttributeSchemaService,
	webhook *service.WebhookService,
	saml *service.SamlService,
	domain *service.DomainService,
	directorySync *service.DirectorySyncService,
	authHook *service.AuthHookService,
) (*http.Server, error) {
	pkgEncoding.RegisterProtoJSONCodec()

	// 创建 IP 验证器（用于从受信任代理获取真实客户端 IP）
	ipValidator := pkgMiddleware.NewDefaultIPValidator()

	var opts = []http.ServerOption{
		http.Filter(
			// OTel 链路追踪（自动生成 Span）
			pkgMiddleware.TracingFilter("core"),
			ipValidator.Middleware,
			// HTTP 访问日志（记录 method/url/ip/status/耗时，标记 log_type=access_log）
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			sessionActivityMiddleware(auth),
			authzMiddleware.Server(authzService, authzPolicy),
			pkgMiddleware.TenantMiddleware(tenantResolver, tenantConf.DefaultTenantSlug),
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

	// 资产上传与公共读取（multipart 上传与二进制输出不经过 Proto JSON 编解码，但仍复用统一认证授权链）。
	manual := srv.Route("/")
	manual.Handle(stdhttp.MethodPost, "/v1/assets/upload", middlewareAwareHTTPHandler("/polaris.v1.AssetService/Upload", asset.UploadAssetHTTP))
	manual.Handle(stdhttp.MethodGet, "/v1/assets/{key:.+}", middlewareAwareHTTPHandler("/polaris.v1.AssetService/Serve", asset.ServeAssetHTTP))
	manual.Handle(stdhttp.MethodHead, "/v1/assets/{key:.+}", middlewareAwareHTTPHandler("/polaris.v1.AssetService/Serve", asset.ServeAssetHTTP))

	// 标准 OAuth 2.0 / OIDC HTTP 协议端点（先于自动生成的 JSON 路由注册，处理浏览器 302、IdP Cookie 与 form-urlencoded）。
	manual.Handle(stdhttp.MethodGet, "/oauth/authorize", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/Authorize", oauthService.AuthorizeHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/token", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/Token", oauthService.TokenHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/par", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/PAR", oauthService.PARHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/device_authorization", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/DeviceAuthorization", oauthService.DeviceAuthorizationHTTP))
	manual.Handle(stdhttp.MethodPost, "/v1/oauth/device/approve", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/DeviceApprove", oauthService.DeviceApproveHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/introspect", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/Introspect", oauthService.IntrospectHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/revoke", middlewareAwareHTTPHandler("/polaris.v1.OAuthService/Revoke", oauthService.RevokeHTTP))
	manual.Handle(stdhttp.MethodGet, "/oauth/logout", middlewareAwareHTTPHandler("/polaris.v1.OIDCService/EndSession", oidcService.EndSessionHTTP))
	manual.Handle(stdhttp.MethodPost, "/oauth/logout", middlewareAwareHTTPHandler("/polaris.v1.OIDCService/EndSession", oidcService.EndSessionHTTP))

	// SAML 2.0 (IdP + SP) 与 SCIM 2.0 标准协议端点
	manual.Handle(stdhttp.MethodGet, "/saml/metadata", middlewareAwareHTTPHandler("/polaris.v1.SamlService/GetSamlIdpMetadata", saml.MetadataHTTP))
	manual.Handle(stdhttp.MethodGet, "/saml/sso", middlewareAwareHTTPHandler("/polaris.v1.SamlService/SSO", saml.SSOHTTP))
	manual.Handle(stdhttp.MethodPost, "/saml/sso", middlewareAwareHTTPHandler("/polaris.v1.SamlService/SSO", saml.SSOHTTP))
	manual.Handle(stdhttp.MethodGet, "/saml/sp/{provider}/metadata", middlewareAwareHTTPHandler("/polaris.v1.SamlService/SpMetadata", saml.SpMetadataHTTP))
	manual.Handle(stdhttp.MethodGet, "/scim/v2/ServiceProviderConfig", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimConfig", directorySync.ScimServiceProviderConfigHTTP))
	manual.Handle(stdhttp.MethodGet, "/scim/v2/Users", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUsers", directorySync.ScimUsersHTTP))
	manual.Handle(stdhttp.MethodPost, "/scim/v2/Users", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUsers", directorySync.ScimUsersHTTP))
	manual.Handle(stdhttp.MethodGet, "/scim/v2/Users/{id}", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUserByID", directorySync.ScimUserByIDHTTP))
	manual.Handle(stdhttp.MethodPatch, "/scim/v2/Users/{id}", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUserByID", directorySync.ScimUserByIDHTTP))
	manual.Handle(stdhttp.MethodPut, "/scim/v2/Users/{id}", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUserByID", directorySync.ScimUserByIDHTTP))
	manual.Handle(stdhttp.MethodDelete, "/scim/v2/Users/{id}", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimUserByID", directorySync.ScimUserByIDHTTP))
	manual.Handle(stdhttp.MethodGet, "/scim/v2/Groups", middlewareAwareHTTPHandler("/polaris.v1.DirectorySyncService/ScimGroups", directorySync.ScimGroupsHTTP))

	// 注册 gRPC-HTTP 服务
	v1.RegisterAccountServiceHTTPServer(srv, account)
	v1.RegisterAuthServiceHTTPServer(srv, auth)
	v1.RegisterWebAuthNServiceHTTPServer(srv, webauthn)
	v1.RegisterRoleServiceHTTPServer(srv, role)
	v1.RegisterGroupServiceHTTPServer(srv, group)
	v1.RegisterConfigurationServiceHTTPServer(srv, configuration)
	v1.RegisterOAuthClientServiceHTTPServer(srv, oauthClient)
	v1.RegisterOAuthServiceHTTPServer(srv, oauthService)
	v1.RegisterAPIKeyServiceHTTPServer(srv, apikey)
	v1.RegisterCaptchaServiceHTTPServer(srv, captcha)
	v1.RegisterTenantServiceHTTPServer(srv, tenant)
	v1.RegisterPermissionServiceHTTPServer(srv, permission)
	v1.RegisterOIDCServiceHTTPServer(srv, oidcService)
	v1.RegisterAuditServiceHTTPServer(srv, audit)
	v1.RegisterCertificateServiceHTTPServer(srv, certificate)
	v1.RegisterInvitationServiceHTTPServer(srv, invitation)
	v1.RegisterAttributeSchemaServiceHTTPServer(srv, attributeSchema)
	v1.RegisterWebhookServiceHTTPServer(srv, webhook)
	v1.RegisterSamlServiceHTTPServer(srv, saml)
	v1.RegisterDomainServiceHTTPServer(srv, domain)
	v1.RegisterDirectorySyncServiceHTTPServer(srv, directorySync)
	v1.RegisterAuthHookServiceHTTPServer(srv, authHook)

	return srv, nil
}

// sessionActivityMiddleware 按节流窗口刷新已认证请求的会话最后活跃时间。
func sessionActivityMiddleware(auth *service.AuthService) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			if auth != nil {
				auth.TouchCurrentSession(ctx)
			}
			return handler(ctx, req)
		}
	}
}

// middlewareAwareHTTPHandler 确保原生 HTTP 资产路由与自动生成端点共用同一套可信身份和权限中间件。
func middlewareAwareHTTPHandler(operation string, handler stdhttp.HandlerFunc) http.HandlerFunc {
	return func(ctx http.Context) error {
		http.SetOperation(ctx, operation)
		next := ctx.Middleware(func(runCtx context.Context, _ any) (any, error) {
			handler(ctx.Response(), ctx.Request().WithContext(runCtx))
			return nil, nil
		})
		_, err := next(ctx, nil)
		return err
	}
}
