package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
)

type KnowledgeIndexStage string

const (
	KnowledgeIndexStageVector KnowledgeIndexStage = "vector"
	KnowledgeIndexStageGraph  KnowledgeIndexStage = "graph"
	KnowledgeIndexStageMedia  KnowledgeIndexStage = "media"
)

type KnowledgeFingerprintInput struct {
	ChunkID            int64
	ContentHash        string
	Kind               string
	EmbeddingModelRef  string
	GraphModelRef      string
	GraphSchemaHash    string
	GraphPrompt        string
	VisionModelRef     string
	MultimodalModelRef string
}

type KnowledgeStageFingerprints struct {
	Vector string `json:"vector"`
	Graph  string `json:"graph"`
	Media  string `json:"media"`
}

func KnowledgeProcessingFingerprints(input KnowledgeFingerprintInput) KnowledgeStageFingerprints {
	return KnowledgeStageFingerprints{
		Vector: stableKnowledgeHash("vector", input.ChunkID, input.ContentHash, input.EmbeddingModelRef),
		Graph:  stableKnowledgeHash("graph", input.ChunkID, input.ContentHash, input.GraphModelRef, input.GraphSchemaHash, input.GraphPrompt),
		Media:  stableKnowledgeHash("media", input.ChunkID, input.ContentHash, input.Kind, input.VisionModelRef, input.MultimodalModelRef),
	}
}

type KnowledgeChunkIndexState struct {
	ChunkID      int64
	Fingerprints KnowledgeStageFingerprints
}

type KnowledgeChangedChunk struct {
	ChunkID int64
	Stages  []KnowledgeIndexStage
}

type KnowledgeChunkIndexDiff struct {
	AddedChunkIDs     []int64
	RemovedChunkIDs   []int64
	UnchangedChunkIDs []int64
	Changed           []KnowledgeChangedChunk
}

func DiffKnowledgeChunkIndexes(previous, current []KnowledgeChunkIndexState) KnowledgeChunkIndexDiff {
	previousByID := make(map[int64]KnowledgeStageFingerprints, len(previous))
	currentByID := make(map[int64]KnowledgeStageFingerprints, len(current))
	for _, item := range previous {
		previousByID[item.ChunkID] = item.Fingerprints
	}
	for _, item := range current {
		currentByID[item.ChunkID] = item.Fingerprints
	}
	diff := KnowledgeChunkIndexDiff{}
	for id, currentFingerprints := range currentByID {
		previousFingerprints, exists := previousByID[id]
		if !exists {
			diff.AddedChunkIDs = append(diff.AddedChunkIDs, id)
			continue
		}
		stages := make([]KnowledgeIndexStage, 0, 3)
		if previousFingerprints.Vector != currentFingerprints.Vector {
			stages = append(stages, KnowledgeIndexStageVector)
		}
		if previousFingerprints.Graph != currentFingerprints.Graph {
			stages = append(stages, KnowledgeIndexStageGraph)
		}
		if previousFingerprints.Media != currentFingerprints.Media {
			stages = append(stages, KnowledgeIndexStageMedia)
		}
		if len(stages) == 0 {
			diff.UnchangedChunkIDs = append(diff.UnchangedChunkIDs, id)
		} else {
			diff.Changed = append(diff.Changed, KnowledgeChangedChunk{ChunkID: id, Stages: stages})
		}
	}
	for id := range previousByID {
		if _, exists := currentByID[id]; !exists {
			diff.RemovedChunkIDs = append(diff.RemovedChunkIDs, id)
		}
	}
	sort.Slice(diff.AddedChunkIDs, func(i, j int) bool { return diff.AddedChunkIDs[i] < diff.AddedChunkIDs[j] })
	sort.Slice(diff.RemovedChunkIDs, func(i, j int) bool { return diff.RemovedChunkIDs[i] < diff.RemovedChunkIDs[j] })
	sort.Slice(diff.UnchangedChunkIDs, func(i, j int) bool { return diff.UnchangedChunkIDs[i] < diff.UnchangedChunkIDs[j] })
	sort.Slice(diff.Changed, func(i, j int) bool { return diff.Changed[i].ChunkID < diff.Changed[j].ChunkID })
	return diff
}

func KnowledgeContributionID(chunkID int64, canonicalKey, fingerprint string) string {
	return stableKnowledgeHash("contribution", chunkID, canonicalKey, fingerprint)
}

type GraphEvidenceContribution struct {
	ContributionID string
	ChunkID        int64
	Confidence     float64
}

type RelationEvidenceAggregate struct {
	SupportCount     int
	EvidenceChunkIDs []int64
	Confidence       float64
	Weight           float64
}

func AggregateRelationEvidence(priorWeight, relationStrength float64, values []GraphEvidenceContribution) RelationEvidenceAggregate {
	seen := make(map[string]struct{}, len(values))
	chunkIDs := make(map[int64]struct{}, len(values))
	confidenceTotal := 0.0
	count := 0
	for _, value := range values {
		if value.ContributionID == "" {
			continue
		}
		if _, exists := seen[value.ContributionID]; exists {
			continue
		}
		seen[value.ContributionID] = struct{}{}
		chunkIDs[value.ChunkID] = struct{}{}
		confidenceTotal += clampKnowledgeScore(value.Confidence)
		count++
	}
	result := RelationEvidenceAggregate{SupportCount: count}
	for id := range chunkIDs {
		result.EvidenceChunkIDs = append(result.EvidenceChunkIDs, id)
	}
	sort.Slice(result.EvidenceChunkIDs, func(i, j int) bool { return result.EvidenceChunkIDs[i] < result.EvidenceChunkIDs[j] })
	if count == 0 {
		return result
	}
	result.Confidence = confidenceTotal / float64(count)
	result.Weight = math.Max(0, priorWeight) * math.Max(0, relationStrength) * result.Confidence * (1 + math.Log1p(float64(count-1)))
	return result
}

func stableKnowledgeHash(values ...any) string {
	payload, _ := json.Marshal(values)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func clampKnowledgeScore(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
