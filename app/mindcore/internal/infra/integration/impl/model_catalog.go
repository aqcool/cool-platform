package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/pkg/security"
)

const (
	modelsDevCatalogURL         = "https://models.dev/api.json"
	modelCatalogTTL             = 6 * time.Hour
	modelCatalogFailureCooldown = 10 * time.Minute
	modelCatalogMaxSize         = 8 << 20
	offlineModeEnv              = "COOL_OFFLINE_MODE"
)

type modelMetadata struct {
	ID               string
	Name             string
	Description      string
	Reasoning        bool
	ToolCall         bool
	Attachment       bool
	StructuredOutput bool
	InputModalities  []string
	OutputModalities []string
	ContextWindow    *int32
	MaxOutputTokens  *int32
	InputPrice       *float64
	OutputPrice      *float64
	PriceCurrency    string
}

type modelTokenPrice struct {
	Input  float64
	Output float64
}

type modelsDevModel struct {
	Name             string `json:"name"`
	Description      string `json:"description"`
	Reasoning        bool   `json:"reasoning"`
	ToolCall         bool   `json:"tool_call"`
	Attachment       bool   `json:"attachment"`
	StructuredOutput bool   `json:"structured_output"`
	Modalities       struct {
		Input  []string `json:"input"`
		Output []string `json:"output"`
	} `json:"modalities"`
	Limit struct {
		Context *int32 `json:"context"`
		Output  *int32 `json:"output"`
	} `json:"limit"`
	Cost struct {
		Input  *float64 `json:"input"`
		Output *float64 `json:"output"`
	} `json:"cost"`
}

type modelsDevProvider struct {
	Models map[string]modelsDevModel `json:"models"`
}

var modelsDevCache struct {
	sync.Mutex
	loadedAt   time.Time
	failedAt   time.Time
	items      map[string]modelsDevProvider
	refreshing bool
	waitCh     chan struct{}
}

var fetchModelsDevCatalogFunc = fetchModelsDevCatalog

func isOfflineMode() bool {
	raw := strings.TrimSpace(os.Getenv(offlineModeEnv))
	if raw == "" {
		return false
	}
	offline, err := strconv.ParseBool(raw)
	return err == nil && offline
}

func lookupModelsDevProvider(ctx context.Context, providerKey string) (map[string]modelMetadata, error) {
	providerKey = strings.TrimSpace(providerKey)
	if providerKey == "" {
		return nil, nil
	}
	builtIn := builtInModelCatalog(providerKey)
	modelsDevCache.Lock()
	cold := modelsDevCache.items == nil
	stale := cold || time.Since(modelsDevCache.loadedAt) >= modelCatalogTTL
	inCooldown := !modelsDevCache.failedAt.IsZero() && time.Since(modelsDevCache.failedAt) < modelCatalogFailureCooldown
	var waitCh chan struct{}
	if !isOfflineMode() && stale && !inCooldown {
		if !modelsDevCache.refreshing {
			modelsDevCache.refreshing = true
			modelsDevCache.waitCh = make(chan struct{})
			go refreshModelsDevCatalog()
		}
		if cold {
			waitCh = modelsDevCache.waitCh
		}
	}
	modelsDevCache.Unlock()

	if waitCh != nil {
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-waitCh:
		case <-timer.C:
		case <-ctx.Done():
		}
		timer.Stop()
	}

	modelsDevCache.Lock()
	provider, cached := modelsDevCache.items[providerKey]
	modelsDevCache.Unlock()

	result := make(map[string]modelMetadata, len(builtIn)+len(provider.Models))
	for key, item := range builtIn {
		result[key] = item
	}
	if cached {
		mergeModelsDevMetadata(result, provider)
	}
	return result, nil
}

func refreshModelsDevCatalog() {
	succeeded := false
	defer func() {
		// 捕获异常并始终复位 refreshing 标志，避免后台刷新 panic 导致后续永久卡死；
		// 拉取失败或异常时记录冷却时间，避免离线内网环境下频繁探测公网。
		_ = recover()
		modelsDevCache.Lock()
		modelsDevCache.refreshing = false
		if !succeeded {
			modelsDevCache.failedAt = time.Now()
		}
		if modelsDevCache.waitCh != nil {
			close(modelsDevCache.waitCh)
			modelsDevCache.waitCh = nil
		}
		modelsDevCache.Unlock()
	}()
	if isOfflineMode() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	items, err := fetchModelsDevCatalogFunc(ctx)
	if err != nil {
		return
	}
	modelsDevCache.Lock()
	modelsDevCache.items = items
	modelsDevCache.loadedAt = time.Now()
	modelsDevCache.failedAt = time.Time{}
	succeeded = true
	modelsDevCache.Unlock()
}

