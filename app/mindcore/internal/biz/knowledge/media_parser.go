package knowledge

import (
	"context"
	"fmt"
	"io"
	"strings"
)

// MediaSegmentKind is MindCore's provider-neutral semantic media taxonomy.
// Technical input shards are deliberately excluded.
type MediaSegmentKind string

const (
	MediaSegmentTranscript MediaSegmentKind = "transcript"
	MediaSegmentVideoScene MediaSegmentKind = "video_scene"
	MediaSegmentKeyframe   MediaSegmentKind = "keyframe"
	MediaSegmentAudioEvent MediaSegmentKind = "audio_event"
)

// MediaInfo is produced by container probing before inference starts.
type MediaInfo struct {
	Format     string         `json:"format,omitempty"`
	DurationMS int64          `json:"duration_ms"`
	HasAudio   bool           `json:"has_audio"`
	HasVideo   bool           `json:"has_video"`
	Audio      map[string]any `json:"audio,omitempty"`
	Video      map[string]any `json:"video,omitempty"`
}

// MediaSegment is a semantic result on the original asset's absolute
// millisecond timeline. SpeakerID is anonymous and stable only within an item.
type MediaSegment struct {
	ID               string           `json:"id"`
	Kind             MediaSegmentKind `json:"kind"`
	StartMS          int64            `json:"start_ms"`
	EndMS            int64            `json:"end_ms"`
	Content          string           `json:"content,omitempty"`
	EmbeddingContent string           `json:"embedding_content,omitempty"`
	SpeakerID        string           `json:"speaker_id,omitempty"`
	Language         string           `json:"language,omitempty"`
	Confidence       *float64         `json:"confidence,omitempty"`
	Metadata         map[string]any   `json:"metadata,omitempty"`
	ArtifactIndexes  []int            `json:"artifact_indexes,omitempty"`
}

