package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgeitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
	xdraw "golang.org/x/image/draw"
)

const mediaManifestArtifactType = "media_manifest"

const mediaSceneFramesArtifactType = "media_scene_frames"

const mediaPreviewArtifactType = "media_preview"

type mediaShardInference struct {
	Shard  knowledgebiz.MediaTechnicalShard
	Result parser.MediaInferenceResult
}

func fuseVideoSemanticSegments(prepared *knowledgebiz.PreparedMedia, base []knowledgebiz.MediaSegment, captions map[string]string) []knowledgebiz.MediaSegment {
	if prepared == nil {
		return nil
	}
	framesByScene := make(map[string][]knowledgebiz.PreparedKeyframe, len(prepared.Scenes))
	for _, frame := range prepared.Keyframes {
		framesByScene[frame.SceneID] = append(framesByScene[frame.SceneID], frame)
	}
	result := make([]knowledgebiz.MediaSegment, 0, len(prepared.Scenes)+len(prepared.Keyframes))
	for sceneIndex, sourceScene := range prepared.Scenes {
		scene := sourceScene
		parts := make([]string, 0, 8)
		sourceIDs := make([]string, 0, 8)
		frameIDs := make([]string, 0, len(framesByScene[scene.ID]))
		frameTimestamps := make([]int64, 0, len(framesByScene[scene.ID]))
		for _, frame := range framesByScene[scene.ID] {
			frameIDs = append(frameIDs, frame.ID)
			frameTimestamps = append(frameTimestamps, frame.TimestampMS)
			if caption := strings.TrimSpace(captions[frame.ID]); caption != "" {
				parts = append(parts, "画面: "+caption)
			}
		}
		for _, segment := range base {
			if !mediaIntervalsOverlap(scene, segment) {
				continue
			}
			parts = append(parts, mediaSegmentContent(segment))
			sourceIDs = append(sourceIDs, segment.ID)
		}
		scene.Content = strings.Join(parts, "\n")
		scene.Metadata = cloneKnowledgeMap(scene.Metadata)
		scene.Metadata["scene_index"] = sceneIndex
		scene.Metadata["scene_id"] = scene.ID
		scene.Metadata["frame_ids"] = frameIDs
		scene.Metadata["frame_timestamps_ms"] = frameTimestamps
		scene.Metadata["source_segment_ids"] = sourceIDs
		if sceneIndex > 0 {
			scene.Metadata["previous_scene_id"] = prepared.Scenes[sceneIndex-1].ID
		}
		if sceneIndex+1 < len(prepared.Scenes) {
			scene.Metadata["next_scene_id"] = prepared.Scenes[sceneIndex+1].ID
		}
		result = append(result, scene)
		for _, frame := range framesByScene[scene.ID] {
			caption := strings.TrimSpace(captions[frame.ID])
			if caption == "" {
				continue
			}
			endMS := min(frame.TimestampMS+1, prepared.Media.DurationMS)
			if endMS <= frame.TimestampMS {
				continue
			}
			result = append(result, knowledgebiz.MediaSegment{
				ID: frame.ID, Kind: knowledgebiz.MediaSegmentKeyframe, StartMS: frame.TimestampMS, EndMS: endMS,
				Content: caption, Metadata: map[string]any{"scene_id": scene.ID, "timestamp_ms": frame.TimestampMS, "frame_id": frame.ID},
			})
		}
	}
	sortMediaSegments(result)
	return result
}

