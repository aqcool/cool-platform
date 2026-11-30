package data

import (
	"context"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"sort"
	"strings"
	"sync"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

const (
	defaultVisualVerificationTopK   = 5
	maxVisualVerificationCandidates = 20
	visualVerificationConcurrency   = 3
	visualVerificationTimeout       = 30 * time.Second
)

type visualVerificationResult struct {
	chunkID int64
	score   float64
	err     error
}

type knowledgeVisualVerifier struct {
	repo    *knowledgeRepo
	storage knowledgebiz.S3Uploader
	models  *knowledgeinfra.ModelClient
}

func newKnowledgeVisualVerifier(repo *knowledgeRepo, storage knowledgebiz.S3Uploader, models *knowledgeinfra.ModelClient) *knowledgeVisualVerifier {
	return &knowledgeVisualVerifier{repo: repo, storage: storage, models: models}
}

func (v *knowledgeVisualVerifier) Verify(ctx context.Context, tenantID, knowledgeID int64, query string, values []*external.RetrievedChunk, limit int) ([]*external.RetrievedChunk, error) {
	if len(values) == 0 {
		return []*external.RetrievedChunk{}, nil
	}
	if v == nil || v.repo == nil || v.storage == nil || v.models == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if limit <= 0 {
		limit = defaultVisualVerificationTopK
	}
	limit = min(limit, maxVisualVerificationCandidates)
	ids := make([]int64, 0, min(len(values), limit))
	for _, value := range values {
		if value == nil || len(ids) >= limit {
			continue
		}
		modality := strings.TrimSpace(value.Metadata["modality"])
		if modality == "video" || modality == "image" {
			ids = append(ids, value.ID)
		}
	}
	if len(ids) == 0 {
		return values, nil
	}
	verifyCtx, cancel := context.WithTimeout(ctx, visualVerificationTimeout)
	defer cancel()
	model, err := v.models.ResolveKnowledgeVision(verifyCtx, tenantID, knowledgeID)
	if err != nil {
		return nil, err
	}
	items, err := v.repo.data.db.Chunk.Query().Where(
		chunk.IDIn(ids...), chunk.TenantIDEQ(tenantID), chunk.KnowledgeIDEQ(knowledgeID),
		chunk.StatusEQ(chunk.StatusReady), chunk.EnabledEQ(true),
	).All(verifyCtx)
	if err != nil {
		return nil, err
	}
	results := make(chan visualVerificationResult, len(items))
	semaphore := make(chan struct{}, visualVerificationConcurrency)
	var group sync.WaitGroup
	attempted := 0
	for _, current := range items {
		selection, ok := selectChunkMediaArtifact(current)
		if !ok || selection.inputModality != "image" {
			continue
		}
		attempted++
		current, selection := current, selection
		group.Add(1)
		go func() {
			defer group.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-verifyCtx.Done():
				results <- visualVerificationResult{chunkID: current.ID, err: verifyCtx.Err()}
				return
			}
			path, cleanup, materializeErr := materializeKnowledgeMediaArtifact(verifyCtx, v.storage, selection.artifact)
			if materializeErr != nil {
				results <- visualVerificationResult{chunkID: current.ID, err: materializeErr}
				return
			}
			defer cleanup()
			score, verifyErr := v.models.VerifyKnowledgeImageWithModel(
				verifyCtx, tenantID, model, query, path, knowledgeString(selection.artifact["media_type"]),
			)
			results <- visualVerificationResult{chunkID: current.ID, score: score, err: verifyErr}
		}()
	}
	go func() {
		group.Wait()
		close(results)
	}()

	byID := make(map[int64]float64, attempted)
	failedIDs := make(map[int64]struct{}, attempted)
	var firstErr error
	for current := range results {
		if current.err != nil {
			failedIDs[current.chunkID] = struct{}{}
			if firstErr == nil {
				firstErr = current.err
			}
			continue
		}
		byID[current.chunkID] = current.score
	}
	if attempted > 0 && len(byID) == 0 {
		return nil, fmt.Errorf("visual verification failed for all %d candidates: %w", attempted, firstErr)
	}
	result := make([]*external.RetrievedChunk, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		clone := *value
		if visualScore, ok := byID[value.ID]; ok {
			clone.Score = value.Score*.65 + visualScore*.35
			clone.Metadata = cloneKnowledgeStringMap(value.Metadata)
			clone.Metadata["visual_verification_score"] = fmt.Sprintf("%.6f", visualScore)
			clone.Metadata["visual_verification_status"] = "succeeded"
		} else if _, failed := failedIDs[value.ID]; failed {
			clone.Metadata = cloneKnowledgeStringMap(value.Metadata)
			clone.Metadata["visual_verification_status"] = "failed"
		}
		result = append(result, &clone)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return result[i].ID < result[j].ID
		}
		return result[i].Score > result[j].Score
	})
	return result, nil
}

func cloneKnowledgeStringMap(value map[string]string) map[string]string {
	result := make(map[string]string, len(value)+1)
	for key, item := range value {
		result[key] = item
	}
	return result
}
