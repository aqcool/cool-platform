package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
)

type FFmpegPreparer struct {
	config parserConfig
}

var ffmpegSceneTimePattern = regexp.MustCompile(`pts_time:([0-9]+(?:\.[0-9]+)?)`)

func NewFFmpegPreparer(runtime *conf.KnowledgeRuntime) *FFmpegPreparer {
	return &FFmpegPreparer{config: normalizedConfig(runtime)}
}

type ffprobeResult struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		CodecType  string `json:"codec_type"`
		CodecName  string `json:"codec_name"`
		Duration   string `json:"duration"`
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		FrameRate  string `json:"avg_frame_rate"`
	} `json:"streams"`
}

func (p *FFmpegPreparer) Prepare(ctx context.Context, request knowledgebiz.MediaPrepareRequest) (_ *knowledgebiz.PreparedMedia, err error) {
	if request.Source == nil {
		return nil, fmt.Errorf("media source is required")
	}
	if request.Size > p.config.maxSource {
		return nil, fmt.Errorf("media source exceeds %d bytes", p.config.maxSource)
	}
	if request.MaxShardDurationMS < 0 || request.ShardOverlapMS < 0 || (request.MaxShardDurationMS > 0 && request.ShardOverlapMS >= request.MaxShardDurationMS) {
		return nil, fmt.Errorf("invalid media shard duration or overlap")
	}
	workDir, err := os.MkdirTemp(p.config.temporary, "mindcore-media-")
	if err != nil {
		return nil, fmt.Errorf("create media working directory: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(workDir)
		}
	}()

	ext := safeMediaExtension(request.Filename)
	sourcePath := filepath.Join(workDir, "source"+ext)
	if err := writeBoundedMediaSource(sourcePath, request.Source, p.config.maxSource); err != nil {
		return nil, err
	}
	info, err := p.probe(ctx, sourcePath)
	if err != nil {
		return nil, err
	}
	prepared := &knowledgebiz.PreparedMedia{Media: info, SourcePath: sourcePath}
	if info.HasAudio {
		prepared.AudioPath = filepath.Join(workDir, "audio.flac")
		if err := p.run(ctx, p.config.ffmpeg, "-hide_banner", "-loglevel", "error", "-nostdin", "-i", sourcePath, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "flac", prepared.AudioPath); err != nil {
			return nil, fmt.Errorf("extract standard audio: %w", err)
		}
		prepared.Shards, err = p.createAudioShards(ctx, workDir, prepared.AudioPath, info.DurationMS, request.MaxShardDurationMS, request.ShardOverlapMS)
		if err != nil {
			return nil, err
		}
	}
	if info.HasVideo {
		prepared.PreviewPath = filepath.Join(workDir, "preview.mp4")
		if err := p.run(ctx, p.config.ffmpeg,
			"-hide_banner", "-loglevel", "error", "-nostdin", "-i", sourcePath,
			"-map", "0:v:0", "-map", "0:a:0?",
			"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "128k", "-movflags", "+faststart", prepared.PreviewPath,
		); err != nil {
			return nil, fmt.Errorf("create browser video preview: %w", err)
		}
		prepared.Scenes, err = p.prepareVideoScenes(ctx, sourcePath, info.DurationMS, request.SceneDetection, request.SceneThreshold)
		if err != nil {
			return nil, err
		}
		if request.MaxKeyframesPerScene > 0 {
			prepared.Keyframes, err = p.extractKeyframes(ctx, workDir, sourcePath, prepared.Scenes, request.MaxKeyframesPerScene)
			if err != nil {
				return nil, err
			}
		}
	}
	prepared.Cleanup = func() error { return os.RemoveAll(workDir) }
	keep = true
	return prepared, nil
}