func (p *knowledgeIngestionProcessor) parseMediaSource(ctx context.Context, knowledgePO *ent.Knowledge, item *ent.KnowledgeItem, sourceReader io.Reader) (loadedKnowledgeSource, error) {
	mediaConfig := knowledgeMap(knowledgePO.ProcessingConfig["media"])
	if !boolFromKnowledgeValue(mediaConfig["enabled"]) {
		return loadedKnowledgeSource{}, fmt.Errorf("media ingestion is not enabled for knowledge %d", knowledgePO.ID)
	}
	expectedFingerprints := mediaStageFingerprints(item, knowledgePO, mediaConfig)
	if cached, ok := p.loadCachedMediaSource(ctx, item, mediaConfig, expectedFingerprints); ok {
		return cached, nil
	}
	if refreshed, ok := p.refreshCachedAudioEventSource(ctx, item, knowledgePO, mediaConfig, expectedFingerprints); ok {
		return refreshed, nil
	}
	if refreshed, ok := p.refreshCachedVisionSource(ctx, item, knowledgePO, mediaConfig, expectedFingerprints); ok {
		return refreshed, nil
	}
	if p.mediaPrep == nil || p.mediaParser == nil {
		return loadedKnowledgeSource{}, fmt.Errorf("MindCore media preparation and Integration client are required")
	}
	prepared, err := p.mediaPrep.Prepare(ctx, knowledgebiz.MediaPrepareRequest{
		Filename: item.Title, MimeType: item.MimeType, Size: item.SizeBytes, Source: sourceReader,
		MaxShardDurationMS:   knowledgeInt64(mediaConfig["max_shard_duration_ms"]),
		ShardOverlapMS:       knowledgeInt64(mediaConfig["shard_overlap_ms"]),
		SceneDetection:       boolFromKnowledgeValue(mediaConfig["scene_detection"]),
		SceneThreshold:       knowledgeMediaFloat(mediaConfig["scene_threshold"]),
		MaxKeyframesPerScene: int(knowledgeInt64(mediaConfig["max_keyframes_per_scene"])),
	})
	if err != nil {
		return loadedKnowledgeSource{}, err
	}
	if prepared == nil {
		return loadedKnowledgeSource{}, fmt.Errorf("media preparer returned an empty result")
	}
	if prepared.Cleanup != nil {
		defer func() {
			if cleanupErr := prepared.Cleanup(); cleanupErr != nil {
				p.log.Warn("clean media working directory", "item_id", item.ID, "err", cleanupErr)
			}
		}()
	}
	result := &knowledgebiz.MediaParseResult{Parser: "mindcore-media-v2", Format: prepared.Media.Format, Media: prepared.Media, Metadata: map[string]any{}}
	if result.Format == "" {
		result.Format = "media"
	}
	if prepared.Media.HasAudio {
		binding := knowledgeString(knowledgePO.ModelBindings["asr"])
		if binding == "" {
			return loadedKnowledgeSource{}, fmt.Errorf("media asset has audio but model_bindings.asr is empty")
		}
		inferences := make([]mediaShardInference, 0, len(prepared.Shards))
		for _, shard := range prepared.Shards {
			inference, callErr := p.mediaParser.TranscribeFile(ctx, item.TenantID, binding, shard.Path, parser.MediaASROptions{
				Language:    knowledgeString(mediaConfig["language"]),
				Diarization: boolFromKnowledgeValue(mediaConfig["diarization"]), DurationMS: shard.DurationMS,
			})
			if callErr != nil {
				return loadedKnowledgeSource{}, fmt.Errorf("transcribe media shard at %dms: %w", shard.OffsetMS, callErr)
			}
			inferences = append(inferences, mediaShardInference{Shard: shard, Result: inference})
			if inference.Language != "" && result.Metadata["language"] == nil {
				result.Metadata["language"] = inference.Language
			}
			result.Warnings = append(result.Warnings, inference.Warnings...)
		}
		segments, warnings, mergeErr := mergeMediaShardSegments(inferences, prepared.Media.DurationMS)
		if mergeErr != nil {
			return loadedKnowledgeSource{}, mergeErr
		}
		result.Segments = append(result.Segments, segments...)
		result.Warnings = append(result.Warnings, warnings...)
		if boolFromKnowledgeValue(mediaConfig["audio_events"]) {
			eventBinding := knowledgeString(knowledgePO.ModelBindings["audio_event"])
			if eventBinding == "" {
				return loadedKnowledgeSource{}, fmt.Errorf("media audio events are enabled but model_bindings.audio_event is empty")
			}
			events, eventErr := p.mediaParser.DetectAudioEventsFile(ctx, item.TenantID, eventBinding, prepared.AudioPath, prepared.Media.DurationMS)
			if eventErr != nil {
				return loadedKnowledgeSource{}, fmt.Errorf("detect media audio events: %w", eventErr)
			}
			result.Segments = append(result.Segments, events.Segments...)
		}
	} else if item.Kind == knowledgeitem.KindAudio {
		return loadedKnowledgeSource{}, fmt.Errorf("audio asset contains no decodable audio track")
	} else {
		result.Warnings = append(result.Warnings, "audio stage not applicable: video has no audio track")
	}
	if prepared.Media.HasVideo {
		result.SourceSegments = append([]knowledgebiz.MediaSegment(nil), result.Segments...)
		captions := make(map[string]string, len(prepared.Keyframes))
		if boolFromKnowledgeValue(mediaConfig["vision_caption"]) {
			binding := knowledgeString(knowledgePO.ModelBindings["vision"])
			if binding == "" {
				return loadedKnowledgeSource{}, fmt.Errorf("media vision caption is enabled but model_bindings.vision is empty")
			}
			if p.vision == nil {
				return loadedKnowledgeSource{}, fmt.Errorf("knowledge vision model client is not configured")
			}
			for _, frame := range prepared.Keyframes {
				caption, captionErr := p.vision.CaptionImage(ctx, item.TenantID, binding, frame.Path, "image/jpeg")
				if captionErr != nil {
					return loadedKnowledgeSource{}, fmt.Errorf("caption keyframe %s: %w", frame.ID, captionErr)
				}
				captions[frame.ID] = caption
			}
		}
		result.Segments = fuseVideoSemanticSegments(prepared, result.Segments, captions)
	}

	sortMediaSegments(result.Segments)
	if err := result.Validate(); err != nil {
		return loadedKnowledgeSource{}, err
	}
	artifacts, err := p.storeMediaArtifacts(ctx, item, prepared, result, expectedFingerprints)
	if err != nil {
		return loadedKnowledgeSource{}, err
	}
	item.Artifacts = replaceMediaArtifacts(item.Artifacts, artifacts)
	item.MediaInfo = map[string]any{
		"parser": result.Parser, "format": result.Format, "duration_ms": result.Media.DurationMS,
		"has_audio": result.Media.HasAudio, "has_video": result.Media.HasVideo,
		"audio": result.Media.Audio, "video": result.Media.Video, "warnings": append([]string(nil), result.Warnings...),
	}
	if _, err := p.repo.UpdateItem(ctx, item); err != nil {
		return loadedKnowledgeSource{}, fmt.Errorf("persist media parse metadata: %w", err)
	}
	blocks := mediaSegmentsToBlocks(
		result.Segments,
		knowledgeInt64WithFallback(mediaConfig["retrieval_window_ms"], 30_000),
		int(knowledgeInt64WithFallback(knowledgePO.ProcessingConfig["chunk_size"], 800)),
		artifacts,
	)
	if len(blocks) == 0 {
		return loadedKnowledgeSource{}, fmt.Errorf("media parsing produced no semantic knowledge segments")
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, block.Content)
	}
	return loadedKnowledgeSource{Content: strings.Join(parts, "\n\n"), Blocks: blocks}, nil
}