func stripChannelPrefix(lowerModelID string) string {
	for _, prefix := range []string{"pro/", "lora/", "vendor-a/", "vendor-b/"} {
		if strings.HasPrefix(lowerModelID, prefix) {
			return strings.TrimPrefix(lowerModelID, prefix)
		}
	}
	return lowerModelID
}

func mergeModelsDevMetadata(result map[string]modelMetadata, provider modelsDevProvider) {
	for key, item := range provider.Models {
		result[strings.ToLower(key)] = modelMetadata{
			ID:               key,
			Name:             item.Name,
			Description:      item.Description,
			Reasoning:        item.Reasoning,
			ToolCall:         item.ToolCall,
			Attachment:       item.Attachment,
			StructuredOutput: item.StructuredOutput,
			InputModalities:  item.Modalities.Input,
			OutputModalities: item.Modalities.Output,
			ContextWindow:    item.Limit.Context,
			MaxOutputTokens:  item.Limit.Output,
			InputPrice:       item.Cost.Input,
			OutputPrice:      item.Cost.Output,
			PriceCurrency:    "USD",
		}
	}
}

func builtInModelCatalog(providerKey string) map[string]modelMetadata {
	if providerKey == "xiaomi" {
		return builtInXiaomiMiMoCatalog()
	}
	if providerKey != "siliconflow-cn" {
		return nil
	}
	modelIDs := []string{
		"BAAI/bge-large-en-v1.5",
		"BAAI/bge-large-zh-v1.5",
		"BAAI/bge-m3",
		"BAAI/bge-reranker-v2-m3",
		"ByteDance-Seed/Seed-OSS-36B-Instruct",
		"PaddlePaddle/PaddleOCR-VL-1.5",
		"Pro/MiniMaxAI/MiniMax-M2.5",
		"Pro/deepseek-ai/DeepSeek-R1",
		"Pro/deepseek-ai/DeepSeek-V3",
		"Pro/deepseek-ai/DeepSeek-V3.1-Terminus",
		"Pro/deepseek-ai/DeepSeek-V3.2",
		"Pro/moonshotai/Kimi-K2.5",
		"Pro/moonshotai/Kimi-K2.6",
		"Pro/zai-org/GLM-5",
		"Pro/zai-org/GLM-5.1",
		"Qwen/Qwen2.5-72B-Instruct",
		"Qwen/Qwen2.5-7B-Instruct",
		"Qwen/Qwen3-14B",
		"Qwen/Qwen3-235B-A22B-Thinking-2507",
		"Qwen/Qwen3-30B-A3B-Instruct-2507",
		"Qwen/Qwen3-32B",
		"Qwen/Qwen3-8B",
		"Qwen/Qwen3-Coder-30B-A3B-Instruct",
		"Qwen/Qwen3-Coder-480B-A35B-Instruct",
		"Qwen/Qwen3-VL-235B-A22B-Instruct",
		"Qwen/Qwen3-VL-235B-A22B-Thinking",
		"Qwen/Qwen3-VL-30B-A3B-Instruct",
		"Qwen/Qwen3-VL-30B-A3B-Thinking",
		"Qwen/Qwen3-VL-32B-Instruct",
		"Qwen/Qwen3-VL-32B-Thinking",
		"Qwen/Qwen3-VL-8B-Instruct",
		"Qwen/Qwen3.5-122B-A10B",
		"Qwen/Qwen3.5-27B",
		"Qwen/Qwen3.5-35B-A3B",
		"Qwen/Qwen3.5-397B-A17B",
		"Qwen/Qwen3.5-4B",
		"Qwen/Qwen3.5-9B",
		"Qwen/Qwen3.6-35B-A3B",
		"baidu/ERNIE-4.5-300B-A47B",
		"deepseek-ai/DeepSeek-OCR",
		"deepseek-ai/DeepSeek-R1",
		"deepseek-ai/DeepSeek-V3",
		"deepseek-ai/DeepSeek-V3.1-Terminus",
		"deepseek-ai/DeepSeek-V3.2",
		"deepseek-ai/DeepSeek-V4-Flash",
		"deepseek-ai/DeepSeek-V4-Pro",
		"inclusionAI/Ling-flash-2.0",
		"stepfun-ai/Step-3.5-Flash",
		"tencent/Hunyuan-A13B-Instruct",
		"zai-org/GLM-4.5-Air",
		"zai-org/GLM-5.2",
		"black-forest-labs/FLUX.1-schnell",
		"Kwai-Kolors/Kolors",
		"Qwen/Qwen-Image",
		"Wan-AI/Wan2.2-I2V-A14B",
		"Wan-AI/Wan2.2-T2V-A14B",
		"FunAudioLLM/SenseVoiceSmall",
		"TeleAI/TeleSpeechASR",
		"fnlp/MOSS-TTSD-v0.5",
	}
	result := make(map[string]modelMetadata, len(modelIDs))
	for _, modelID := range modelIDs {
		result[strings.ToLower(modelID)] = modelMetadata{ID: modelID}
	}
	return result
}

