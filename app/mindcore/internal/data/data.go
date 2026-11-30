package data

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entchunk "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/migrate"
	infraAgent "github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	infraDatabase "github.com/aqcool/cool-platform/app/mindcore/internal/infra/database"
	integrationimpl "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/impl"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
	infraPlugin "github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/google/wire"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewEntClient,
	NewRedisClient,
	NewAuthorizationService,
	NewAgentRepo,
	NewAgentRunRepo,
	NewWorkflowRepo,
	NewWorkflowRunRepo,
	NewKnowledgeRepo,
	NewKnowledgeParserService,
	NewKnowledgeRuntime,
	NewKnowledgeRetriever,
	NewKnowledgeIngestionProcessor,
	NewKnowledgeIngestionDispatcher,
	NewS3Uploader,
	NewArtifactService,
	NewArtifactRepo,
	NewFavoriteRepo,
	NewEngine,
	NewChunkSearcherAdapter,
	NewIntegrationRepo,
	NewDatabaseRepo,
	NewPluginRepo,
	NewPluginOAuthRepo,
	NewSessionRepo,
	NewEvaluationRepo,
	NewPromptTemplateRepo,
	NewSkillRepo,
	NewToolExecutionRecorder,
	NewAutonomousAgentRunner,
	infraAgent.NewMultiAgentGraphRunner,
	infraDatabase.NewConnectionTester,
	integrationimpl.NewRegistry,
	infraPlugin.NewToolExecutor,
	wire.Bind(new(knowledgebiz.KnowledgeRepo), new(*knowledgeRepo)),
	wire.Bind(new(knowledgebiz.KnowledgeCapabilityRepo), new(*integrationRepo)),
	wire.Bind(new(knowledgebiz.DocumentParser), new(*parser.Service)),
	wire.Bind(new(knowledgebiz.MediaPreparer), new(*parser.Service)),
	wire.Bind(new(workflowbiz.WorkflowRepo), new(*workflowRepo)),
	wire.Bind(new(workflowbiz.WorkflowRunRepo), new(*workflowRunRepo)),
	wire.Bind(new(biz.SessionRepo), new(*sessionRepo)),
	wire.Bind(new(workflowbiz.Engine), new(*workflow.Engine)),
	wire.Bind(new(integrationbiz.IntegrationRepo), new(*integrationRepo)),
	wire.Bind(new(pluginbiz.PluginToolCallRecorder), new(*toolExecutionRecorder)),
)

type Data struct {
	db            *ent.Client
	log           *slog.Logger
	encryptionKey []byte
}