func mergeMediaShardSegments(inferences []mediaShardInference, mediaDurationMS int64) ([]knowledgebiz.MediaSegment, []string, error) {
	segments := make([]knowledgebiz.MediaSegment, 0)
	warnings := make([]string, 0, 1)
	multipleShards := len(inferences) > 1
	if multipleShards {
		warnings = append(warnings, "speaker labels are shard-local because the ASR input was technically sharded")
	}
	for shardIndex, inference := range inferences {
		for segmentIndex := range inference.Result.Segments {
			segment := inference.Result.Segments[segmentIndex]
			segment.StartMS += inference.Shard.OffsetMS
			segment.EndMS += inference.Shard.OffsetMS
			segment.ID = fmt.Sprintf("asr-%d-%s", shardIndex, strings.TrimSpace(segment.ID))
			if multipleShards && segment.SpeakerID != "" {
				segment.SpeakerID = fmt.Sprintf("shard_%d_%s", shardIndex, segment.SpeakerID)
			}
			if segment.EndMS > mediaDurationMS {
				segment.EndMS = mediaDurationMS
			}
			if err := validateMergedMediaSegment(segment, mediaDurationMS); err != nil {
				return nil, warnings, fmt.Errorf("normalize ASR shard %d segment %d: %w", shardIndex, segmentIndex, err)
			}
			duplicate := -1
			for index := len(segments) - 1; index >= 0; index-- {
				if segments[index].EndMS < segment.StartMS-inference.Shard.DurationMS {
					break
				}
				if normalizedMediaText(segments[index].Content) == normalizedMediaText(segment.Content) && mediaIntervalsOverlap(segments[index], segment) {
					duplicate = index
					break
				}
			}
			if duplicate >= 0 {
				if mediaSegmentConfidence(segment) > mediaSegmentConfidence(segments[duplicate]) {
					segments[duplicate] = segment
				}
				continue
			}
			segments = append(segments, segment)
		}
	}
	sortMediaSegments(segments)
	return segments, warnings, nil
}

func validateMergedMediaSegment(segment knowledgebiz.MediaSegment, durationMS int64) error {
	if durationMS <= 0 {
		return fmt.Errorf("input duration must be positive")
	}
	result := &knowledgebiz.MediaParseResult{
		Parser: "media-processor", Format: "segment",
		Media:    knowledgebiz.MediaInfo{DurationMS: durationMS, HasAudio: true},
		Segments: []knowledgebiz.MediaSegment{segment},
	}
	return result.Validate()
}

func mediaSegmentsToBlocks(segments []knowledgebiz.MediaSegment, windowMS int64, maxCharacters int, artifacts []map[string]any) []loadedKnowledgeBlock {
	if windowMS <= 0 {
		windowMS = 30_000
	}
	if maxCharacters <= 0 {
		maxCharacters = 800
	}
	ordered := append([]knowledgebiz.MediaSegment(nil), segments...)
	sortMediaSegments(ordered)
	result := make([]loadedKnowledgeBlock, 0, len(ordered))
	group := make([]knowledgebiz.MediaSegment, 0, 8)
	groupCharacters := 0
	flush := func() {
		if len(group) == 0 {
			return
		}
		startMS, endMS := group[0].StartMS, group[0].EndMS
		contents := make([]string, 0, len(group))
		segmentIDs, speakers, languages, labels := make([]string, 0, len(group)), []string{}, []string{}, []string{}
		confidenceTotal, confidenceCount := 0.0, 0
		for _, segment := range group {
			endMS = max(endMS, segment.EndMS)
			contents = append(contents, mediaSegmentContent(segment))
			segmentIDs = append(segmentIDs, segment.ID)
			speakers = appendUniqueString(speakers, segment.SpeakerID)
			languages = appendUniqueString(languages, segment.Language)
			labels = appendUniqueString(labels, knowledgeString(segment.Metadata["label"]))
			if segment.Confidence != nil {
				confidenceTotal += *segment.Confidence
				confidenceCount++
			}
		}
		metadata := map[string]any{"source_segment_ids": segmentIDs, "modality": mediaSegmentModality(group[0])}
		if len(group) == 1 {
			for _, key := range []string{"scene_id", "scene_index", "previous_scene_id", "next_scene_id", "frame_id", "frame_ids", "frame_timestamps_ms", "timestamp_ms"} {
				if value, exists := group[0].Metadata[key]; exists {
					metadata[key] = value
				}
			}
		}
		if len(speakers) > 0 {
			metadata["speaker_ids"] = speakers
		}
		if len(languages) > 0 {
			metadata["languages"] = languages
		}
		if len(labels) > 0 {
			metadata["event_labels"] = labels
		}
		if confidenceCount > 0 {
			metadata["confidence"] = confidenceTotal / float64(confidenceCount)
		}
		result = append(result, loadedKnowledgeBlock{
			Kind: mediaKnowledgeBlockKind(group[0]), Content: strings.Join(contents, "\n"),
			Locator:  map[string]any{"timeline": map[string]any{"start_ms": startMS, "end_ms": endMS}},
			Metadata: metadata, Artifacts: cloneKnowledgeArtifacts(artifacts),
		})
		group = group[:0]
		groupCharacters = 0
	}
	for _, segment := range ordered {
		content := mediaSegmentContent(segment)
		if strings.TrimSpace(content) == "" {
			continue
		}
		kind := mediaKnowledgeBlockKind(segment)
		visualUnit := segment.Kind == knowledgebiz.MediaSegmentVideoScene || segment.Kind == knowledgebiz.MediaSegmentKeyframe
		if len(group) > 0 && (visualUnit || kind != mediaKnowledgeBlockKind(group[0]) || segment.EndMS-group[0].StartMS > windowMS || groupCharacters+utf8.RuneCountInString(content) > maxCharacters) {
			flush()
		}
		group = append(group, segment)
		groupCharacters += utf8.RuneCountInString(content)
		if visualUnit {
			flush()
		}
	}
	flush()
	return result
}

func planMediaKnowledgeBlocks(item *ent.KnowledgeItem, blocks []loadedKnowledgeBlock) []plannedKnowledgeChunk {
	plans := make([]plannedKnowledgeChunk, 0, len(blocks))
	sequenceByKind := map[chunk.Kind]int{}
	for _, block := range blocks {
		content := strings.TrimSpace(block.Content)
		if content == "" {
			continue
		}
		kind := structuredKnowledgeChunkKind(item, block.Kind)
		sequence := sequenceByKind[kind]
		sequenceByKind[kind] = sequence + 1
		plans = append(plans, plannedKnowledgeChunk{
			Key: fmt.Sprintf("%s:%d", kind, sequence), Kind: kind, Sequence: sequence,
			Content: content, EmbeddingContent: content, Locator: cloneKnowledgeMap(block.Locator),
			Metadata: cloneKnowledgeMap(block.Metadata), Artifacts: cloneKnowledgeArtifacts(block.Artifacts),
		})
	}
	return plans
}