func builtInXiaomiMiMoCatalog() map[string]modelMetadata {
	models := map[string]modelMetadata{
		"mimo-v2.5": {
			ID: "mimo-v2.5", Name: "MiMo V2.5",
			InputModalities: []string{"text", "image", "audio", "video"}, OutputModalities: []string{"text"},
			ContextWindow: int32Ptr(1_000_000), MaxOutputTokens: int32Ptr(131_072),
			Reasoning: true, ToolCall: true, StructuredOutput: true,
		},
		"mimo-v2.5-pro": {
			ID: "mimo-v2.5-pro", Name: "MiMo V2.5 Pro",
			InputModalities: []string{"text"}, OutputModalities: []string{"text"},
			ContextWindow: int32Ptr(1_000_000), MaxOutputTokens: int32Ptr(131_072),
			Reasoning: true, ToolCall: true, StructuredOutput: true,
		},
		"mimo-v2.5-asr": {
			ID: "mimo-v2.5-asr", Name: "MiMo V2.5 ASR",
			InputModalities: []string{"audio"}, OutputModalities: []string{"text"},
			ContextWindow: int32Ptr(8_192), MaxOutputTokens: int32Ptr(2_048),
		},
		"mimo-v2.5-tts": {
			ID: "mimo-v2.5-tts", Name: "MiMo V2.5 TTS",
			InputModalities: []string{"text"}, OutputModalities: []string{"audio"},
			ContextWindow: int32Ptr(8_192), MaxOutputTokens: int32Ptr(8_192),
		},
		"mimo-v2.5-tts-voiceclone": {
			ID: "mimo-v2.5-tts-voiceclone", Name: "MiMo V2.5 TTS Voice Clone",
			InputModalities: []string{"text", "audio"}, OutputModalities: []string{"audio"},
			ContextWindow: int32Ptr(8_192), MaxOutputTokens: int32Ptr(8_192),
		},
		"mimo-v2.5-tts-voicedesign": {
			ID: "mimo-v2.5-tts-voicedesign", Name: "MiMo V2.5 TTS Voice Design",
			InputModalities: []string{"text"}, OutputModalities: []string{"audio"},
			ContextWindow: int32Ptr(8_192), MaxOutputTokens: int32Ptr(8_192),
		},
	}
	result := make(map[string]modelMetadata, len(models))
	for modelID, metadata := range models {
		result[strings.ToLower(modelID)] = metadata
	}
	return result
}

