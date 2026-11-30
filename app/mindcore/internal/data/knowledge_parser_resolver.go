package data

import (
	"context"
	"fmt"
	knowledgeinfra "github.com/aqcool/cool-platform/app/mindcore/internal/infra/knowledge"
	"log/slog"
	"strings"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entityintegration "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	entitycapability "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationcapability"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/turboocr"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
)

type repositoryKnowledgeParserResolver struct {
	integrations *integrationRepo
}

func NewKnowledgeParserService(
	runtime *conf.KnowledgeRuntime,
	integrations *integrationRepo,
	logger *slog.Logger,
) (*parser.Service, error) {
	resolver, err := newRepositoryKnowledgeParserResolver(integrations)
	if err != nil {
		return nil, err
	}
	usage := integrationbiz.NewIntegrationUsecase(integrations, nil, logger)
	return parser.NewService(runtime, resolver, usage, logger), nil
}

func newRepositoryKnowledgeParserResolver(integrations *integrationRepo) (*repositoryKnowledgeParserResolver, error) {
	if integrations == nil || integrations.data == nil || integrations.data.db == nil {
		return nil, fmt.Errorf("integration repository is required for parser resolution")
	}
	return &repositoryKnowledgeParserResolver{integrations: integrations}, nil
}

func (r *repositoryKnowledgeParserResolver) ResolveCapability(
	ctx context.Context,
	tenantID int64,
	raw, expectedCapabilityType string,
) (parserentity.ResolvedCapability, error) {
	if tenantID <= 0 {
		return parserentity.ResolvedCapability{}, fmt.Errorf("parser capability resolution requires tenant_id")
	}
	reference, err := workflowruntime.ParseModelReference(raw)
	if err != nil {
		return parserentity.ResolvedCapability{}, fmt.Errorf("invalid parser reference: %w", err)
	}
	instance, err := r.integrations.data.db.Integration.Query().Where(
		entityintegration.IDEQ(reference.IntegrationID),
		entityintegration.TenantIDEQ(tenantID),
		entityintegration.StatusEQ(entityintegration.StatusActive),
		entityintegration.HealthStatusEQ(entityintegration.HealthStatusHealthy),
		entityintegration.DeletedAtIsNil(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return parserentity.ResolvedCapability{}, fmt.Errorf("parser integration %d is not runtime-ready", reference.IntegrationID)
	}
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	capability, err := r.integrations.data.db.IntegrationCapability.Query().Where(
		entitycapability.IDEQ(reference.CapabilityID),
		entitycapability.IntegrationIDEQ(reference.IntegrationID),
		entitycapability.TenantIDEQ(tenantID),
		entitycapability.CategoryEQ(entitycapability.CategoryProcessor),
		entitycapability.CapabilityTypeEQ(strings.TrimSpace(expectedCapabilityType)),
		entitycapability.StatusEQ(entitycapability.StatusActive),
		entitycapability.DeletedAtIsNil(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return parserentity.ResolvedCapability{}, fmt.Errorf(
			"parser capability %d is not an enabled %s capability",
			reference.CapabilityID,
			expectedCapabilityType,
		)
	}
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	adapterKey := strings.ToLower(strings.TrimSpace(capability.AdapterKey))
	switch adapterKey {
	case parser.AdapterTurboOCR:
		if _, err := turboocr.ParseEndpoint(instance.Endpoint); err != nil {
			return parserentity.ResolvedCapability{}, fmt.Errorf("invalid TurboOCR gRPC endpoint: %w", err)
		}
	case parser.AdapterHunyuanOCR, parser.AdapterPaddleOCR, parser.AdapterMinerU, parser.AdapterMediaProcessor:
		if strings.TrimSpace(instance.Endpoint) == "" {
			return parserentity.ResolvedCapability{}, fmt.Errorf("parser endpoint is required")
		}
	default:
		return parserentity.ResolvedCapability{}, fmt.Errorf(
			"parser capability %d uses unsupported adapter %q",
			capability.ID,
			capability.AdapterKey,
		)
	}
	credential, _, err := r.integrations.LoadCredential(ctx, instance.ID)
	if err != nil {
		return parserentity.ResolvedCapability{}, fmt.Errorf("load parser credential: %w", err)
	}
	return parserentity.ResolvedCapability{
		IntegrationID:    instance.ID,
		CapabilityID:     capability.ID,
		Endpoint:         instance.Endpoint,
		AdapterKey:       adapterKey,
		ExternalID:       strings.TrimSpace(capability.ExternalID),
		Features:         append([]string(nil), capability.Features...),
		SupportedFormats: append([]string(nil), capability.SupportedFormats...),
		Config:           cloneKnowledgeMap(instance.Config),
		Credential:       cloneKnowledgeMap(credential),
		Timeout:          knowledgeinfra.ModelTimeout(instance.Config["timeout"]),
	}, nil
}

var _ parser.CapabilityResolver = (*repositoryKnowledgeParserResolver)(nil)