func (p *FFmpegPreparer) probe(ctx context.Context, sourcePath string) (knowledgebiz.MediaInfo, error) {
	commandCtx, cancel := context.WithTimeout(ctx, p.config.timeout)
	defer cancel()
	output, err := exec.CommandContext(commandCtx, p.config.ffprobe,
		"-v", "error", "-show_format", "-show_streams", "-of", "json", sourcePath,
	).Output()
	if err != nil {
		return knowledgebiz.MediaInfo{}, fmt.Errorf("probe media: %w", commandError(commandCtx, err, nil))
	}
	var probe ffprobeResult
	if err := json.Unmarshal(output, &probe); err != nil {
		return knowledgebiz.MediaInfo{}, fmt.Errorf("decode ffprobe result: %w", err)
	}
	durationSeconds, _ := strconv.ParseFloat(strings.TrimSpace(probe.Format.Duration), 64)
	info := knowledgebiz.MediaInfo{Format: probe.Format.FormatName, DurationMS: int64(math.Round(durationSeconds * 1000))}
	for _, stream := range probe.Streams {
		switch stream.CodecType {
		case "audio":
			info.HasAudio = true
			if info.Audio == nil {
				info.Audio = map[string]any{"codec": stream.CodecName, "sample_rate": stream.SampleRate, "channels": stream.Channels}
			}
		case "video":
			info.HasVideo = true
			if info.Video == nil {
				info.Video = map[string]any{"codec": stream.CodecName, "width": stream.Width, "height": stream.Height, "frame_rate": stream.FrameRate}
			}
		}
		if info.DurationMS <= 0 {
			if streamDuration, parseErr := strconv.ParseFloat(strings.TrimSpace(stream.Duration), 64); parseErr == nil && streamDuration > 0 {
				info.DurationMS = int64(math.Round(streamDuration * 1000))
			}
		}
	}
	if info.DurationMS <= 0 {
		return knowledgebiz.MediaInfo{}, fmt.Errorf("media duration is zero or unavailable")
	}
	if !info.HasAudio && !info.HasVideo {
		return knowledgebiz.MediaInfo{}, fmt.Errorf("media contains no decodable audio or video track")
	}
	return info, nil
}

func (p *FFmpegPreparer) createAudioShards(ctx context.Context, workDir, audioPath string, durationMS, maxDurationMS, overlapMS int64) ([]knowledgebiz.MediaTechnicalShard, error) {
	if maxDurationMS <= 0 || durationMS <= maxDurationMS {
		return []knowledgebiz.MediaTechnicalShard{{Path: audioPath, OffsetMS: 0, DurationMS: durationMS}}, nil
	}
	step := maxDurationMS - overlapMS
	shards := make([]knowledgebiz.MediaTechnicalShard, 0, int(durationMS/step)+1)
	for offset, index := int64(0), 0; offset < durationMS; offset, index = offset+step, index+1 {
		shardDuration := min(maxDurationMS, durationMS-offset)
		shardPath := filepath.Join(workDir, fmt.Sprintf("audio-%05d.flac", index))
		if err := p.run(ctx, p.config.ffmpeg,
			"-hide_banner", "-loglevel", "error", "-nostdin", "-ss", mediaSeconds(offset), "-i", audioPath,
			"-t", mediaSeconds(shardDuration), "-ac", "1", "-ar", "16000", "-c:a", "flac", shardPath,
		); err != nil {
			return nil, fmt.Errorf("create audio shard %d: %w", index, err)
		}
		shards = append(shards, knowledgebiz.MediaTechnicalShard{Path: shardPath, OffsetMS: offset, DurationMS: shardDuration})
	}
	return shards, nil
}

