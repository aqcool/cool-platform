package adapter

import (
	"context"
	"time"

	"log/slog"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entityusage "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationusage"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"trpc.group/trpc-go/trpc-agent-go/model"
)

// usageRecordingModel is the capability adapter boundary. Every call to the
// upstream model creates one integration_usage fact, including failures.
type usageRecordingModel struct {
	inner  model.Model
	repo   IntegrationLLMSource
	config *llmConfig
	log    *slog.Logger
}

func newUsageRecordingModel(inner model.Model, repo IntegrationLLMSource, config *llmConfig, logger *slog.Logger) model.Model {
	return &usageRecordingModel{inner: inner, repo: repo, config: config, log: logger}
}

func (m *usageRecordingModel) Info() model.Info { return m.inner.Info() }

func (m *usageRecordingModel) GenerateContent(ctx context.Context, request *model.Request) (<-chan *model.Response, error) {
	startedAt := time.Now()
	requestID := uuid.NewString()
	responses, err := m.inner.GenerateContent(ctx, request)
	if err != nil {
		m.record(ctx, startedAt, requestID, "", nil, err)
		return nil, err
	}
	output := make(chan *model.Response)
	go func() {
		defer close(output)
		var providerRequestID string
		var usage *model.Usage
		var responseErr error
		recorded := false
		forwarding := true
		for response := range responses {
			if response != nil {
				if response.ID != "" {
					providerRequestID = response.ID
				}
				if response.Usage != nil && (usage == nil || response.Usage.TotalTokens >= usage.TotalTokens) {
					copy := *response.Usage
					usage = &copy
				}
				if response.Error != nil {
					responseErr = responseError(response)
					// API errors are terminal from the consumer's perspective. Record
					// them before forwarding because Chat/ChatStream deliberately stop
					// reading as soon as they observe the error response.
					m.record(ctx, startedAt, requestID, providerRequestID, usage, responseErr)
					recorded = true
				}
			}
			if forwarding {
				select {
				case output <- response:
				case <-ctx.Done():
					// Keep draining the provider channel so its transport can finish,
					// but never let an abandoned consumer block usage recording.
					forwarding = false
				}
			}
		}
		if !recorded {
			m.record(ctx, startedAt, requestID, providerRequestID, usage, responseErr)
		}
	}()
	return output, nil
}

func (m *usageRecordingModel) record(ctx context.Context, startedAt time.Time, requestID, providerRequestID string, usage *model.Usage, callErr error) {
	if m.repo == nil || m.config == nil {
		return
	}
	status := entityusage.StatusSucceeded
	errorCode := ""
	if callErr != nil {
		status = entityusage.StatusFailed
		errorCode = "upstream_error"
	}
	usageSource := entityusage.UsageSourceUnavailable
	var inputTokens, outputTokens, cachedTokens, reasoningTokens, totalTokens int64
	if usage != nil {
		usageSource = entityusage.UsageSourceProvider
		inputTokens = int64(usage.PromptTokens)
		outputTokens = int64(usage.CompletionTokens)
		cachedTokens = int64(usage.PromptTokensDetails.CachedTokens)
		reasoningTokens = int64(usage.CompletionTokensDetails.ReasoningTokens)
		totalTokens = int64(usage.TotalTokens)
	}
	sourceType, sourceID := capabilityCallSource(ctx)
	userID := int64(0)
	if claims, ok := authn.FromContext(ctx); ok {
		userID = claims.UserID
	}
	spanContext := trace.SpanContextFromContext(ctx)
	traceID, spanID := "", ""
	if spanContext.IsValid() {
		traceID, spanID = spanContext.TraceID().String(), spanContext.SpanID().String()
	}
	operationKey := ""
	metadata := map[string]any{"model": m.config.DefaultModel}
	if identity, ok := workflow.NodeExecutionIdentityFromContext(ctx); ok {
		operationKey = identity.ExecutionKey
		metadata["graph_invocation_id"] = identity.InvocationID
		metadata["graph_step"] = identity.GraphStep
		metadata["graph_node_id"] = identity.NodeID
	}
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	err := m.repo.CreateIntegrationUsage(recordCtx, &ent.IntegrationUsage{
		TenantID:          m.config.TenantID,
		IntegrationID:     m.config.IntegrationID,
		CapabilityID:      m.config.CapabilityID,
		SourceType:        sourceType,
		SourceID:          sourceID,
		UserID:            userID,
		OperationKey:      operationKey,
		RequestID:         requestID,
		Attempt:           1,
		ProviderRequestID: providerRequestID,
		TraceID:           traceID,
		SpanID:            spanID,
		Status:            status,
		UsageSource:       usageSource,
		DurationMs:        time.Since(startedAt).Milliseconds(),
		InputTokens:       inputTokens,
		OutputTokens:      outputTokens,
		CachedInputTokens: cachedTokens,
		ReasoningTokens:   reasoningTokens,
		TotalTokens:       totalTokens,
		ErrorCode:         errorCode,
		Metadata:          metadata,
	})
	if err != nil {
		m.log.Error("failed to record integration usage", "integration_id", m.config.IntegrationID, "capability_id", m.config.CapabilityID, "err", err)
	}
}

func capabilityCallSource(ctx context.Context) (string, int64) {
	if metadata, ok := workflow.RunMetadataFromContext(ctx); ok {
		if metadata.AgentID > 0 {
			return "agent", metadata.AgentID
		}
		if metadata.WorkflowID > 0 {
			return "workflow", metadata.WorkflowID
		}
		if metadata.RunID > 0 {
			return "workflow_run", metadata.RunID
		}
	}
	return "api", 0
}

var _ model.Model = (*usageRecordingModel)(nil)
