package external

import "context"

// RetrievedChunk is a knowledge search hit.
type RetrievedChunk struct {
	ID       int64
	Content  string
	Score    float64
	Metadata map[string]string
}

// Knowledge searches and mutates knowledge bases for workflow nodes.
type Knowledge interface {
	SearchByKnowledgeID(ctx context.Context, knowledgeID int64, query string, topK int) ([]*RetrievedChunk, error)
	// IndexText creates a text document and chunks under knowledgeID.
	IndexText(ctx context.Context, knowledgeID int64, documentName, text string) (documentID int64, chunkCount int, err error)
	// DeleteDocument removes a document and its chunks.
	DeleteDocument(ctx context.Context, knowledgeID, documentID int64) error
}
