package parser

import (
	"os"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
)

const defaultMaxMediaSourceBytes int64 = 4 << 30

type parserConfig struct {
	ffmpeg    string
	ffprobe   string
	temporary string
	timeout   time.Duration
	maxSource int64
}

func normalizedConfig(runtime *conf.KnowledgeRuntime) parserConfig {
	value := (*conf.KnowledgeMediaParser)(nil)
	if runtime != nil {
		value = runtime.MediaParser
	}
	result := parserConfig{
		ffmpeg: "ffmpeg", ffprobe: "ffprobe", temporary: os.TempDir(),
		timeout: 5 * time.Minute, maxSource: defaultMaxMediaSourceBytes,
	}
	if value == nil {
		return result
	}
	if text := strings.TrimSpace(value.FFmpegExecutable); text != "" {
		result.ffmpeg = text
	}
	if text := strings.TrimSpace(value.FFprobeExecutable); text != "" {
		result.ffprobe = text
	}
	if text := strings.TrimSpace(value.TemporaryDirectory); text != "" {
		result.temporary = text
	}
	if value.TimeoutSeconds > 0 {
		result.timeout = time.Duration(value.TimeoutSeconds) * time.Second
	}
	if value.MaxSourceBytes > 0 {
		result.maxSource = value.MaxSourceBytes
	}
	return result
}