func (p *knowledgeIngestionProcessor) storeMediaArtifacts(ctx context.Context, item *ent.KnowledgeItem, prepared *knowledgebiz.PreparedMedia, result *knowledgebiz.MediaParseResult, fingerprints map[string]any) ([]map[string]any, error) {
	if p.storage == nil {
		return nil, fmt.Errorf("object storage is required for media artifacts")
	}
	artifacts := make([]map[string]any, 0, len(prepared.Keyframes)+3)
	if prepared.AudioPath != "" {
		file, err := os.Open(prepared.AudioPath)
		if err != nil {
			return nil, fmt.Errorf("open standardized audio: %w", err)
		}
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/media/audio.flac")
		storedKey, storeErr := p.storage.PutObject(ctx, key, file, "audio/flac")
		closeErr := file.Close()
		if storeErr != nil {
			return nil, fmt.Errorf("store standardized audio: %w", storeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close standardized audio: %w", closeErr)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifacts = append(artifacts, map[string]any{"type": "media_audio", "object_key": storedKey, "media_type": "audio/flac", "origin": "ffmpeg"})
	}
	if prepared.PreviewPath != "" {
		file, err := os.Open(prepared.PreviewPath)
		if err != nil {
			return nil, fmt.Errorf("open browser video preview: %w", err)
		}
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/media/preview.mp4")
		storedKey, storeErr := p.storage.PutObject(ctx, key, file, "video/mp4")
		closeErr := file.Close()
		if storeErr != nil {
			return nil, fmt.Errorf("store browser video preview: %w", storeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close browser video preview: %w", closeErr)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifacts = append(artifacts, map[string]any{
			"type": mediaPreviewArtifactType, "object_key": storedKey, "media_type": "video/mp4", "origin": "ffmpeg",
		})
	}
	for _, frame := range prepared.Keyframes {
		file, err := os.Open(frame.Path)
		if err != nil {
			return nil, fmt.Errorf("open keyframe %s: %w", frame.ID, err)
		}
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/media/keyframes/"+frame.ID+".jpg")
		storedKey, storeErr := p.storage.PutObject(ctx, key, file, "image/jpeg")
		closeErr := file.Close()
		if storeErr != nil {
			return nil, fmt.Errorf("store keyframe %s: %w", frame.ID, storeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close keyframe %s: %w", frame.ID, closeErr)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifacts = append(artifacts, map[string]any{
			"type": "media_keyframe", "object_key": storedKey, "media_type": "image/jpeg", "origin": "ffmpeg",
			"frame_id": frame.ID, "scene_id": frame.SceneID, "timestamp_ms": frame.TimestampMS,
			"timeline": map[string]any{"start_ms": frame.StartMS, "end_ms": frame.EndMS},
		})
	}
	framesByScene := make(map[string][]knowledgebiz.PreparedKeyframe, len(prepared.Scenes))
	for _, frame := range prepared.Keyframes {
		framesByScene[frame.SceneID] = append(framesByScene[frame.SceneID], frame)
	}
	for _, scene := range prepared.Scenes {
		frames := framesByScene[scene.ID]
		if len(frames) == 0 {
			continue
		}
		payload, frameIDs, timestamps, err := renderSceneFrameSheet(frames)
		if err != nil {
			return nil, fmt.Errorf("render scene %s frame set: %w", scene.ID, err)
		}
		key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/media/scenes/"+scene.ID+".jpg")
		storedKey, err := p.storage.PutObject(ctx, key, bytes.NewReader(payload), "image/jpeg")
		if err != nil {
			return nil, fmt.Errorf("store scene %s frame set: %w", scene.ID, err)
		}
		if storedKey == "" {
			storedKey = key
		}
		artifacts = append(artifacts, map[string]any{
			"type": mediaSceneFramesArtifactType, "object_key": storedKey, "media_type": "image/jpeg",
			"origin": "mindcore_videorag", "scene_id": scene.ID, "frame_ids": frameIDs,
			"frame_timestamps_ms": timestamps, "timeline": map[string]any{"start_ms": scene.StartMS, "end_ms": scene.EndMS},
		})
	}
	manifest, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode media manifest: %w", err)
	}
	key := p.storage.GenerateObjectKey(item.TenantID, item.KnowledgeID, item.ID, "parsed/media/manifest.json")
	storedKey, err := p.storage.PutObject(ctx, key, strings.NewReader(string(manifest)), "application/json")
	if err != nil {
		return nil, fmt.Errorf("store media manifest: %w", err)
	}
	if storedKey == "" {
		storedKey = key
	}
	artifacts = append(artifacts, map[string]any{
		"type": mediaManifestArtifactType, "object_key": storedKey, "media_type": "application/json",
		"fingerprints": cloneKnowledgeMap(fingerprints),
	})
	return artifacts, nil
}

func mediaStageFingerprints(item *ent.KnowledgeItem, knowledgePO *ent.Knowledge, config map[string]any) map[string]any {
	prepare := stableJSONHash([]any{"media_prepare_v3", item.ContentHash, item.SizeBytes, config["scene_detection"], config["scene_threshold"], config["max_keyframes_per_scene"]})
	return map[string]any{
		"media_prepare": prepare,
		"asr":           stableJSONHash([]any{"asr_v1", prepare, knowledgePO.ModelBindings["asr"], config["language"], config["diarization"], config["max_shard_duration_ms"], config["shard_overlap_ms"]}),
		"audio_event":   stableJSONHash([]any{"audio_event_v1", prepare, knowledgePO.ModelBindings["audio_event"], config["audio_events"]}),
		"vision":        stableJSONHash([]any{"vision_v1", prepare, knowledgePO.ModelBindings["vision"], config["vision_caption"]}),
		"media_vector":  stableJSONHash([]any{"media_vector_v1", prepare, knowledgePO.ModelBindings["multimodal_embedding"], config["multimodal_index"]}),
	}
}

func (p *knowledgeIngestionProcessor) loadCachedMediaSource(ctx context.Context, item *ent.KnowledgeItem, mediaConfig, expectedFingerprints map[string]any) (loadedKnowledgeSource, bool) {
	if p.storage == nil {
		return loadedKnowledgeSource{}, false
	}
	var manifest map[string]any
	mediaArtifacts := make([]map[string]any, 0, len(item.Artifacts))
	for _, artifact := range item.Artifacts {
		switch knowledgeString(artifact["type"]) {
		case "media_audio", mediaPreviewArtifactType, mediaManifestArtifactType, "media_keyframe", mediaSceneFramesArtifactType:
			mediaArtifacts = append(mediaArtifacts, cloneKnowledgeMap(artifact))
		}
		if knowledgeString(artifact["type"]) == mediaManifestArtifactType {
			manifest = artifact
		}
	}
	if manifest == nil || !mediaFingerprintSubsetEqual(knowledgeMap(manifest["fingerprints"]), expectedFingerprints, "media_prepare", "asr", "audio_event", "vision") {
		return loadedKnowledgeSource{}, false
	}
	objectKey := knowledgeString(manifest["object_key"])
	if objectKey == "" {
		return loadedKnowledgeSource{}, false
	}
	reader, err := p.storage.GetObject(ctx, objectKey)
	if err != nil {
		return loadedKnowledgeSource{}, false
	}
	defer reader.Close()
	var result knowledgebiz.MediaParseResult
	if err := json.NewDecoder(reader).Decode(&result); err != nil || result.Validate() != nil {
		return loadedKnowledgeSource{}, false
	}
	blocks := mediaSegmentsToBlocks(
		result.Segments,
		knowledgeInt64WithFallback(mediaConfig["retrieval_window_ms"], 30_000),
		800,
		mediaArtifacts,
	)
	if len(blocks) == 0 {
		return loadedKnowledgeSource{}, false
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, block.Content)
	}
	return loadedKnowledgeSource{Content: strings.Join(parts, "\n\n"), Blocks: blocks}, true
}

