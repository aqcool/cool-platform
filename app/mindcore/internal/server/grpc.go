package server

import (
	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/pkg/config"
	"github.com/aqcool/cool-platform/app/mindcore/internal/service"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(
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
) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			pkgMiddleware.HeaderAuthMiddleware(), // 从 Header 读取用户信息（由 Gateway 注入）
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout.Duration > 0 {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.Duration))
	}
	srv := grpc.NewServer(opts...)

	v1.RegisterAppServiceServer(srv, appSvc)
	v1.RegisterAgentServiceServer(srv, agentSvc)
	v1.RegisterShortcutCommandServiceServer(srv, shortcutSvc)
	v1.RegisterWorkflowServiceServer(srv, workflowSvc)
	v1.RegisterKnowledgeServiceServer(srv, knowledgeSvc)
	v1.RegisterConversationServiceServer(srv, conversationSvc)
	v1.RegisterFolderServiceServer(srv, folderSvc)
	v1.RegisterIntegrationServiceServer(srv, integrationSvc)
	v1.RegisterPromptServer(srv, promptSvc)
	v1.RegisterDatabaseServiceServer(srv, databaseSvc)
	v1.RegisterPluginServer(srv, pluginSvc)

	return srv
}
