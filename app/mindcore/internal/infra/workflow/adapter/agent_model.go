package adapter

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"

	"trpc.group/trpc-go/trpc-agent-go/model"
)

type agentModelResolver struct {
	repo IntegrationLLMSource
	log  *slog.Logger
}

// NewAgentModelResolver resolves the tenant's stable model reference and wraps
// the model with Integration usage recording before Agent execution.
func NewAgentModelResolver(repo IntegrationLLMSource, logger *slog.Logger) agent.ModelResolver {
	if repo == nil {
		return nil
	}
	return &agentModelResolver{
		repo: repo,
		log:  logger.With("module", "infra/workflow/adapter/agent_model"),
	}
}

func (r *agentModelResolver) Resolve(ctx context.Context, modelName string) (model.Model, time.Duration, error) {
	cfg, err := getLLMConfigFromIntegration(ctx, r.repo, r.log, modelName)
	if err != nil {
		return nil, 0, err
	}
	if cfg.Endpoint == "" {
		return nil, 0, fmt.Errorf("agent runner: LLM endpoint not configured")
	}
	modelName = cfg.DefaultModel
	if modelName == "" {
		return nil, 0, fmt.Errorf("agent runner: model not configured")
	}
	m, err := agent.NewModel(agent.ModelConfig{
		ProviderType: cfg.ProviderType,
		Endpoint:     cfg.Endpoint,
		APIKey:       cfg.APIKey,
		DefaultModel: modelName,
	})
	if err != nil {
		return nil, 0, err
	}
	return newUsageRecordingModel(m, r.repo, cfg, r.log), cfg.Timeout, nil
}

var _ agent.ModelResolver = (*agentModelResolver)(nil)