func mediaFingerprintSubsetEqual(left, right map[string]any, keys ...string) bool {
	for _, key := range keys {
		if knowledgeString(left[key]) == "" || knowledgeString(left[key]) != knowledgeString(right[key]) {
			return false
		}
	}
	return true
}

// refreshCachedAudioEventSource reruns only the optional non-speech audio stage.
// The standardized audio, ASR transcript, scene split and visual captions remain
// reusable because their fingerprints are required to match before this path is
// selected.
func (p *knowledgeIngestionProcessor) refreshCachedAudioEventSource(ctx context.Context, item *ent.KnowledgeItem, knowledgePO *ent.Knowledge, mediaConfig, expectedFingerprints map[string]any) (loadedKnowledgeSource, bool) {
	if p.storage == nil {
		return loadedKnowledgeSource{}, false
	}
	var manifest map[string]any
	var audioArtifact map[string]any
	mediaArtifacts := make([]map[string]any, 0, len(item.Artifacts))
	for _, artifact := range item.Artifacts {
		switch knowledgeString(artifact["type"]) {
		case mediaManifestArtifactType:
			manifest = artifact
			mediaArtifacts = append(mediaArtifacts, artifact)
		case "media_audio":
			audioArtifact = artifact
			mediaArtifacts = append(mediaArtifacts, artifact)
		case mediaPreviewArtifactType, "media_keyframe", mediaSceneFramesArtifactType:
			mediaArtifacts = append(mediaArtifacts, artifact)
		}
	}
	if manifest == nil {
		return loadedKnowledgeSource{}, false
	}
	actual := knowledgeMap(manifest["fingerprints"])
	if !mediaFingerprintSubsetEqual(actual, expectedFingerprints, "media_prepare", "asr", "vision") || knowledgeString(actual["audio_event"]) == knowledgeString(expectedFingerprints["audio_event"]) {
		return loadedKnowledgeSource{}, false
	}
	objectKey := knowledgeString(manifest["object_key"])
	if objectKey == "" {
		return loadedKnowledgeSource{}, false
	}
	reader, err := p.storage.GetObject(ctx, objectKey)
	if err != nil {
		return loadedKnowledgeSource{}, false
	}
	var result knowledgebiz.MediaParseResult
	decodeErr := json.NewDecoder(reader).Decode(&result)
	_ = reader.Close()
	if decodeErr != nil || result.Validate() != nil {
		return loadedKnowledgeSource{}, false
	}

	base := result.Segments
	if result.Media.HasVideo {
		base = result.SourceSegments
	}
	filtered := make([]knowledgebiz.MediaSegment, 0, len(base))
	for _, segment := range base {
		if segment.Kind != knowledgebiz.MediaSegmentAudioEvent {
			filtered = append(filtered, segment)
		}
	}
	base = filtered
	if boolFromKnowledgeValue(mediaConfig["audio_events"]) && result.Media.HasAudio {
		if p.mediaParser == nil || audioArtifact == nil {
			return loadedKnowledgeSource{}, false
		}
		binding := knowledgeString(knowledgePO.ModelBindings["audio_event"])
		if binding == "" {
			return loadedKnowledgeSource{}, false
		}
		path, cleanup, materializeErr := p.materializeMediaArtifact(ctx, audioArtifact)
		if materializeErr != nil {
			return loadedKnowledgeSource{}, false
		}
		events, eventErr := p.mediaParser.DetectAudioEventsFile(ctx, item.TenantID, binding, path, result.Media.DurationMS)
		cleanup()
		if eventErr != nil {
			return loadedKnowledgeSource{}, false
		}
		base = append(base, events.Segments...)
		result.Warnings = append(result.Warnings, events.Warnings...)
	}
	sortMediaSegments(base)

	if result.Media.HasVideo {
		prepared := &knowledgebiz.PreparedMedia{Media: result.Media}
		captions := make(map[string]string)
		for _, segment := range result.Segments {
			switch segment.Kind {
			case knowledgebiz.MediaSegmentVideoScene:
				segment.Content = ""
				prepared.Scenes = append(prepared.Scenes, segment)
			case knowledgebiz.MediaSegmentKeyframe:
				captions[segment.ID] = segment.Content
			}
		}
		for _, artifact := range mediaArtifacts {
			if knowledgeString(artifact["type"]) != "media_keyframe" {
				continue
			}
			timeline := knowledgeMap(artifact["timeline"])
			prepared.Keyframes = append(prepared.Keyframes, knowledgebiz.PreparedKeyframe{
				ID: knowledgeString(artifact["frame_id"]), SceneID: knowledgeString(artifact["scene_id"]),
				TimestampMS: knowledgeInt64(artifact["timestamp_ms"]), StartMS: knowledgeInt64(timeline["start_ms"]), EndMS: knowledgeInt64(timeline["end_ms"]),
			})
		}
		if len(prepared.Scenes) == 0 {
			return loadedKnowledgeSource{}, false
		}
		result.SourceSegments = append([]knowledgebiz.MediaSegment(nil), base...)
		result.Segments = fuseVideoSemanticSegments(prepared, base, captions)
	} else {
		result.Segments = base
	}
	if err := result.Validate(); err != nil {
		return loadedKnowledgeSource{}, false
	}
	payload, err := json.Marshal(&result)
	if err != nil {
		return loadedKnowledgeSource{}, false
	}
	if _, err := p.storage.PutObject(ctx, objectKey, strings.NewReader(string(payload)), "application/json"); err != nil {
		return loadedKnowledgeSource{}, false
	}
	manifest["fingerprints"] = cloneKnowledgeMap(expectedFingerprints)
	if p.repo != nil {
		if _, err := p.repo.UpdateItem(ctx, item); err != nil {
			return loadedKnowledgeSource{}, false
		}
	}
	blocks := mediaSegmentsToBlocks(
		result.Segments,
		knowledgeInt64WithFallback(mediaConfig["retrieval_window_ms"], 30_000),
		int(knowledgeInt64WithFallback(knowledgePO.ProcessingConfig["chunk_size"], 800)),
		mediaArtifacts,
	)
	if len(blocks) == 0 {
		return loadedKnowledgeSource{}, false
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, block.Content)
	}
	return loadedKnowledgeSource{Content: strings.Join(parts, "\n\n"), Blocks: blocks}, true
}

