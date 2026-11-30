package data

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// pgSearchCapabilities 记录当前 ENT 客户端底层 PostgreSQL 是否具备 pgvector 与 pg_trgm 能力。
type pgSearchCapabilities struct {
	sqlDB       *stdsql.DB
	hasPGVector bool
	hasPGTrgm   bool
}

var pgSearchCapabilitiesRegistry sync.Map // map[*ent.Client]pgSearchCapabilities

func registerPGSearchCapabilities(client *ent.Client, caps pgSearchCapabilities) {
	if client == nil {
		return
	}
	pgSearchCapabilitiesRegistry.Store(client, caps)
}

func lookupPGSearchCapabilities(client *ent.Client) pgSearchCapabilities {
	if client == nil {
		return pgSearchCapabilities{}
	}
	v, ok := pgSearchCapabilitiesRegistry.Load(client)
	if !ok {
		return pgSearchCapabilities{}
	}
	caps, _ := v.(pgSearchCapabilities)
	return caps
}

func unregisterPGSearchCapabilities(client *ent.Client) {
	if client == nil {
		return
	}
	pgSearchCapabilitiesRegistry.Delete(client)
}

func isPostgresDriver(driver string) bool {
	d := strings.ToLower(strings.TrimSpace(driver))
	return d == "postgres" || d == "pgx" || d == "pgx/v5"
}

// ensureKnowledgePGSearchCapabilities 在 PostgreSQL 启动时探测并初始化 pg_trgm 与 pgvector 能力：
//  1. pg_trgm：为 chunk.content 建立 GIN 索引，加速中文/文号/编号词法检索；
//  2. pgvector：为 knowledge_vector_point 增加 embedding_vec vector 列并回填历史 JSONB 向量，
//     后续由 pgKnowledgeVectorStore 按 (capability_id, dimension) 自动维护局部 HNSW 索引。
//
// 若运行在 SQLite 或未安装扩展的 PG 实例上，自动降级并记录告警，不阻断服务启动。
func ensureKnowledgePGSearchCapabilities(ctx context.Context, driver string, sqlDB *stdsql.DB, log *slog.Logger) pgSearchCapabilities {
	caps := pgSearchCapabilities{sqlDB: sqlDB}
	if !isPostgresDriver(driver) || sqlDB == nil {
		return caps
	}

	// 1. 初始化 pg_trgm 与 chunk.content / chunk.embedding_content GIN 索引
	if _, err := sqlDB.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS pg_trgm`); err != nil {
		if log != nil {
			log.Warn("pg_trgm extension unavailable; lexical search will run without trigram GIN index", "err", err)
		}
	} else {
		if _, err := sqlDB.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_chunk_content_trgm ON chunk USING gin (content gin_trgm_ops)`); err != nil {
			if log != nil {
				log.Warn("create pg_trgm GIN index on chunk.content failed", "err", err)
			}
		} else if _, err := sqlDB.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_chunk_embedding_content_trgm ON chunk USING gin (embedding_content gin_trgm_ops)`); err != nil {
			if log != nil {
				log.Warn("create pg_trgm GIN index on chunk.embedding_content failed", "err", err)
			}
		} else {
			caps.hasPGTrgm = true
			if log != nil {
				log.Info("PostgreSQL pg_trgm GIN indexes ready on chunk.content and chunk.embedding_content")
			}
		}
	}

	// 2. 初始化 pgvector 与 knowledge_vector_point.embedding_vec 列
	if _, err := sqlDB.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS vector`); err != nil {
		if log != nil {
			log.Warn("pgvector extension unavailable; vector search will fall back to in-memory cosine scan", "err", err)
		}
		return caps
	}
	if _, err := sqlDB.ExecContext(ctx, `ALTER TABLE knowledge_vector_point ADD COLUMN IF NOT EXISTS embedding_vec vector`); err != nil {
		if log != nil {
			log.Warn("add embedding_vec column failed; vector search will fall back to in-memory cosine scan", "err", err)
		}
		return caps
	}
	// 将历史仅写入 JSONB embedding 的向量点回填到 embedding_vec，确保升级后存量数据立即可被 HNSW 检索。
	res, err := sqlDB.ExecContext(ctx, `
		UPDATE knowledge_vector_point
		SET embedding_vec = (embedding::text)::vector
		WHERE embedding_vec IS NULL
		  AND embedding IS NOT NULL
		  AND jsonb_typeof(embedding) = 'array'
		  AND jsonb_array_length(embedding) > 0
	`)
	if err != nil {
		if log != nil {
			log.Warn("backfill embedding_vec from JSONB embedding failed", "err", err)
		}
	} else if rows, _ := res.RowsAffected(); rows > 0 && log != nil {
		log.Info("backfilled pgvector embedding_vec column from JSONB", "rows", rows)
	}

	caps.hasPGVector = true
	if log != nil {
		log.Info("PostgreSQL pgvector capability ready (HNSW pushdown enabled)")
	}
	return caps
}

