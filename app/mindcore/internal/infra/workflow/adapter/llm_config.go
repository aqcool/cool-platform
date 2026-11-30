package adapter

import (
	"context"
	"encoding/json"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

// llmConfig holds resolved LLM connection settings from integration.
type llmConfig struct {
	Endpoint     string
	APIKey       string
	DefaultModel string
}

// llmConfigFromIntegration is the integration config JSON shape for model services.
type llmConfigFromIntegration struct {
	BaseURL      string `json:"base_url"`
	Endpoint     string `json:"endpoint"`
	DefaultModel string `json:"default_model"`
	Models       []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// llmSecretFromIntegration is the decrypted secret JSON shape.
type llmSecretFromIntegration struct {
	APIKey string `json:"api_key"`
}

// getLLMConfigFromIntegration loads LLM settings from the model integration.
func getLLMConfigFromIntegration(repo IntegrationLLMSource, logger log.Logger) *llmConfig {
	l := log.NewHelper(log.With(logger, "module", "infra/workflow/adapter/llm"))
	ctx := context.Background()

	instances, err := repo.ListIntegrations(ctx, biz.ListFilterByType("model"))
	if err != nil {
		l.Warnf("failed to get LLM config from integration: %v", err)
		return &llmConfig{}
	}
	if len(instances) == 0 {
		l.Warn("no model integration configured")
		return &llmConfig{}
	}

	instance := instances[0]

	var cfg llmConfigFromIntegration
	if instance.Config != "" {
		if err := json.Unmarshal([]byte(instance.Config), &cfg); err != nil {
			l.Warnf("failed to parse LLM config: %v", err)
		}
	}

	secretPlain, err := repo.DecryptIntegrationSecret(ctx, instance.ID)
	if err != nil {
		l.Warnf("failed to decrypt LLM secret: %v", err)
	}

	var secret llmSecretFromIntegration
	if secretPlain != "" {
		if err := json.Unmarshal([]byte(secretPlain), &secret); err != nil {
			l.Warnf("failed to parse LLM secret: %v", err)
		}
	}

	endpoint := cfg.BaseURL
	if endpoint == "" {
		endpoint = cfg.Endpoint
	}
	defaultModel := cfg.DefaultModel
	if len(cfg.Models) > 0 {
		defaultModel = cfg.Models[0].Name
	}

	return &llmConfig{
		Endpoint:     endpoint,
		APIKey:       secret.APIKey,
		DefaultModel: defaultModel,
	}
}