func (p *knowledgeIngestionProcessor) refreshCachedVisionSource(ctx context.Context, item *ent.KnowledgeItem, knowledgePO *ent.Knowledge, mediaConfig, expectedFingerprints map[string]any) (loadedKnowledgeSource, bool) {
	if p.storage == nil {
		return loadedKnowledgeSource{}, false
	}
	var manifest map[string]any
	mediaArtifacts := make([]map[string]any, 0, len(item.Artifacts))
	for _, artifact := range item.Artifacts {
		if knowledgeString(artifact["type"]) == mediaManifestArtifactType {
			manifest = artifact
		}
		switch knowledgeString(artifact["type"]) {
		case "media_audio", mediaPreviewArtifactType, mediaManifestArtifactType, "media_keyframe", mediaSceneFramesArtifactType:
			mediaArtifacts = append(mediaArtifacts, artifact)
		}
	}
	if manifest == nil {
		return loadedKnowledgeSource{}, false
	}
	actual := knowledgeMap(manifest["fingerprints"])
	if !mediaFingerprintSubsetEqual(actual, expectedFingerprints, "media_prepare", "asr", "audio_event") || knowledgeString(actual["vision"]) == knowledgeString(expectedFingerprints["vision"]) {
		return loadedKnowledgeSource{}, false
	}
	reader, err := p.storage.GetObject(ctx, knowledgeString(manifest["object_key"]))
	if err != nil {
		return loadedKnowledgeSource{}, false
	}
	var result knowledgebiz.MediaParseResult
	decodeErr := json.NewDecoder(reader).Decode(&result)
	_ = reader.Close()
	if decodeErr != nil || !result.Media.HasVideo {
		return loadedKnowledgeSource{}, false
	}
	prepared := &knowledgebiz.PreparedMedia{Media: result.Media}
	for _, segment := range result.Segments {
		if segment.Kind == knowledgebiz.MediaSegmentVideoScene {
			segment.Content = ""
			prepared.Scenes = append(prepared.Scenes, segment)
		}
	}
	cleanups := make([]func(), 0)
	defer func() {
		for _, cleanup := range cleanups {
			cleanup()
		}
	}()
	for _, artifact := range mediaArtifacts {
		if knowledgeString(artifact["type"]) != "media_keyframe" {
			continue
		}
		path, cleanup, materializeErr := p.materializeMediaArtifact(ctx, artifact)
		if materializeErr != nil {
			return loadedKnowledgeSource{}, false
		}
		cleanups = append(cleanups, cleanup)
		timeline := knowledgeMap(artifact["timeline"])
		prepared.Keyframes = append(prepared.Keyframes, knowledgebiz.PreparedKeyframe{
			ID: knowledgeString(artifact["frame_id"]), SceneID: knowledgeString(artifact["scene_id"]), Path: path,
			TimestampMS: knowledgeInt64(artifact["timestamp_ms"]),
			StartMS:     knowledgeInt64(timeline["start_ms"]), EndMS: knowledgeInt64(timeline["end_ms"]),
		})
	}
	if len(prepared.Scenes) == 0 || len(prepared.Keyframes) == 0 {
		return loadedKnowledgeSource{}, false
	}
	captions := make(map[string]string, len(prepared.Keyframes))
	if boolFromKnowledgeValue(mediaConfig["vision_caption"]) {
		if p.vision == nil {
			return loadedKnowledgeSource{}, false
		}
		binding := knowledgeString(knowledgePO.ModelBindings["vision"])
		for _, frame := range prepared.Keyframes {
			caption, captionErr := p.vision.CaptionImage(ctx, item.TenantID, binding, frame.Path, "image/jpeg")
			if captionErr != nil {
				return loadedKnowledgeSource{}, false
			}
			captions[frame.ID] = caption
		}
	}
	result.Segments = fuseVideoSemanticSegments(prepared, result.SourceSegments, captions)
	if err := result.Validate(); err != nil {
		return loadedKnowledgeSource{}, false
	}
	payload, err := json.Marshal(&result)
	if err != nil {
		return loadedKnowledgeSource{}, false
	}
	objectKey := knowledgeString(manifest["object_key"])
	if _, err := p.storage.PutObject(ctx, objectKey, strings.NewReader(string(payload)), "application/json"); err != nil {
		return loadedKnowledgeSource{}, false
	}
	manifest["fingerprints"] = cloneKnowledgeMap(expectedFingerprints)
	if p.repo != nil {
		if _, err := p.repo.UpdateItem(ctx, item); err != nil {
			return loadedKnowledgeSource{}, false
		}
	}
	blocks := mediaSegmentsToBlocks(result.Segments, knowledgeInt64WithFallback(mediaConfig["retrieval_window_ms"], 30_000), 800, mediaArtifacts)
	if len(blocks) == 0 {
		return loadedKnowledgeSource{}, false
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, block.Content)
	}
	return loadedKnowledgeSource{Content: strings.Join(parts, "\n\n"), Blocks: blocks}, true
}