func fetchModelsDevCatalog(ctx context.Context) (map[string]modelsDevProvider, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsDevCatalogURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := security.NewOutboundHTTPClient(security.DefaultAllowPrivateOutbound()).Do(req)
	if err != nil {
		return nil, fmt.Errorf("load model metadata catalog: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("load model metadata catalog: unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, modelCatalogMaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > modelCatalogMaxSize {
		return nil, fmt.Errorf("load model metadata catalog: response too large")
	}
	var items map[string]modelsDevProvider
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("load model metadata catalog: %w", err)
	}
	return items, nil
}

func providerModelMetadata(providerKey, modelID string) (modelMetadata, bool) {
	if providerKey != "siliconflow" {
		return modelMetadata{}, false
	}
	metadata := map[string]modelMetadata{
		"baai/bge-large-en-v1.5": {
			Name: "BGE Large EN v1.5", InputModalities: []string{"text"}, OutputModalities: []string{"vector"},
			ContextWindow: int32Ptr(512),
		},
		"baai/bge-large-zh-v1.5": {
			Name: "BGE Large ZH v1.5", InputModalities: []string{"text"}, OutputModalities: []string{"vector"},
			ContextWindow: int32Ptr(512),
		},
		"baai/bge-m3": {
			Name: "BGE M3", InputModalities: []string{"text"}, OutputModalities: []string{"vector"},
			ContextWindow: int32Ptr(8192),
		},
		"baai/bge-reranker-v2-m3": {
			Name: "BGE Reranker v2 M3", InputModalities: []string{"text"}, OutputModalities: []string{"scores"},
		},
	}
	key := strings.ToLower(modelID)
	strippedKey := stripChannelPrefix(key)
	item, hasMetadata := metadata[key]
	if !hasMetadata && strippedKey != key {
		item, hasMetadata = metadata[strippedKey]
	}
	price, hasPrice := siliconFlowPriceSnapshot[key]
	if !hasPrice && strippedKey != key {
		price, hasPrice = siliconFlowPriceSnapshot[strippedKey]
	}
	if hasPrice {
		item.InputPrice = float64Ptr(price.Input)
		item.OutputPrice = float64Ptr(price.Output)
		item.PriceCurrency = "CNY"
	}
	return item, hasMetadata || hasPrice
}

func int32Ptr(value int32) *int32 { return &value }

func float64Ptr(value float64) *float64 { return &value }

// siliconFlowPriceSnapshot is a fixed snapshot of SiliconFlow China pricing.
// Source: https://siliconflow.cn/pricing
// Captured: 2026-08-12. Unit: CNY per million input/output tokens.
// Models with tiered pricing are intentionally omitted because the current
// capability schema cannot represent context-dependent price tiers accurately.
var siliconFlowPriceSnapshot = map[string]modelTokenPrice{
	"baai/bge-large-en-v1.5":                 {Input: 0, Output: 0},
	"baai/bge-large-zh-v1.5":                 {Input: 0, Output: 0},
	"baai/bge-m3":                            {Input: 0, Output: 0},
	"baai/bge-reranker-v2-m3":                {Input: 0, Output: 0},
	"bytedance-seed/seed-oss-36b-instruct":   {Input: 1.5, Output: 4},
	"paddlepaddle/paddleocr-vl-1.5":          {Input: 0, Output: 0},
	"pro/minimaxai/minimax-m2.5":             {Input: 2.1, Output: 8.4},
	"pro/deepseek-ai/deepseek-r1":            {Input: 4, Output: 16},
	"pro/deepseek-ai/deepseek-v3":            {Input: 2, Output: 8},
	"pro/deepseek-ai/deepseek-v3.1-terminus": {Input: 4, Output: 12},
	"pro/deepseek-ai/deepseek-v3.2":          {Input: 2, Output: 3},
	"pro/moonshotai/kimi-k2.6":               {Input: 6.5, Output: 27},
	"qwen/qwen2.5-72b-instruct":              {Input: 4.13, Output: 4.13},
	"qwen/qwen2.5-7b-instruct":               {Input: 0, Output: 0},
	"qwen/qwen3-14b":                         {Input: 0.5, Output: 2},
	"qwen/qwen3-30b-a3b-instruct-2507":       {Input: 0.7, Output: 2.8},
	"qwen/qwen3-32b":                         {Input: 1, Output: 4},
	"qwen/qwen3-8b":                          {Input: 0, Output: 0},
	"qwen/qwen3-coder-30b-a3b-instruct":      {Input: 0.7, Output: 2.8},
	"qwen/qwen3-vl-30b-a3b-instruct":         {Input: 0.7, Output: 2.8},
	"qwen/qwen3-vl-30b-a3b-thinking":         {Input: 0.7, Output: 2.8},
	"qwen/qwen3-vl-32b-instruct":             {Input: 1, Output: 4},
	"qwen/qwen3-vl-32b-thinking":             {Input: 1, Output: 10},
	"qwen/qwen3-vl-8b-instruct":              {Input: 0.5, Output: 2},
	"qwen/qwen3.5-4b":                        {Input: 0, Output: 0},
	"qwen/qwen3.6-35b-a3b":                   {Input: 1.6, Output: 12.8},
	"deepseek-ai/deepseek-ocr":               {Input: 0, Output: 0},
	"deepseek-ai/deepseek-r1":                {Input: 4, Output: 16},
	"deepseek-ai/deepseek-v3":                {Input: 2, Output: 8},
	"deepseek-ai/deepseek-v3.1-terminus":     {Input: 4, Output: 12},
	"deepseek-ai/deepseek-v3.2":              {Input: 2, Output: 3},
	"deepseek-ai/deepseek-v4-flash":          {Input: 1, Output: 2},
	"deepseek-ai/deepseek-v4-pro":            {Input: 12, Output: 24},
	"inclusionai/ling-flash-2.0":             {Input: 1, Output: 4},
	"stepfun-ai/step-3.5-flash":              {Input: 0.7, Output: 2.1},
	"tencent/hunyuan-a13b-instruct":          {Input: 1, Output: 4},
	"zai-org/glm-4.5-air":                    {Input: 1, Output: 6},
	"zai-org/glm-5.2":                        {Input: 6, Output: 28},
}
