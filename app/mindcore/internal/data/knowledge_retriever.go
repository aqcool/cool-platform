package data

import (
	"context"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"log/slog"
	"os"
	"strings"
	"time"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
)

const (
	knowledgeVectorBackendEnv      = "KNOWLEDGE_VECTOR_BACKEND"
	knowledgeVectorBackendPostgres = "postgres"
	knowledgeVectorBackendQdrant   = "qdrant"
	knowledgeGraphBackendEnv       = "KNOWLEDGE_GRAPH_BACKEND"
	knowledgeGraphBackendPostgres  = "postgres"
	knowledgeGraphBackendNeo4j     = "neo4j"
	enableOnlineVisualVerifyEnv    = "MINDCORE_ENABLE_ONLINE_VISUAL_VERIFY"
)

// knowledgeRuntime owns the external model, vector and graph clients shared by
// ingestion and retrieval. Keeping one runtime avoids duplicate graph clients
// and guarantees both paths use the same Integration resolver.
type knowledgeRuntime struct {
	models  *knowledgeinfra.ModelClient
	parsers *parser.Service
	media   *knowledgeinfra.MediaEmbeddingClient
	vectors knowledgeVectorBackend
	graph   knowledgeGraphBackend
	log     *slog.Logger
}

// selectKnowledgeVectorBackend 根据环境变量决定向量存储后端。
// 默认使用 PostgreSQL（零 Qdrant 外部依赖）；仅当显式配置 KNOWLEDGE_VECTOR_BACKEND=qdrant 时启用 Qdrant。
func selectKnowledgeVectorBackend(envValue string) (string, error) {
	backend := strings.ToLower(strings.TrimSpace(envValue))
	switch backend {
	case "", knowledgeVectorBackendPostgres:
		return knowledgeVectorBackendPostgres, nil
	case knowledgeVectorBackendQdrant:
		return knowledgeVectorBackendQdrant, nil
	default:
		return "", fmt.Errorf("unsupported %s %q (expected %q or %q)", knowledgeVectorBackendEnv, envValue, knowledgeVectorBackendPostgres, knowledgeVectorBackendQdrant)
	}
}

// selectKnowledgeGraphBackend 根据环境变量决定图谱存储后端。
// 默认使用 PostgreSQL（零 Neo4j 外部依赖）；仅当显式配置 KNOWLEDGE_GRAPH_BACKEND=neo4j 时启用 Neo4j。
func selectKnowledgeGraphBackend(envValue string) (string, error) {
	backend := strings.ToLower(strings.TrimSpace(envValue))
	switch backend {
	case "", knowledgeGraphBackendPostgres:
		return knowledgeGraphBackendPostgres, nil
	case knowledgeGraphBackendNeo4j:
		return knowledgeGraphBackendNeo4j, nil
	default:
		return "", fmt.Errorf("unsupported %s %q (expected %q or %q)", knowledgeGraphBackendEnv, envValue, knowledgeGraphBackendPostgres, knowledgeGraphBackendNeo4j)
	}
}

func shouldEnableOnlineVisualVerify() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(enableOnlineVisualVerifyEnv)), "true")
}

func NewKnowledgeRuntime(
	cfg *conf.KnowledgeRuntime,
	knowledges *knowledgeRepo,
	integrations *integrationRepo,
	parsing *parser.Service,
	logger *slog.Logger,
) (*knowledgeRuntime, func(), error) {
	if parsing == nil {
		return nil, nil, fmt.Errorf("knowledge runtime requires parser service")
	}
	resolver, err := newRepositoryKnowledgeModelResolver(knowledges, integrations)
	if err != nil {
		return nil, nil, err
	}
	integrationUsage := integrationbiz.NewIntegrationUsecase(integrations, nil, logger)
	models := knowledgeinfra.NewModelClient(resolver, integrationUsage, logger)
	media := knowledgeinfra.NewMediaEmbeddingClient(resolver, integrationUsage, logger)

	vectorBackend, err := selectKnowledgeVectorBackend(os.Getenv(knowledgeVectorBackendEnv))
	if err != nil {
		return nil, nil, err
	}
	var vectors knowledgeVectorBackend
	switch vectorBackend {
	case knowledgeVectorBackendQdrant:
		var qdrantCfg *conf.KnowledgeQdrant
		if cfg != nil {
			qdrantCfg = cfg.Qdrant
		}
		vectors, err = knowledgeinfra.NewQdrantVectorStore(qdrantCfg, models, media)
	default:
		if knowledges == nil || knowledges.data == nil || knowledges.data.db == nil {
			return nil, nil, fmt.Errorf("knowledge pg vector store requires database client")
		}
		vectors, err = newPGKnowledgeVectorStore(knowledges.data.db, models, media)
	}
	if err != nil {
		return nil, nil, err
	}

	graphBackend, err := selectKnowledgeGraphBackend(os.Getenv(knowledgeGraphBackendEnv))
	if err != nil {
		return nil, nil, err
	}
	var graph knowledgeGraphBackend
	switch graphBackend {
	case knowledgeGraphBackendNeo4j:
		var neo4jCfg *conf.KnowledgeNeo4j
		if cfg != nil {
			neo4jCfg = cfg.Neo4j
		}
		graph, err = knowledgeinfra.NewNeo4jGraphStore(neo4jCfg)
	default:
		if knowledges == nil || knowledges.data == nil || knowledges.data.db == nil {
			return nil, nil, fmt.Errorf("knowledge pg graph store requires database client")
		}
		graph, err = newPGKnowledgeGraphStore(knowledges.data.db)
	}
	if err != nil {
		return nil, nil, err
	}

	log := logger.With("module", "data/knowledge-runtime", "vector_backend", vectorBackend, "graph_backend", graphBackend)
	runtime := &knowledgeRuntime{
		models: models, parsers: parsing, media: media, vectors: vectors, graph: graph, log: log,
	}
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := graph.Close(ctx); err != nil {
			log.Error("failed closing knowledge graph backend", "backend", graphBackend, "err", err)
		}
	}
	return runtime, cleanup, nil
}

// NewKnowledgeRetriever assembles the single supported retrieval runtime:
// Integration embedding/rerank models, vector store (PG default or Qdrant),
// graph traversal (PG default or Neo4j), and PostgreSQL chunk hydration.
// Synchronous online VLM verification is disabled by default to avoid high tail
// latency on the query path and can be opted in via MINDCORE_ENABLE_ONLINE_VISUAL_VERIFY=true.
func NewKnowledgeRetriever(runtime *knowledgeRuntime, knowledges *knowledgeRepo, storage knowledgebiz.S3Uploader) knowledgebiz.KnowledgeRetriever {
	opts := []knowledgebiz.KnowledgeRetrievalOption{
		knowledgebiz.WithKnowledgeLexicalStore(knowledges),
		knowledgebiz.WithKnowledgeTemporalStore(knowledges),
	}
	if shouldEnableOnlineVisualVerify() {
		opts = append(opts, knowledgebiz.WithKnowledgeVisualVerifier(newKnowledgeVisualVerifier(knowledges, storage, runtime.models)))
	}
	return knowledgebiz.NewHybridKnowledgeRetriever(
		runtime.vectors, runtime.graph, knowledges, runtime.models,
		opts...,
	)
}