func replaceMediaArtifacts(existing, parsed []map[string]any) []map[string]any {
	result := make([]map[string]any, 0, len(existing)+len(parsed))
	for _, artifact := range existing {
		switch knowledgeString(artifact["type"]) {
		case "media_audio", mediaPreviewArtifactType, mediaManifestArtifactType, "media_keyframe", mediaSceneFramesArtifactType:
			continue
		default:
			result = append(result, artifact)
		}
	}
	return append(result, parsed...)
}

func knowledgeInt64WithFallback(value any, fallback int64) int64 {
	result := knowledgeInt64(value)
	if result <= 0 {
		return fallback
	}
	return result
}

func knowledgeMediaFloat(value any) float64 {
	switch number := value.(type) {
	case float64:
		return number
	case float32:
		return float64(number)
	case int:
		return float64(number)
	case int64:
		return float64(number)
	default:
		return 0
	}
}

func sortMediaSegments(segments []knowledgebiz.MediaSegment) {
	sort.SliceStable(segments, func(i, j int) bool {
		if segments[i].StartMS != segments[j].StartMS {
			return segments[i].StartMS < segments[j].StartMS
		}
		if segments[i].EndMS != segments[j].EndMS {
			return segments[i].EndMS < segments[j].EndMS
		}
		return segments[i].ID < segments[j].ID
	})
}

func normalizedMediaText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, strings.TrimSpace(value))
}

func mediaIntervalsOverlap(left, right knowledgebiz.MediaSegment) bool {
	return left.StartMS < right.EndMS && right.StartMS < left.EndMS
}

func mediaSegmentConfidence(segment knowledgebiz.MediaSegment) float64 {
	if segment.Confidence == nil {
		return 0
	}
	return *segment.Confidence
}

func appendUniqueString(values []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return values
	}
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func mediaSegmentContent(segment knowledgebiz.MediaSegment) string {
	content := strings.TrimSpace(segment.Content)
	switch segment.Kind {
	case knowledgebiz.MediaSegmentTranscript:
		if segment.SpeakerID != "" {
			return fmt.Sprintf("[%s] %s", segment.SpeakerID, content)
		}
	case knowledgebiz.MediaSegmentAudioEvent:
		if label := knowledgeString(segment.Metadata["label"]); label != "" {
			return fmt.Sprintf("[audio_event:%s] %s", label, content)
		}
	}
	return content
}

func mediaKnowledgeBlockKind(segment knowledgebiz.MediaSegment) string {
	switch segment.Kind {
	case knowledgebiz.MediaSegmentVideoScene:
		return "video_scene"
	case knowledgebiz.MediaSegmentKeyframe:
		return "keyframe"
	default:
		return "audio_segment"
	}
}

func mediaSegmentModality(segment knowledgebiz.MediaSegment) string {
	switch segment.Kind {
	case knowledgebiz.MediaSegmentTranscript, knowledgebiz.MediaSegmentAudioEvent:
		return "audio"
	case knowledgebiz.MediaSegmentKeyframe:
		return "image"
	default:
		return "video"
	}
}

type mediaArtifactSelection struct {
	artifact      map[string]any
	modality      string
	inputModality string
	startMS       int64
	endMS         int64
}

func (p *knowledgeIngestionProcessor) indexMediaVector(ctx context.Context, knowledgePO *ent.Knowledge, item *ent.KnowledgeItem, current *ent.Chunk, fingerprint string, metadata map[string]any) error {
	if p.media == nil || p.mediaVectors == nil || p.storage == nil {
		return fmt.Errorf("media vector runtime is not configured")
	}
	binding := knowledgeString(knowledgePO.ModelBindings["multimodal_embedding"])
	if binding == "" {
		return fmt.Errorf("media multimodal index is enabled but model_bindings.multimodal_embedding is empty")
	}
	selection, ok := selectChunkMediaArtifact(current)
	if !ok {
		return fmt.Errorf("chunk %d has no media artifact for multimodal indexing", current.ID)
	}
	path, cleanup, err := p.materializeMediaArtifact(ctx, selection.artifact)
	if err != nil {
		return err
	}
	defer cleanup()
	var embedding knowledgeinfra.MediaEmbedding
	if selection.startMS >= 0 && selection.endMS > selection.startMS {
		embedding, err = p.media.EmbedFileRange(ctx, current.TenantID, binding, selection.inputModality, path, selection.startMS, selection.endMS)
	} else {
		embedding, err = p.media.EmbedFile(ctx, current.TenantID, binding, selection.inputModality, path)
	}
	if err != nil {
		return fmt.Errorf("embed %s contribution for chunk %d: %w", selection.modality, current.ID, err)
	}
	pointMetadata := cloneKnowledgeMap(metadata)
	pointMetadata["modality"] = selection.modality
	return p.mediaVectors.UpsertMedia(ctx, current.TenantID, current.KnowledgeID, []knowledgeinfra.MediaVectorPoint{{
		IDSeed:  fmt.Sprintf("chunk:%d:%s:%s", current.ID, selection.modality, fingerprint),
		ChunkID: current.ID, ItemID: item.ID, Modality: selection.modality,
		Vector: embedding.Vector, CapabilityID: embedding.CapabilityID,
		TokenCount: current.TokenCount, Metadata: pointMetadata,
	}})
}

