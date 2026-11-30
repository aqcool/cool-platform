package adapter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"log/slog"

	"trpc.group/trpc-go/trpc-agent-go/model"
)

// workflowLLM implements external.LLM (and external.StreamingLLM) by delegating
// to trpc-agent-go's model layer. A per-tenant model instance is built on every
// call from the integration config, so concurrent tenants never share state.
type workflowLLM struct {
	integrationRepo IntegrationLLMSource
	log             *slog.Logger
}

func newWorkflowLLM(repo IntegrationLLMSource, logger *slog.Logger) external.LLM {
	return &workflowLLM{
		integrationRepo: repo,
		log:             logger.With("module", "infra/workflow/adapter/llm"),
	}
}

// chatCompletionRequest documents the OpenAI-compatible wire contract that
// trpc-agent-go emits. The thinking-toggle field may use provider-specific
// keys (for example DashScope/Qwen's "enable_thinking"). It is not used to
// build requests (trpc-agent-go does); it only documents the contract for tests
// that assert the outgoing body.
type chatCompletionRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Temperature     float64       `json:"temperature,omitempty"`
	MaxTokens       int           `json:"max_tokens,omitempty"`
	Stream          bool          `json:"stream,omitempty"`
	ThinkingEnabled *bool         `json:"thinking_enabled,omitempty"`
	EnableThinking  *bool         `json:"enable_thinking,omitempty"`
	EnabledThinking *bool         `json:"enabled_thinking,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// resolveModel builds a trpc-agent-go model instance from the tenant's integration
// config for the given request (per-call isolation).
func (l *workflowLLM) resolveModel(ctx context.Context, req *external.ChatRequest) (model.Model, string, time.Duration, error) {
	modelName := req.Model
	cfg, err := getLLMConfigFromIntegration(ctx, l.integrationRepo, l.log, modelName)
	if err != nil {
		return nil, "", 0, err
	}
	if cfg.Endpoint == "" {
		return nil, "", 0, fmt.Errorf("LLM endpoint not configured")
	}
	// The resolver returns the authoritative wire model name. req.Model may be
	// a stable JSON reference and must never be sent to the provider verbatim.
	modelName = cfg.DefaultModel
	if modelName == "" {
		return nil, "", 0, fmt.Errorf("LLM model not configured")
	}
	m, err := agent.NewModel(agent.ModelConfig{
		ProviderType: cfg.ProviderType,
		Endpoint:     cfg.Endpoint,
		APIKey:       cfg.APIKey,
		DefaultModel: modelName,
	})
	if err != nil {
		return nil, "", 0, err
	}
	m = newUsageRecordingModel(m, l.integrationRepo, cfg, l.log)
	return m, modelName, cfg.Timeout, nil
}

// toModelRequest converts external.ChatRequest into a trpc-agent-go model.Request.
func toModelRequest(req *external.ChatRequest, stream bool) *model.Request {
	msgs := make([]model.Message, 0, 2)
	if req.SystemPrompt != "" {
		msgs = append(msgs, model.NewSystemMessage(req.SystemPrompt))
	}
	msgs = append(msgs, model.NewUserMessage(req.UserPrompt))

	gen := model.GenerationConfig{Stream: stream}
	if req.Temperature != 0 {
		gen.Temperature = &req.Temperature
	}
	if req.MaxTokens > 0 {
		gen.MaxTokens = &req.MaxTokens
	}
	if req.EnableThinking != nil {
		gen.ThinkingEnabled = req.EnableThinking
	}

	out := &model.Request{
		Messages:         msgs,
		GenerationConfig: gen,
	}
	out.ThinkingEnabled = req.EnableThinking
	return out
}

// Chat performs a non-streaming chat completion via trpc-agent-go.
func (l *workflowLLM) Chat(ctx context.Context, req *external.ChatRequest) (*external.ChatResponse, error) {
	m, _, timeout, err := l.resolveModel(ctx, req)
	if err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	respChan, err := m.GenerateContent(runCtx, toModelRequest(req, false))
	if err != nil {
		return nil, fmt.Errorf("LLM generate: %w", err)
	}

	var content string
	for resp := range respChan {
		if respErr := responseError(resp); respErr != nil {
			return nil, respErr
		}
		if len(resp.Choices) > 0 {
			// Non-streaming: the single aggregated Response carries the full Message.
			if c := resp.Choices[0].Message.Content; c != "" {
				content = c
			}
		}
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("LLM request timed out after %s", timeout.Round(time.Second))
	}
	return &external.ChatResponse{Content: content}, nil
}

// ChatStream streams tokens from the model via trpc-agent-go, invoking onToken
// for each incremental content delta. It implements external.StreamingLLM.
func (l *workflowLLM) ChatStream(ctx context.Context, req *external.ChatRequest, onToken func(string) error) (*external.ChatResponse, error) {
	m, _, timeout, err := l.resolveModel(ctx, req)
	if err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	respChan, err := m.GenerateContent(runCtx, toModelRequest(req, true))
	if err != nil {
		return nil, fmt.Errorf("LLM generate stream: %w", err)
	}

	var content strings.Builder
	var sawDelta bool
	// Holds the final aggregated message (some providers/SDKs emit one at the
	// end of a stream with object=chat.completion). Used only as a fallback
	// when the stream carried no incremental deltas at all.
	var aggregated string
	for resp := range respChan {
		if respErr := responseError(resp); respErr != nil {
			return nil, respErr
		}
		if len(resp.Choices) == 0 {
			continue
		}
		// Incremental streaming deltas take priority.
		if delta := resp.Choices[0].Delta.Content; delta != "" {
			sawDelta = true
			content.WriteString(delta)
			if onToken != nil {
				if err := onToken(delta); err != nil {
					return nil, err
				}
			}
			continue
		}
		// Capture the end-of-stream aggregated message as a fallback only.
		if msg := resp.Choices[0].Message.Content; msg != "" && aggregated == "" {
			aggregated = msg
		}
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("LLM stream timed out after %s", timeout.Round(time.Second))
	}
	if !sawDelta && aggregated != "" {
		// Provider ignored stream=true and returned a single JSON completion.
		content.WriteString(aggregated)
		if onToken != nil {
			if err := onToken(aggregated); err != nil {
				return nil, err
			}
		}
	}
	return &external.ChatResponse{Content: content.String()}, nil
}

// responseError surfaces API-level errors carried inside a model.Response
// (rate limits, content filtering, model errors). These must not be silently
// swallowed — the workflow node relies on them to fail loudly.
func responseError(resp *model.Response) error {
	if resp == nil || resp.Error == nil {
		return nil
	}
	msg := resp.Error.Message
	if msg == "" {
		msg = resp.Error.Type
	}
	if resp.Error.Code != nil {
		return fmt.Errorf("LLM API error %s: %s", *resp.Error.Code, msg)
	}
	return fmt.Errorf("LLM API: %s", msg)
}