const (
	pgVectorMaxHNSWFloat32Dim = 2000
	pgVectorMaxHNSWHalfvecDim = 4000
)

// formatPGVectorLiteral 将 float32 向量编码为 pgvector 文本字面量 "[v1,v2,...]"。
func formatPGVectorLiteral(vec []float32) string {
	var b strings.Builder
	b.Grow(len(vec)*10 + 2)
	b.WriteByte('[')
	for i, v := range vec {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%g", v)
	}
	b.WriteByte(']')
	return b.String()
}

// buildPGVectorHNSWIndexSQL 生成按 (capability_id, dimension) 隔离的局部 HNSW 索引 DDL。
// pgvector 要求 HNSW 索引声明固定维度：<=2000 维使用 vector(dim) + vector_cosine_ops，
// 2001..4000 维（如 text-embedding-3-large 3072 维）使用 halfvec(dim) + halfvec_cosine_ops。
func buildPGVectorHNSWIndexSQL(capabilityID int64, dim int) (string, bool) {
	if capabilityID <= 0 || dim <= 0 || dim > pgVectorMaxHNSWHalfvecDim {
		return "", false
	}
	if dim <= pgVectorMaxHNSWFloat32Dim {
		return fmt.Sprintf(
			`CREATE INDEX IF NOT EXISTS idx_kvp_hnsw_cap_%d_d%d ON knowledge_vector_point USING hnsw ((embedding_vec::vector(%d)) vector_cosine_ops) WHERE capability_id = %d AND embedding_vec IS NOT NULL`,
			capabilityID, dim, dim, capabilityID,
		), true
	}
	return fmt.Sprintf(
		`CREATE INDEX IF NOT EXISTS idx_kvp_hnsw_cap_%d_d%d ON knowledge_vector_point USING hnsw ((embedding_vec::halfvec(%d)) halfvec_cosine_ops) WHERE capability_id = %d AND embedding_vec IS NOT NULL`,
		capabilityID, dim, dim, capabilityID,
	), true
}

// buildPGVectorSearchSQL 生成下推到 PostgreSQL pgvector 的余弦相似度 Top-K 查询语句。
// 查询表达式与 buildPGVectorHNSWIndexSQL 保持完全一致，确保 PostgreSQL 优化器命中局部 HNSW 索引。
func buildPGVectorSearchSQL(dim int) string {
	if dim > 0 && dim <= pgVectorMaxHNSWFloat32Dim {
		return fmt.Sprintf(`
SELECT point_key, chunk_id, token_count, metadata_json,
       1.0 - ((embedding_vec::vector(%d)) <=> ($1::vector(%d))) AS score
FROM knowledge_vector_point
WHERE tenant_id = $2
  AND knowledge_id = $3
  AND capability_id = $4
  AND namespace = $5
  AND embedding_vec IS NOT NULL
ORDER BY (embedding_vec::vector(%d)) <=> ($1::vector(%d)) ASC
LIMIT $6`, dim, dim, dim, dim)
	}
	if dim > pgVectorMaxHNSWFloat32Dim && dim <= pgVectorMaxHNSWHalfvecDim {
		return fmt.Sprintf(`
SELECT point_key, chunk_id, token_count, metadata_json,
       1.0 - ((embedding_vec::halfvec(%d)) <=> ($1::halfvec(%d))) AS score
FROM knowledge_vector_point
WHERE tenant_id = $2
  AND knowledge_id = $3
  AND capability_id = $4
  AND namespace = $5
  AND embedding_vec IS NOT NULL
ORDER BY (embedding_vec::halfvec(%d)) <=> ($1::halfvec(%d)) ASC
LIMIT $6`, dim, dim, dim, dim)
	}
	return `
SELECT point_key, chunk_id, token_count, metadata_json,
       1.0 - (embedding_vec <=> $1::vector) AS score
FROM knowledge_vector_point
WHERE tenant_id = $2
  AND knowledge_id = $3
  AND capability_id = $4
  AND namespace = $5
  AND embedding_vec IS NOT NULL
ORDER BY embedding_vec <=> $1::vector ASC
LIMIT $6`
}