func selectChunkMediaArtifact(current *ent.Chunk) (mediaArtifactSelection, bool) {
	if current == nil {
		return mediaArtifactSelection{}, false
	}
	switch current.Kind {
	case chunk.KindAudioSegment:
		for _, artifact := range current.Artifacts {
			if knowledgeString(artifact["type"]) == "media_audio" {
				timeline := knowledgeMap(current.Locator["timeline"])
				return mediaArtifactSelection{
					artifact: artifact, modality: "audio", inputModality: "audio",
					startMS: knowledgeInt64(timeline["start_ms"]), endMS: knowledgeInt64(timeline["end_ms"]),
				}, true
			}
		}
	case chunk.KindKeyframe:
		frameID := knowledgeString(current.Metadata["frame_id"])
		for _, artifact := range current.Artifacts {
			if knowledgeString(artifact["type"]) == "media_keyframe" && (frameID == "" || knowledgeString(artifact["frame_id"]) == frameID) {
				return mediaArtifactSelection{artifact: artifact, modality: "image", inputModality: "image", startMS: -1, endMS: -1}, true
			}
		}
	case chunk.KindVideoScene:
		sceneID := knowledgeString(current.Metadata["scene_id"])
		for _, artifact := range current.Artifacts {
			if knowledgeString(artifact["type"]) == mediaSceneFramesArtifactType && (sceneID == "" || knowledgeString(artifact["scene_id"]) == sceneID) {
				return mediaArtifactSelection{artifact: artifact, modality: "video", inputModality: "image", startMS: -1, endMS: -1}, true
			}
		}
	}
	return mediaArtifactSelection{}, false
}

func renderSceneFrameSheet(frames []knowledgebiz.PreparedKeyframe) ([]byte, []string, []int64, error) {
	const tileWidth, tileHeight, maxColumns = 320, 180, 3
	if len(frames) == 0 {
		return nil, nil, nil, fmt.Errorf("frame set is empty")
	}
	ordered := append([]knowledgebiz.PreparedKeyframe(nil), frames...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].TimestampMS < ordered[j].TimestampMS })
	columns := min(len(ordered), maxColumns)
	rows := (len(ordered) + columns - 1) / columns
	canvas := image.NewRGBA(image.Rect(0, 0, columns*tileWidth, rows*tileHeight))
	frameIDs := make([]string, 0, len(ordered))
	timestamps := make([]int64, 0, len(ordered))
	for index, frame := range ordered {
		file, err := os.Open(frame.Path)
		if err != nil {
			return nil, nil, nil, err
		}
		decoded, _, decodeErr := image.Decode(file)
		closeErr := file.Close()
		if decodeErr != nil {
			return nil, nil, nil, decodeErr
		}
		if closeErr != nil {
			return nil, nil, nil, closeErr
		}
		tile := image.Rect((index%columns)*tileWidth, (index/columns)*tileHeight, (index%columns+1)*tileWidth, (index/columns+1)*tileHeight)
		destination := fitSceneFrameRect(tile, decoded.Bounds())
		xdraw.CatmullRom.Scale(canvas, destination, decoded, decoded.Bounds(), xdraw.Over, nil)
		frameIDs = append(frameIDs, frame.ID)
		timestamps = append(timestamps, frame.TimestampMS)
	}
	var output bytes.Buffer
	if err := jpeg.Encode(&output, canvas, &jpeg.Options{Quality: 88}); err != nil {
		return nil, nil, nil, err
	}
	return output.Bytes(), frameIDs, timestamps, nil
}

func fitSceneFrameRect(tile, source image.Rectangle) image.Rectangle {
	if source.Dx() <= 0 || source.Dy() <= 0 {
		return tile
	}
	width, height := tile.Dx(), tile.Dy()
	if source.Dx()*height > source.Dy()*width {
		height = max(1, source.Dy()*width/source.Dx())
	} else {
		width = max(1, source.Dx()*height/source.Dy())
	}
	left := tile.Min.X + (tile.Dx()-width)/2
	top := tile.Min.Y + (tile.Dy()-height)/2
	return image.Rect(left, top, left+width, top+height)
}

func (p *knowledgeIngestionProcessor) materializeMediaArtifact(ctx context.Context, artifact map[string]any) (string, func(), error) {
	return materializeKnowledgeMediaArtifact(ctx, p.storage, artifact)
}

func materializeKnowledgeMediaArtifact(ctx context.Context, storage knowledgebiz.S3Uploader, artifact map[string]any) (string, func(), error) {
	if storage == nil {
		return "", func() {}, fmt.Errorf("media artifact storage is not configured")
	}
	objectKey := knowledgeString(artifact["object_key"])
	if objectKey == "" {
		return "", func() {}, fmt.Errorf("media artifact object_key is empty")
	}
	reader, err := storage.GetObject(ctx, objectKey)
	if err != nil {
		return "", func() {}, fmt.Errorf("open media artifact %q: %w", objectKey, err)
	}
	defer reader.Close()
	extension := ".bin"
	switch knowledgeString(artifact["media_type"]) {
	case "audio/flac":
		extension = ".flac"
	case "image/jpeg":
		extension = ".jpg"
	}
	file, err := os.CreateTemp("", "mindcore-media-vector-*"+extension)
	if err != nil {
		return "", func() {}, fmt.Errorf("create media vector input: %w", err)
	}
	path := file.Name()
	cleanup := func() { _ = os.Remove(path) }
	written, copyErr := io.Copy(file, io.LimitReader(reader, (4<<30)+1))
	closeErr := file.Close()
	if copyErr != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("materialize media vector input: %w", copyErr)
	}
	if closeErr != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("close media vector input: %w", closeErr)
	}
	if written == 0 || written > 4<<30 {
		cleanup()
		return "", func() {}, fmt.Errorf("media vector input size is invalid")
	}
	return filepath.Clean(path), cleanup, nil
}
