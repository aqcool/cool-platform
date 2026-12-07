package server

import (
	"context"
	stdhttp "net/http"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/service"
	pkgAuthz "github.com/aqcool/cool-platform/pkg/authz"
	authzMiddleware "github.com/aqcool/cool-platform/pkg/authz/middleware"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgEncoding "github.com/aqcool/cool-platform/pkg/encoding"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	logger *slog.Logger,
	agentSvc *service.AgentService,
	workflowSvc *service.WorkflowService,
	knowledgeSvc *service.KnowledgeService,
	integrationSvc *service.IntegrationService,
	databaseSvc *service.DatabaseService,
	pluginSvc *service.PluginService,
	sessionSvc *service.SessionService,
	evaluationSvc *service.EvaluationService,
	promptTemplateSvc *service.PromptTemplateService,
	skillSvc *service.SkillService,
	favoriteSvc *service.FavoriteService,
	artifactSvc *service.ArtifactService,
	authzService pkgAuthz.Service,
	authzPolicy pkgAuthz.PolicyResolver,
) *http.Server {
	pkgEncoding.RegisterProtoJSONCodec()

	var opts = []http.ServerOption{
		http.Filter(
			// OTel 链路追踪（自动生成 Span）
			pkgMiddleware.TracingFilter("mindcore"),
			// HTTP 访问日志（记录 method/url/ip/status/耗时，标记 log_type=access_log）
			pkgMiddleware.AccessLogFilter(pkgMiddleware.AccessLogConfig{Logger: logger}),
		),
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.TrustedIdentityMiddleware(), // 还原可信网关写入的身份
			authzMiddleware.Server(authzService, authzPolicy),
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

	manual := srv.Route("/")
	manual.Handle(stdhttp.MethodGet, "/v1/artifact/download", middlewareAwareHTTPHandler(v1.ArtifactService_DownloadArtifact_FullMethodName, artifactSvc.DownloadArtifactHTTP))
	manual.Handle(
		stdhttp.MethodPost,
		"/v1/knowledge/item/upload",
		middlewareAwareHTTPHandler(v1.KnowledgeService_UploadKnowledgeItem_FullMethodName, knowledgeSvc.UploadKnowledgeItemHTTP),
	)
	manual.Handle(
		stdhttp.MethodGet,
		"/v1/knowledge/object",
		middlewareAwareHTTPHandler("/mindcore.v1.KnowledgeService/DownloadKnowledgeObject", knowledgeSvc.DownloadKnowledgeObjectHTTP),
	)
	// 浏览器 OAuth 回调需要返回 302 重定向而非 JSON；必须在 RegisterPluginHTTPServer
	// 之前注册，以利用 gorilla/mux 先注册先匹配的规则覆盖自动生成的 JSON 路由。
	manual.Handle(
		stdhttp.MethodGet,
		"/v1/oauth/callback",
		middlewareAwareHTTPHandler(v1.OperationPluginOauthAuthorizationCode, pluginSvc.OAuthCallbackHTTP),
	)

	// Register only the current AI middle-platform asset and runtime handlers.
	// Session state is backed by trpc-agent-go; non-runtime APIs are intentionally absent.
	v1.RegisterAgentServiceHTTPServer(srv, agentSvc)
	v1.RegisterWorkflowServiceHTTPServer(srv, workflowSvc)
	v1.RegisterKnowledgeServiceHTTPServer(srv, knowledgeSvc)
	v1.RegisterIntegrationServiceHTTPServer(srv, integrationSvc)
	v1.RegisterDatabaseServiceHTTPServer(srv, databaseSvc)
	v1.RegisterPluginHTTPServer(srv, pluginSvc)
	v1.RegisterSessionServiceHTTPServer(srv, sessionSvc)
	v1.RegisterFavoriteServiceHTTPServer(srv, favoriteSvc)
	v1.RegisterArtifactServiceHTTPServer(srv, artifactSvc)
	if evaluationSvc != nil {
		v1.RegisterEvaluationServiceHTTPServer(srv, evaluationSvc)
	}
	if promptTemplateSvc != nil {
		v1.RegisterPromptTemplateServiceHTTPServer(srv, promptTemplateSvc)
	}
	if skillSvc != nil {
		v1.RegisterSkillServiceHTTPServer(srv, skillSvc)
	}

	return srv
}

// middlewareAwareHTTPHandler keeps the few native net/http endpoints inside the
// same trusted-identity and authorization chain as generated Kratos handlers.
func middlewareAwareHTTPHandler(operation string, handler stdhttp.HandlerFunc) http.HandlerFunc {
	return func(ctx http.Context) error {
		http.SetOperation(ctx, operation)
		next := ctx.Middleware(func(runCtx context.Context, _ interface{}) (interface{}, error) {
			handler(ctx.Response(), ctx.Request().WithContext(runCtx))
			return nil, nil
		})
		_, err := next(ctx, nil)
		return err
	}
}