func NewData(db *ent.Client, encryption *conf.Encryption, logger *slog.Logger) (*Data, func(), error) {
	l := logger.With("module", "data/mindcore")

	workerID := int64(1)
	if id := os.Getenv("IDGEN_WORKER_ID"); id != "" {
		workerID, _ = strconv.ParseInt(id, 10, 64)
	}
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(uint16(workerID)))

	var encryptionKey []byte
	if encryption == nil || encryption.SecretKey == "" {
		return nil, nil, integrationbiz.ErrSecretEncryptionRequired
	}
	encryptionKey = []byte(encryption.SecretKey)
	if len(encryptionKey) != 32 {
		return nil, nil, fmt.Errorf("%w: got %d bytes", integrationbiz.ErrSecretEncryptionRequired, len(encryptionKey))
	}
	l.Info("encryption key initialized successfully")

	cleanup := func() {
		l.Info("closing the data resources")
		unregisterPGSearchCapabilities(db)
		if err := db.Close(); err != nil {
			l.Error(fmt.Sprintf("failed to close ent client: %v", err))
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

func NewEntClient(c *conf.Data, logger *slog.Logger) (*ent.Client, error) {
	l := logger.With("module", "data/ent")

	drv, err := sql.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		l.Error(fmt.Sprintf("failed opening connection to database: %v", err))
		return nil, err
	}
	client := ent.NewClient(ent.Driver(drv))

	if err := dropIncompatibleKnowledgeTables(context.Background(), c.Database.Driver, c.Database.Source); err != nil {
		l.Error(fmt.Sprintf("failed dropping incompatible knowledge tables: %v", err))
		return nil, err
	}

	// 关闭 DropColumn/DropIndex 以保留由 ensureKnowledgePGSearchCapabilities 管理的
	// pgvector embedding_vec 列、HNSW 局部表达式索引及 chunk.content pg_trgm GIN 索引。
	if err := client.Schema.Create(context.Background(),
		migrate.WithDropColumn(false),
		migrate.WithDropIndex(false),
	); err != nil {
		l.Error(fmt.Sprintf("failed creating schema resources: %v", err))
		return nil, err
	}

	caps := ensureKnowledgePGSearchCapabilities(context.Background(), c.Database.Driver, drv.DB(), l)
	registerPGSearchCapabilities(client, caps)
	backfilled, err := backfillChunkTimelineProjections(context.Background(), client)
	if err != nil {
		l.Error(fmt.Sprintf("failed backfilling chunk timelines: %v", err))
		return nil, err
	}
	if backfilled > 0 {
		l.Info("chunk timeline projections backfilled", "count", backfilled)
	}
	if err := dropObsoleteRuntimeTables(context.Background(), c.Database.Driver, c.Database.Source); err != nil {
		l.Error(fmt.Sprintf("failed dropping obsolete runtime tables: %v", err))
		return nil, err
	}
	if err := cleanIncompatibleWorkflowData(context.Background(), c.Database.Driver, c.Database.Source); err != nil {
		l.Error(fmt.Sprintf("failed cleaning incompatible workflow data: %v", err))
		return nil, err
	}

	registerTenantGuard(client)

	return client, nil
}

func backfillChunkTimelineProjections(ctx context.Context, client *ent.Client) (int, error) {
	const batchSize = 500
	var afterID int64
	updated := 0
	for {
		items, err := client.Chunk.Query().Where(
			entchunk.IDGT(afterID),
			entchunk.KindIn(entchunk.KindAudioSegment, entchunk.KindVideoScene, entchunk.KindKeyframe),
			entchunk.Or(entchunk.TimelineStartMsIsNil(), entchunk.TimelineEndMsIsNil()),
		).Order(ent.Asc(entchunk.FieldID)).Limit(batchSize).All(ctx)
		if err != nil {
			return updated, err
		}
		if len(items) == 0 {
			return updated, nil
		}
		tx, err := client.Tx(ctx)
		if err != nil {
			return updated, err
		}
		batchUpdated := 0
		for _, item := range items {
			afterID = item.ID
			startMS, endMS, ok := chunkTimeline(item.Locator)
			if !ok {
				continue
			}
			if _, err := tx.Chunk.UpdateOneID(item.ID).
				SetTimelineStartMs(startMS).SetTimelineEndMs(endMS).Save(ctx); err != nil {
				_ = tx.Rollback()
				return updated, err
			}
			batchUpdated++
		}
		if err := tx.Commit(); err != nil {
			return updated, err
		}
		updated += batchUpdated
		if len(items) < batchSize {
			return updated, nil
		}
	}
}

func dropObsoleteRuntimeTables(ctx context.Context, driverName, source string) error {
	if driverName == "" || source == "" {
		return nil
	}
	db, err := stdsql.Open(driverName, source)
	if err != nil {
		return err
	}
	defer db.Close()
	statements := obsoleteRuntimeDropStatements(driverName)
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// dropIncompatibleKnowledgeTables performs a hard cut from the removed
// knowledge schema. Old knowledge rows are intentionally not migrated.
func dropIncompatibleKnowledgeTables(ctx context.Context, driverName, source string) error {
	if driverName != "postgres" || source == "" {
		return nil
	}
	db, err := stdsql.Open(driverName, source)
	if err != nil {
		return err
	}
	defer db.Close()

	var incompatible bool
	if err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns
			WHERE table_schema = current_schema()
			  AND (
				(table_name = 'knowledge' AND column_name IN ('format_type', 'embedding_model', 'summary_model', 'extra_config'))
				OR (table_name = 'chunk' AND column_name IN ('document_id', 'metadata_json', 'embedding_status'))
			  )
		)`).Scan(&incompatible); err != nil {
		return err
	}
	if !incompatible {
		return nil
	}
	for _, statement := range incompatibleKnowledgeDropStatements() {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func incompatibleKnowledgeDropStatements() []string {
	return []string{
		`DROP TABLE IF EXISTS "agent_knowledge" CASCADE`,
		`DROP TABLE IF EXISTS "knowledge_document_review" CASCADE`,
		`DROP TABLE IF EXISTS "knowledge_document" CASCADE`,
		`DROP TABLE IF EXISTS "knowledge_item" CASCADE`,
		`DROP TABLE IF EXISTS "chunk" CASCADE`,
		`DROP TABLE IF EXISTS "knowledge" CASCADE`,
	}
}

func obsoleteRuntimeDropStatements(dialect string) []string {
	switch dialect {
	case "postgres":
		return []string{
			`DROP TABLE IF EXISTS "message" CASCADE`,
			`DROP TABLE IF EXISTS "conversation" CASCADE`,
			`DROP TABLE IF EXISTS "memory_variables" CASCADE`,
			`DROP TABLE IF EXISTS "prompts" CASCADE`,
			`DROP TABLE IF EXISTS "variable_schema" CASCADE`,
			`DROP TABLE IF EXISTS "agent_knowledge" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_document_review" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_document" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_segment" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_chunk" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_task" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_retrieval_config" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_entity" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_relation" CASCADE`,
			`DROP TABLE IF EXISTS "knowledge_index" CASCADE`,
		}
	default:
		return []string{
			"DROP TABLE IF EXISTS `message`",
			"DROP TABLE IF EXISTS `conversation`",
			"DROP TABLE IF EXISTS `memory_variables`",
			"DROP TABLE IF EXISTS `prompts`",
			"DROP TABLE IF EXISTS `variable_schema`",
			"DROP TABLE IF EXISTS `agent_knowledge`",
			"DROP TABLE IF EXISTS `knowledge_document_review`",
			"DROP TABLE IF EXISTS `knowledge_document`",
			"DROP TABLE IF EXISTS `knowledge_segment`",
			"DROP TABLE IF EXISTS `knowledge_chunk`",
			"DROP TABLE IF EXISTS `knowledge_task`",
			"DROP TABLE IF EXISTS `knowledge_retrieval_config`",
			"DROP TABLE IF EXISTS `knowledge_entity`",
			"DROP TABLE IF EXISTS `knowledge_relation`",
			"DROP TABLE IF EXISTS `knowledge_index`",
		}
	}
}

// cleanIncompatibleWorkflowData removes workflow rows that do not use the current
// Component Definition shape, together with their dependent runtime data.
func cleanIncompatibleWorkflowData(ctx context.Context, driverName, source string) error {
	if driverName != "postgres" || source == "" {
		return nil
	}
	db, err := stdsql.Open(driverName, source)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	statements := []string{
		`CREATE TEMP TABLE mindcore_incompatible_workflows ON COMMIT DROP AS
			 SELECT id FROM workflow
			 WHERE canvas = ''
			    OR canvas IS NULL
			    OR canvas !~ '"nodes"[[:space:]]*:'
			    OR canvas !~ '"component"[[:space:]]*:'
			    OR canvas !~ '"template"[[:space:]]*:'
			    OR canvas ~ '"version"[[:space:]]*:'`,
		`CREATE TEMP TABLE mindcore_incompatible_executions ON COMMIT DROP AS
			 SELECT id FROM workflow_execution
			 WHERE workflow_id IN (SELECT id FROM mindcore_incompatible_workflows)
		    OR runtime_engine <> 'trpc_graph'`,
		`DELETE FROM workflow_checkpoint WHERE execution_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM workflow_run_event WHERE run_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM node_execution WHERE execute_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM tool_execution WHERE execution_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM database_query_log WHERE execution_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM agent_run WHERE workflow_execution_id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM workflow_execution WHERE id IN (SELECT id FROM mindcore_incompatible_executions)`,
		`DELETE FROM workflow_reference
		 WHERE (referring_biz_type = 1 AND referring_id IN (SELECT id FROM mindcore_incompatible_workflows))
		    OR (refer_type = 1 AND referred_id IN (SELECT id FROM mindcore_incompatible_workflows))`,
		`DELETE FROM agent_workflow WHERE workflow_id IN (SELECT id FROM mindcore_incompatible_workflows)`,
		`DELETE FROM workflow WHERE id IN (SELECT id FROM mindcore_incompatible_workflows)`,
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}
