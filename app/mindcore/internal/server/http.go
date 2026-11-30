package server

import (
	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/service"
	"github.com/aqcool/cool-platform/pkg/config"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	kratosjson "github.com/go-kratos/kratos/v2/encoding/json"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *config.Server,
	logger log.Logger,
	appSvc *service.AppService,
	agentSvc *service.AgentService,
	shortcutSvc *service.ShortcutCommandService,
	workflowSvc *service.WorkflowService,
	knowledgeSvc *service.KnowledgeService,
	conversationSvc *service.ConversationService,
	folderSvc *service.FolderService,
	integrationSvc *service.IntegrationService,
	promptSvc *service.PromptService,
	databaseSvc *service.DatabaseService,
	pluginSvc *service.PluginService,
	memoryVariableSvc *service.MemoryVariableService,
	chatflowRoleSvc *service.ChatflowRoleService,
	playgroundSvc *service.PlaygroundService,
) *http.Server {
	compatHTTP := &CompatHTTPHandler{
		Agent:      agentSvc,
		App:        appSvc,
		Playground: playgroundSvc,
	}
	kratosjson.MarshalOptions.UseProtoNames = true

	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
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

	// Register custom handlers BEFORE proto-generated ones so they take priority.
	// Kratos gateway handlers are registered via Register*HTTPServer which internally
	// adds routes after any previously registered ones. By registering custom
	// handlers here first, they will be matched before the proto-generated routes.
	srv.HandleFunc("/v1/conversation/messages/stream", withHeaderAuth(conversationSvc.SendMessageSSE))
	srv.HandleFunc("/v1/knowledge/document/upload", withHeaderAuth(knowledgeSvc.UploadKnowledgeDocumentHTTP))
	srv.HandleFunc("/v1/workflow/chatflow-role", withHeaderAuth(chatflowRoleSvc.Handle))
	srv.HandleFunc("/v1/oauth/callback", pluginSvc.OAuthCallbackHTTP)
	RegisterCompatHTTPRoutes(srv, compatHTTP)

	// Register all proto-generated HTTP handlers.
	v1.RegisterAppServiceHTTPServer(srv, appSvc)
	v1.RegisterAgentServiceHTTPServer(srv, agentSvc)
	v1.RegisterShortcutCommandServiceHTTPServer(srv, shortcutSvc)
	v1.RegisterWorkflowServiceHTTPServer(srv, workflowSvc)
	v1.RegisterKnowledgeServiceHTTPServer(srv, knowledgeSvc)
	v1.RegisterConversationServiceHTTPServer(srv, conversationSvc)
	v1.RegisterFolderServiceHTTPServer(srv, folderSvc)
	v1.RegisterIntegrationServiceHTTPServer(srv, integrationSvc)
	v1.RegisterPromptHTTPServer(srv, promptSvc)
	v1.RegisterDatabaseServiceHTTPServer(srv, databaseSvc)
	v1.RegisterPluginHTTPServer(srv, pluginSvc)
	v1.RegisterMemoryVariableServiceHTTPServer(srv, memoryVariableSvc)
	v1.RegisterPlaygroundServiceHTTPServer(srv, playgroundSvc)

	return srv
}
