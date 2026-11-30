package data

import (
	"context"
	"os"
	"strconv"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/migrate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"

	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"

	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewEntClient,
	NewAppRepo,
	NewAppReleaseRecordRepo,
	NewAppConversationTemplateRepo,
	NewAgentRepo,
	NewAgentVersionRepo,
	NewAgentPublishRepo,
	NewAgentToolPublishRepo,
	NewShortcutCommandRepo,
	NewAgentDatabasePublishRepo,
	NewAgentPublishInfoRepo,
	NewConnectorCatalogRepo,
	NewWorkflowRepo,
	NewWorkflowRunRepo,
	NewKnowledgeRepo,
	NewS3Uploader,
	NewConversationRepo,
	NewMessageRepo,
	NewEngine,
	NewParserAdapter,
	NewChunkSearcherAdapter,
	NewIntegrationRepo,
	NewPromptRepo,
	NewDatabaseRepo,
	NewPluginRepo,
	NewPluginOAuthRepo,
	NewVariableInstanceRepo,
	NewVariablesMetaRepo,
	NewFolderRepo,
	NewMemoryProvider,
	NewChatflowRoleRepo,
	wire.Bind(new(biz.WorkflowRepo), new(*workflowRepo)),
	wire.Bind(new(biz.WorkflowRunRepo), new(*workflowRunRepo)),
	wire.Bind(new(biz.ConversationRepo), new(*conversationRepo)),
	wire.Bind(new(biz.MessageRepo), new(*messageRepo)),
	wire.Bind(new(biz.Engine), new(*workflow.Engine)),
	wire.Bind(new(biz.DocumentParser), new(*parserAdapter)),
	wire.Bind(new(biz.IntegrationRepo), new(*integrationRepo)),
)

type Data struct {
	db            *ent.Client
	log           *log.Helper
	encryptionKey []byte
}

func NewData(db *ent.Client, encryption *conf.Encryption, logger log.Logger) (*Data, func(), error) {
	l := log.NewHelper(log.With(logger, "module", "data/mindcore"))

	workerID := int64(1)
	if id := os.Getenv("IDGEN_WORKER_ID"); id != "" {
		workerID, _ = strconv.ParseInt(id, 10, 64)
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerID)))

	var encryptionKey []byte
	if encryption != nil && encryption.SecretKey != "" {
		encryptionKey = []byte(encryption.SecretKey)
		if len(encryptionKey) != 32 {
			l.Warnf("encryption key length is %d, expected 32, encryption will be disabled", len(encryptionKey))
			encryptionKey = nil
		} else {
			l.Info("encryption key initialized successfully")
		}
	} else {
		l.Warn("encryption key not configured, secret fields will not be encrypted")
	}

	cleanup := func() {
		l.Info("closing the data resources")
		if err := db.Close(); err != nil {
			l.Errorf("failed to close ent client: %v", err)
		}
	}

	return &Data{
		db:            db,
		log:           l,
		encryptionKey: encryptionKey,
	}, cleanup, nil
}

// TenantIDFromCtx extracts tenant_id from context.
func TenantIDFromCtx(ctx context.Context) int64 {
	return pkgmiddleware.GetTenantIDFromContext(ctx)
}

func NewEntClient(c *conf.Data, logger log.Logger) (*ent.Client, error) {
	l := log.NewHelper(log.With(logger, "module", "data/ent"))

	client, err := ent.Open(
		c.Database.Driver,
		c.Database.Source,
	)
	if err != nil {
		l.Errorf("failed opening connection to database: %v", err)
		return nil, err
	}

	if err := client.Schema.Create(context.Background(),
		migrate.WithDropColumn(true),
		migrate.WithDropIndex(true),
	); err != nil {
		l.Errorf("failed creating schema resources: %v", err)
		return nil, err
	}

	return client, nil
}
