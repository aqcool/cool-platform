package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entityintegration "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	entitycapability "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationcapability"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

type llmConfig struct {
	TenantID      int64
	IntegrationID int64
	CapabilityID  int64
	ProviderType  string
	Endpoint      string
	APIKey        string
	DefaultModel  string
	Timeout       time.Duration
}

func getLLMConfigFromIntegration(ctx context.Context, repo IntegrationLLMSource, logger *slog.Logger, requestedModel string) (*llmConfig, error) {
	l := logger.With("module", "infra/workflow/adapter/llm")
	instances, _, err := repo.ListIntegrations(ctx, querybiz.ListFilterByCategory("model"), querybiz.ListLimit(200))
	if err != nil {
		return nil, fmt.Errorf("list model integrations: %w", err)
	}
	instance, capability, err := selectLLMCapability(instances, requestedModel)
	if err != nil {
		return nil, err
	}
	credential, _, err := repo.LoadCredential(ctx, instance.ID)
	if err != nil {
		return nil, fmt.Errorf("load integration credential: %w", err)
	}
	apiKey, _ := credential["api_key"].(string)
	timeout := integrationTimeout(instance.Config["timeout"])
	modelName := strings.TrimSpace(capability.ExternalID)
	if modelName == "" {
		modelName = strings.TrimSpace(capability.Name)
	}
	if modelName == "" {
		return nil, fmt.Errorf("model capability %d has no upstream model identifier", capability.ID)
	}
	l.Debug("resolved integration capability", "integration_id", instance.ID, "capability_id", capability.ID)
	return &llmConfig{
		TenantID:      instance.TenantID,
		IntegrationID: instance.ID,
		CapabilityID:  capability.ID,
		ProviderType:  capability.AdapterKey,
		Endpoint:      instance.Endpoint,
		APIKey:        apiKey,
		DefaultModel:  modelName,
		Timeout:       timeout,
	}, nil
}

func selectLLMCapability(instances []*ent.Integration, requested string) (*ent.Integration, *ent.IntegrationCapability, error) {
	ref, err := workflowruntime.ParseModelReference(requested)
	if err != nil {
		return nil, nil, err
	}
	for _, instance := range instances {
		if instance == nil || instance.ID != ref.IntegrationID {
			continue
		}
		if !isRunnableIntegration(instance) {
			return nil, nil, fmt.Errorf("model integration %d is not runtime-ready", ref.IntegrationID)
		}
		for _, capability := range instance.Edges.Capabilities {
			if capability != nil && capability.ID == ref.CapabilityID {
				if !isEnabledChatCapability(capability) {
					return nil, nil, fmt.Errorf("model capability %d is not an enabled chat capability", ref.CapabilityID)
				}
				return instance, capability, nil
			}
		}
		return nil, nil, fmt.Errorf("model capability %d does not belong to integration %d", ref.CapabilityID, ref.IntegrationID)
	}
	return nil, nil, fmt.Errorf("model integration %d was not found", ref.IntegrationID)
}

func isEnabledChatCapability(item *ent.IntegrationCapability) bool {
	return item != nil &&
		item.Category == entitycapability.CategoryModel &&
		item.Status == entitycapability.StatusActive &&
		strings.EqualFold(item.CapabilityType, "chat")
}

func isRunnableIntegration(instance *ent.Integration) bool {
	return instance != nil && instance.Status == entityintegration.StatusActive && integrationbiz.IntegrationHealthy(instance)
}

func integrationTimeout(raw any) time.Duration {
	seconds := 120.0
	switch value := raw.(type) {
	case float64:
		seconds = value
	case float32:
		seconds = float64(value)
	case int:
		seconds = float64(value)
	case int64:
		seconds = float64(value)
	case json.Number:
		if parsed, err := value.Float64(); err == nil {
			seconds = parsed
		}
	case string:
		_, _ = fmt.Sscanf(strings.TrimSpace(value), "%f", &seconds)
	}
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		seconds = 120
	}
	if seconds < 1 {
		seconds = 1
	}
	if seconds > 600 {
		seconds = 600
	}
	return time.Duration(seconds * float64(time.Second))
}