// MediaArtifact is either inline output waiting for object storage or a
// reference to an existing object. It must never contain both sources.
type MediaArtifact struct {
	Index     int            `json:"index"`
	Name      string         `json:"name"`
	MediaType string         `json:"media_type"`
	Origin    string         `json:"origin"`
	Content   []byte         `json:"-"`
	ObjectKey string         `json:"object_key,omitempty"`
	StartMS   *int64         `json:"start_ms,omitempty"`
	EndMS     *int64         `json:"end_ms,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// MediaParseResult is the canonical boundary between provider-specific media
// processing and the existing knowledge chunk/index pipeline.
type MediaParseResult struct {
	Parser   string         `json:"parser"`
	Format   string         `json:"format"`
	Media    MediaInfo      `json:"media"`
	Segments []MediaSegment `json:"segments,omitempty"`
	// SourceSegments retains normalized ASR/event evidence before video scene
	// fusion so a vision-only reprocess never needs to repeat ASR.
	SourceSegments []MediaSegment  `json:"source_segments,omitempty"`
	Artifacts      []MediaArtifact `json:"artifacts,omitempty"`
	Metadata       map[string]any  `json:"metadata,omitempty"`
	Warnings       []string        `json:"warnings,omitempty"`
}

func (r *MediaParseResult) Validate() error {
	if r == nil {
		return fmt.Errorf("media parser returned an empty result")
	}
	if strings.TrimSpace(r.Parser) == "" {
		return fmt.Errorf("media parser identity is required")
	}
	if r.Media.DurationMS <= 0 {
		return fmt.Errorf("media duration must be positive")
	}
	if !r.Media.HasAudio && !r.Media.HasVideo {
		return fmt.Errorf("media must contain an audio or video track")
	}
	artifactIndexes := make(map[int]struct{}, len(r.Artifacts))
	for index := range r.Artifacts {
		artifact := &r.Artifacts[index]
		if artifact.Index < 0 {
			return fmt.Errorf("media artifact index must not be negative")
		}
		if _, exists := artifactIndexes[artifact.Index]; exists {
			return fmt.Errorf("duplicate media artifact index %d", artifact.Index)
		}
		artifactIndexes[artifact.Index] = struct{}{}
		if strings.TrimSpace(artifact.Name) == "" || strings.TrimSpace(artifact.MediaType) == "" {
			return fmt.Errorf("media artifact %d requires name and media_type", artifact.Index)
		}
		if len(artifact.Content) > 0 && strings.TrimSpace(artifact.ObjectKey) != "" {
			return fmt.Errorf("media artifact %d cannot contain both content and object_key", artifact.Index)
		}
		if len(artifact.Content) == 0 && strings.TrimSpace(artifact.ObjectKey) == "" {
			return fmt.Errorf("media artifact %d requires content or object_key", artifact.Index)
		}
		if artifact.StartMS != nil || artifact.EndMS != nil {
			if artifact.StartMS == nil || artifact.EndMS == nil {
				return fmt.Errorf("media artifact %d timeline requires both start_ms and end_ms", artifact.Index)
			}
			if err := validateMediaTimeline(*artifact.StartMS, *artifact.EndMS, r.Media.DurationMS); err != nil {
				return fmt.Errorf("media artifact %d: %w", artifact.Index, err)
			}
		}
	}

	segmentIDs := make(map[string]struct{}, len(r.Segments))
	for index := range r.Segments {
		segment := &r.Segments[index]
		segment.ID = strings.TrimSpace(segment.ID)
		if segment.ID == "" {
			return fmt.Errorf("media segment %d requires id", index)
		}
		if _, exists := segmentIDs[segment.ID]; exists {
			return fmt.Errorf("duplicate media segment id %q", segment.ID)
		}
		segmentIDs[segment.ID] = struct{}{}
		if !validMediaSegmentKind(segment.Kind) {
			return fmt.Errorf("media segment %q has unsupported kind %q", segment.ID, segment.Kind)
		}
		if err := validateMediaTimeline(segment.StartMS, segment.EndMS, r.Media.DurationMS); err != nil {
			return fmt.Errorf("media segment %q: %w", segment.ID, err)
		}
		if segment.Confidence != nil && (*segment.Confidence < 0 || *segment.Confidence > 1) {
			return fmt.Errorf("media segment %q confidence must be between 0 and 1", segment.ID)
		}
		for _, artifactIndex := range segment.ArtifactIndexes {
			if _, exists := artifactIndexes[artifactIndex]; !exists {
				return fmt.Errorf("media segment %q references unknown artifact %d", segment.ID, artifactIndex)
			}
		}
	}
	for index, segment := range r.SourceSegments {
		if !validMediaSegmentKind(segment.Kind) {
			return fmt.Errorf("media source segment %d has unsupported kind %q", index, segment.Kind)
		}
		if err := validateMediaTimeline(segment.StartMS, segment.EndMS, r.Media.DurationMS); err != nil {
			return fmt.Errorf("media source segment %q: %w", segment.ID, err)
		}
	}
	return nil
}

func validMediaSegmentKind(kind MediaSegmentKind) bool {
	switch kind {
	case MediaSegmentTranscript, MediaSegmentVideoScene, MediaSegmentKeyframe, MediaSegmentAudioEvent:
		return true
	default:
		return false
	}
}

func validateMediaTimeline(startMS, endMS, durationMS int64) error {
	if startMS < 0 {
		return fmt.Errorf("start_ms must not be negative")
	}
	if endMS <= startMS {
		return fmt.Errorf("end_ms must be greater than start_ms")
	}
	if endMS > durationMS {
		return fmt.Errorf("end_ms exceeds media duration")
	}
	return nil
}

type MediaPrepareRequest struct {
	Filename             string
	MimeType             string
	Size                 int64
	Source               io.Reader
	MaxShardDurationMS   int64
	ShardOverlapMS       int64
	SceneDetection       bool
	SceneThreshold       float64
	MaxKeyframesPerScene int
}

// MediaTechnicalShard exists only to satisfy model input limits. OffsetMS is
// added to provider-relative results before they enter MediaParseResult.
type MediaTechnicalShard struct {
	Path       string
	OffsetMS   int64
	DurationMS int64
}

type PreparedKeyframe struct {
	ID          string
	SceneID     string
	Path        string
	TimestampMS int64
	StartMS     int64
	EndMS       int64
}

type PreparedMedia struct {
	Media       MediaInfo
	SourcePath  string
	AudioPath   string
	PreviewPath string
	Shards      []MediaTechnicalShard
	Scenes      []MediaSegment
	Keyframes   []PreparedKeyframe
	Artifacts   []MediaArtifact
	Cleanup     func() error
}

type MediaPreparer interface {
	Prepare(context.Context, MediaPrepareRequest) (*PreparedMedia, error)
}
