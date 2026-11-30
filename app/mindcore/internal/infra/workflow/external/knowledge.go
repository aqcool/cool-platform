package external

import "context"

// RetrievedChunk is a knowledge search hit.
type RetrievedChunk struct {
	ID         int64
	Content    string
	Score      float64
	Metadata   map[string]string
	TokenCount int
}

// KnowledgeSearchConfig is owned by an Agent knowledge binding. Knowledge
// assets only define ingestion; they never persist retrieval preferences.
type KnowledgeSearchConfig struct {
	QueryMode                 string
	VectorTopK                int
	EntityTopK                int
	RelationTopK              int
	ChunkTopK                 int
	ScoreThreshold            float64
	RerankEnabled             bool
	RerankModelRef            string
	VisualVerificationEnabled bool
	VisualVerificationTopK    int
	GraphHops                 int
	MetadataFilter            map[string]any
	MaxEntityTokens           int
	MaxRelationTokens         int
	MaxChunkTokens            int
	MaxTotalTokens            int
}

type KnowledgeSearchRequest struct {
	TenantID    int64
	KnowledgeID int64
	Query       string
	Config      KnowledgeSearchConfig
}

// Knowledge searches and mutates knowledge bases for workflow nodes.
type Knowledge interface {
	Search(ctx context.Context, req KnowledgeSearchRequest) ([]*RetrievedChunk, error)
	// IndexText creates a manual item and its chunks under knowledgeID.
	IndexText(ctx context.Context, knowledgeID int64, itemTitle, text string) (itemID int64, chunkCount int, err error)
	// DeleteItem removes an item and its chunks.
	DeleteItem(ctx context.Context, knowledgeID, itemID int64) error
}
