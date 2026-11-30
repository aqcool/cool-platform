package data

import (
	"context"
	"math"
	"sort"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
)

type temporalChunk struct {
	id, itemID, startMS, endMS int64
}

// ExpandTemporal returns deterministic neighbours from the same media item.
// The window is owned by the Knowledge ingestion config, so every query uses
// the same timeline semantics that produced the chunks.
func (r *knowledgeRepo) ExpandTemporal(ctx context.Context, req knowledgebiz.KnowledgeTemporalSearchRequest) ([]knowledgebiz.KnowledgeTemporalHit, error) {
	if r == nil || r.data == nil || r.data.db == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if req.TenantID <= 0 || req.KnowledgeID <= 0 || len(req.SeedChunkIDs) == 0 {
		return []knowledgebiz.KnowledgeTemporalHit{}, nil
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}
	asset, err := r.data.db.Knowledge.Query().Where(
		knowledge.IDEQ(req.KnowledgeID), knowledge.TenantIDEQ(req.TenantID), knowledge.DeletedAtIsNil(),
	).Only(ctx)
	if err != nil {
		return nil, err
	}
	windowMS := knowledgeInt64(knowledgeMap(asset.ProcessingConfig["media"])["retrieval_window_ms"])
	if windowMS <= 0 {
		windowMS = 30_000
	}
	seeds, err := r.data.db.Chunk.Query().Where(
		chunk.IDIn(req.SeedChunkIDs...), chunk.TenantIDEQ(req.TenantID), chunk.KnowledgeIDEQ(req.KnowledgeID),
		chunk.KindIn(chunk.KindAudioSegment, chunk.KindVideoScene, chunk.KindKeyframe),
		chunk.StatusEQ(chunk.StatusReady), chunk.EnabledEQ(true),
	).All(ctx)
	if err != nil || len(seeds) == 0 {
		return nil, err
	}
	seedValues := make([]temporalChunk, 0, len(seeds))
	for _, seed := range seeds {
		if !matchesKnowledgeMetadata(seed.Metadata, req.MetadataFilter) {
			continue
		}
		startMS, endMS, ok := storedChunkTimeline(seed)
		if !ok {
			continue
		}
		seedValues = append(seedValues, temporalChunk{id: seed.ID, itemID: seed.ItemID, startMS: startMS, endMS: endMS})
	}
	if len(seedValues) == 0 {
		return []knowledgebiz.KnowledgeTemporalHit{}, nil
	}
	timelinePredicates := make([]predicate.Chunk, 0, len(seedValues))
	legacyItemIDs := make([]int64, 0, len(seedValues))
	seenItems := make(map[int64]struct{}, len(seedValues))
	for _, seed := range seedValues {
		lower := seed.startMS - windowMS
		if lower < 0 {
			lower = 0
		}
		upper := seed.endMS + windowMS
		if seed.endMS > math.MaxInt64-windowMS {
			upper = math.MaxInt64
		}
		timelinePredicates = append(timelinePredicates, chunk.And(
			chunk.ItemIDEQ(seed.itemID), chunk.TimelineStartMsLTE(upper), chunk.TimelineEndMsGTE(lower),
		))
		if _, exists := seenItems[seed.itemID]; !exists {
			seenItems[seed.itemID] = struct{}{}
			legacyItemIDs = append(legacyItemIDs, seed.itemID)
		}
	}
	// Keep old rows queryable during rolling upgrades; startup backfill removes
	// this compatibility branch once their timeline projections are populated.
	timelinePredicates = append(timelinePredicates, chunk.And(
		chunk.ItemIDIn(legacyItemIDs...),
		chunk.Or(chunk.TimelineStartMsIsNil(), chunk.TimelineEndMsIsNil()),
	))
	candidates, err := r.data.db.Chunk.Query().Where(
		chunk.TenantIDEQ(req.TenantID), chunk.KnowledgeIDEQ(req.KnowledgeID), chunk.Or(timelinePredicates...),
		chunk.KindIn(chunk.KindAudioSegment, chunk.KindVideoScene, chunk.KindKeyframe),
		chunk.StatusEQ(chunk.StatusReady), chunk.EnabledEQ(true),
	).All(ctx)
	if err != nil {
		return nil, err
	}
	hits := make([]knowledgebiz.KnowledgeTemporalHit, 0)
	for _, seed := range seedValues {
		for _, candidate := range candidates {
			if candidate.ID == seed.id || candidate.ItemID != seed.itemID {
				continue
			}
			if !matchesKnowledgeMetadata(candidate.Metadata, req.MetadataFilter) {
				continue
			}
			startMS, endMS, ok := storedChunkTimeline(candidate)
			if !ok {
				continue
			}
			distance := timelineDistance(seed.startMS, seed.endMS, startMS, endMS)
			if distance > windowMS {
				continue
			}
			score := 1 - (float64(distance)/float64(windowMS+1))*.5
			hits = append(hits, knowledgebiz.KnowledgeTemporalHit{SeedChunkID: seed.id, ChunkID: candidate.ID, Score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			if hits[i].SeedChunkID == hits[j].SeedChunkID {
				return hits[i].ChunkID < hits[j].ChunkID
			}
			return hits[i].SeedChunkID < hits[j].SeedChunkID
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

func storedChunkTimeline(current *ent.Chunk) (int64, int64, bool) {
	if current != nil && current.TimelineStartMs != nil && current.TimelineEndMs != nil {
		startMS, endMS := *current.TimelineStartMs, *current.TimelineEndMs
		if endMS > startMS && startMS >= 0 {
			return startMS, endMS, true
		}
	}
	if current == nil {
		return 0, 0, false
	}
	return chunkTimeline(current.Locator)
}

func chunkTimeline(locator map[string]any) (int64, int64, bool) {
	timeline := knowledgeMap(locator["timeline"])
	startMS, endMS := knowledgeInt64(timeline["start_ms"]), knowledgeInt64(timeline["end_ms"])
	return startMS, endMS, endMS > startMS && startMS >= 0
}

func timelineDistance(leftStart, leftEnd, rightStart, rightEnd int64) int64 {
	if leftEnd >= rightStart && rightEnd >= leftStart {
		return 0
	}
	if leftEnd < rightStart {
		return rightStart - leftEnd
	}
	if rightEnd < leftStart {
		return leftStart - rightEnd
	}
	return 0
}
