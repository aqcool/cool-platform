package data

import (
	"context"
	"fmt"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entityintegration "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	entitycapability "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationcapability"
	entityknowledge "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

type repositoryKnowledgeModelResolver struct {
	knowledges   *knowledgeRepo
	integrations *integrationRepo
}

func newRepositoryKnowledgeModelResolver(knowledges *knowledgeRepo, integrations *integrationRepo) (*repositoryKnowledgeModelResolver, error) {
	if knowledges == nil || knowledges.data == nil || knowledges.data.db == nil {
		return nil, fmt.Errorf("knowledge repository is required for model resolution")
	}
	if integrations == nil || integrations.data == nil || integrations.data.db == nil {
		return nil, fmt.Errorf("integration repository is required for model resolution")
	}
	return &repositoryKnowledgeModelResolver{knowledges: knowledges, integrations: integrations}, nil
}

func (r *repositoryKnowledgeModelResolver) ResolveKnowledgeBinding(
	ctx context.Context,
	tenantID, knowledgeID int64,
	bindingKey, expectedCapabilityType string,
) (knowledgeinfra.ResolvedModel, error) {
	if tenantID <= 0 || knowledgeID <= 0 {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("knowledge model resolution requires tenant_id and knowledge_id")
	}
	item, err := r.knowledges.data.db.Knowledge.Query().Where(
		entityknowledge.IDEQ(knowledgeID),
		entityknowledge.TenantIDEQ(tenantID),
		entityknowledge.StatusEQ(entityknowledge.StatusActive),
		entityknowledge.DeletedAtIsNil(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return knowledgeinfra.ResolvedModel{}, knowledgebiz.ErrKnowledgeNotFound
	}
	if err != nil {
		return knowledgeinfra.ResolvedModel{}, err
	}
	raw, _ := item.ModelBindings[strings.TrimSpace(bindingKey)].(string)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("knowledge %d has no %s model binding", knowledgeID, bindingKey)
	}
	return r.ResolveModelReference(ctx, tenantID, raw, expectedCapabilityType)
}

func (r *repositoryKnowledgeModelResolver) ResolveModelReference(
	ctx context.Context,
	tenantID int64,
	raw, expectedCapabilityType string,
) (knowledgeinfra.ResolvedModel, error) {
	if tenantID <= 0 {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("knowledge model resolution requires tenant_id")
	}
	reference, err := workflowruntime.ParseModelReference(raw)
	if err != nil {
		return knowledgeinfra.ResolvedModel{}, err
	}
	instance, err := r.integrations.data.db.Integration.Query().Where(
		entityintegration.IDEQ(reference.IntegrationID),
		entityintegration.TenantIDEQ(tenantID),
		entityintegration.StatusEQ(entityintegration.StatusActive),
		entityintegration.HealthStatusEQ(entityintegration.HealthStatusHealthy),
		entityintegration.DeletedAtIsNil(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("model integration %d is not runtime-ready", reference.IntegrationID)
	}
	if err != nil {
		return knowledgeinfra.ResolvedModel{}, err
	}
	capability, err := r.integrations.data.db.IntegrationCapability.Query().Where(
		entitycapability.IDEQ(reference.CapabilityID),
		entitycapability.IntegrationIDEQ(reference.IntegrationID),
		entitycapability.TenantIDEQ(tenantID),
		entitycapability.CategoryEQ(entitycapability.CategoryModel),
		entitycapability.CapabilityTypeEQ(strings.TrimSpace(expectedCapabilityType)),
		entitycapability.StatusEQ(entitycapability.StatusActive),
		entitycapability.DeletedAtIsNil(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("model capability %d is not an enabled %s capability", reference.CapabilityID, expectedCapabilityType)
	}
	if err != nil {
		return knowledgeinfra.ResolvedModel{}, err
	}
	adapterKey := strings.ToLower(strings.TrimSpace(capability.AdapterKey))
	if adapterKey != knowledgeinfra.OpenAICompatibleAdapter && adapterKey != knowledgeinfra.MediaProcessorAdapter {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("model capability %d uses unsupported adapter %q", capability.ID, capability.AdapterKey)
	}
	model := strings.TrimSpace(capability.ExternalID)
	if model == "" {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("model capability %d has no upstream model identifier", capability.ID)
	}
	endpoint := strings.TrimRight(strings.TrimSpace(instance.Endpoint), "/")
	if adapterKey == knowledgeinfra.OpenAICompatibleAdapter {
		endpoint, err = knowledgeinfra.NormalizeModelEndpoint(instance.Endpoint)
		if err != nil {
			return knowledgeinfra.ResolvedModel{}, err
		}
	} else if endpoint == "" {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("media model endpoint is required")
	}
	credential, _, err := r.integrations.LoadCredential(ctx, instance.ID)
	if err != nil {
		return knowledgeinfra.ResolvedModel{}, fmt.Errorf("load model integration credential: %w", err)
	}
	apiKey, _ := credential["api_key"].(string)
	if adapterKey == knowledgeinfra.MediaProcessorAdapter {
		apiKey, _ = credential["token"].(string)
	}
	return knowledgeinfra.ResolvedModel{
		IntegrationID: instance.ID,
		CapabilityID:  capability.ID,
		Endpoint:      endpoint,
		APIKey:        strings.TrimSpace(apiKey),
		Model:         model,
		Timeout:       knowledgeinfra.ModelTimeout(instance.Config["timeout"]),
		AdapterKey:    adapterKey,
	}, nil
}