func (p *FFmpegPreparer) prepareVideoScenes(ctx context.Context, sourcePath string, durationMS int64, detect bool, threshold float64) ([]knowledgebiz.MediaSegment, error) {
	boundaries := []int64{0, durationMS}
	if detect {
		if threshold <= 0 || threshold > 1 {
			threshold = .3
		}
		commandCtx, cancel := context.WithTimeout(ctx, p.config.timeout)
		defer cancel()
		filter := fmt.Sprintf("select=gt(scene\\,%s),showinfo", strconv.FormatFloat(threshold, 'f', 4, 64))
		output, err := exec.CommandContext(commandCtx, p.config.ffmpeg,
			"-hide_banner", "-nostdin", "-i", sourcePath, "-vf", filter, "-an", "-f", "null", "-",
		).CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("detect video scenes: %w", commandError(commandCtx, err, output))
		}
		for _, match := range ffmpegSceneTimePattern.FindAllStringSubmatch(string(output), -1) {
			seconds, parseErr := strconv.ParseFloat(match[1], 64)
			if parseErr != nil {
				continue
			}
			milliseconds := int64(math.Round(seconds * 1000))
			if milliseconds > 50 && milliseconds < durationMS-50 {
				boundaries = append(boundaries, milliseconds)
			}
		}
	}
	sort.Slice(boundaries, func(i, j int) bool { return boundaries[i] < boundaries[j] })
	unique := make([]int64, 0, len(boundaries))
	for _, value := range boundaries {
		if len(unique) == 0 || value-unique[len(unique)-1] > 50 {
			unique = append(unique, value)
		}
	}
	if unique[len(unique)-1] != durationMS {
		unique = append(unique, durationMS)
	}
	scenes := make([]knowledgebiz.MediaSegment, 0, len(unique)-1)
	for index := 0; index+1 < len(unique); index++ {
		if unique[index+1] <= unique[index] {
			continue
		}
		scenes = append(scenes, knowledgebiz.MediaSegment{
			ID: fmt.Sprintf("scene-%d", index), Kind: knowledgebiz.MediaSegmentVideoScene,
			StartMS: unique[index], EndMS: unique[index+1], Metadata: map[string]any{"scene_index": index},
		})
	}
	return scenes, nil
}

func (p *FFmpegPreparer) extractKeyframes(ctx context.Context, workDir, sourcePath string, scenes []knowledgebiz.MediaSegment, maxPerScene int) ([]knowledgebiz.PreparedKeyframe, error) {
	if maxPerScene < 1 {
		return nil, nil
	}
	if maxPerScene > 5 {
		maxPerScene = 5
	}
	frames := make([]knowledgebiz.PreparedKeyframe, 0, len(scenes)*maxPerScene)
	for sceneIndex, scene := range scenes {
		duration := scene.EndMS - scene.StartMS
		for index := 0; index < maxPerScene; index++ {
			timestamp := scene.StartMS + duration*int64(index+1)/int64(maxPerScene+1)
			path := filepath.Join(workDir, fmt.Sprintf("scene-%05d-frame-%02d.jpg", sceneIndex, index))
			if err := p.run(ctx, p.config.ffmpeg,
				"-hide_banner", "-loglevel", "error", "-nostdin", "-ss", mediaSeconds(timestamp), "-i", sourcePath,
				"-frames:v", "1", "-q:v", "2", path,
			); err != nil {
				return nil, fmt.Errorf("extract keyframe for scene %d: %w", sceneIndex, err)
			}
			frames = append(frames, knowledgebiz.PreparedKeyframe{
				ID: fmt.Sprintf("keyframe-%d-%d", sceneIndex, index), SceneID: scene.ID, Path: path,
				TimestampMS: timestamp, StartMS: scene.StartMS, EndMS: scene.EndMS,
			})
		}
	}
	return frames, nil
}

func (p *FFmpegPreparer) run(ctx context.Context, executable string, args ...string) error {
	commandCtx, cancel := context.WithTimeout(ctx, p.config.timeout)
	defer cancel()
	output, err := exec.CommandContext(commandCtx, executable, args...).CombinedOutput()
	if err != nil {
		return commandError(commandCtx, err, output)
	}
	return nil
}

func commandError(ctx context.Context, err error, output []byte) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	message := strings.TrimSpace(string(output))
	if len(message) > 2_000 {
		message = message[len(message)-2_000:]
	}
	if message == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
}

func safeMediaExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(name)))
	if len(ext) > 12 || strings.ContainsAny(ext, `/\\`) {
		return ".bin"
	}
	if ext == "" {
		return ".bin"
	}
	return ext
}

func writeBoundedMediaSource(path string, source io.Reader, limit int64) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create media source: %w", err)
	}
	written, copyErr := io.Copy(file, io.LimitReader(source, limit+1))
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("write media source: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close media source: %w", closeErr)
	}
	if written > limit {
		return fmt.Errorf("media source exceeds %d bytes", limit)
	}
	if written == 0 {
		return fmt.Errorf("media source is empty")
	}
	return nil
}

func mediaSeconds(milliseconds int64) string {
	return strconv.FormatFloat(float64(milliseconds)/float64(time.Second/time.Millisecond), 'f', 3, 64)
}
