package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	IntegrationStatusDraft    = "draft"
	IntegrationStatusActive   = "active"
	IntegrationStatusDisabled = "disabled"
	IntegrationStatusError    = "error"

	IntegrationHealthUnknown   = "unknown"
	IntegrationHealthHealthy   = "healthy"
	IntegrationHealthUnhealthy = "unhealthy"

	CapabilityCategoryModel      = "model"
	CapabilityCategoryProcessor  = "processor"
	CapabilityCategoryGeneration = "generation"

	CapabilityExecutionModeSync      = "sync"
	CapabilityExecutionModeAsync     = "async"
	CapabilityExecutionModeStreaming = "streaming"

	CapabilityStatusActive   = "active"
	CapabilityStatusDisabled = "disabled"
	CapabilityStatusError    = "error"

	CredentialStatusUnverified = "unverified"
	CredentialStatusValid      = "valid"
	CredentialStatusInvalid    = "invalid"

	UsageStatusSucceeded = "succeeded"
	UsageStatusFailed    = "failed"

	UsageSourceProvider    = "provider"
	UsageSourceEstimated   = "estimated"
	UsageSourceUnavailable = "unavailable"
)

var (
	ErrIntegrationNotFound = errors.NotFound("INTEGRATION", "集成不存在")

	ErrIntegrationCapabilityNotFound = errors.NotFound("INTEGRATION_CAPABILITY", "集成能力不存在")

	ErrIntegrationNotValidated = errors.BadRequest("INTEGRATION_NOT_VALIDATED", "启用集成前必须通过连接验证")

	ErrSecretEncryptionRequired = errors.ServiceUnavailable("SECRET_ENCRYPTION_REQUIRED", "集成密钥需要有效的 32 字节加密密钥")
)

type CredentialMutation struct {
	ID             int64
	TenantID       int64
	CreatorID      int64
	Name           string
	CredentialType string
	SchemaKey      string
	SchemaVersion  int
	Payload        map[string]any
	DisplayHint    string
	Status         string
}

type IntegrationReference struct {
	ResourceType string
	ResourceID   int64
	ResourceName string
}

type IntegrationRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Integration, error)
	ListIntegrations(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Integration, int, error)
	CreateIntegration(ctx context.Context, instance *ent.Integration, credential *CredentialMutation, capabilities []*ent.IntegrationCapability) (*ent.Integration, error)
	UpdateIntegration(ctx context.Context, instance *ent.Integration, credential *CredentialMutation) (*ent.Integration, error)
	DeleteIntegration(ctx context.Context, id int64) error
	SetIntegrationStatus(ctx context.Context, id int64, status string) (*ent.Integration, error)
	SetIntegrationTestResult(ctx context.Context, id int64, status string, health string, result *infraintegration.TestResult, testedAt time.Time) (*ent.Integration, error)
	LoadCredential(ctx context.Context, integrationID int64) (map[string]any, *ent.Credential, error)

	ListCapabilities(ctx context.Context, integrationID int64) ([]*ent.IntegrationCapability, error)
	FindCapabilityByID(ctx context.Context, id int64) (*ent.IntegrationCapability, error)
	CreateCapability(ctx context.Context, capability *ent.IntegrationCapability) (*ent.IntegrationCapability, error)
	UpdateCapability(ctx context.Context, capability *ent.IntegrationCapability) (*ent.IntegrationCapability, error)
	DeleteCapability(ctx context.Context, id int64) error
	SetCapabilityStatus(ctx context.Context, id int64, status string) (*ent.IntegrationCapability, error)
	FindCapabilityReferences(ctx context.Context, integrationID, capabilityID int64) ([]IntegrationReference, error)

	CreateIntegrationUsage(ctx context.Context, usage *ent.IntegrationUsage) error
	ListIntegrationUsage(ctx context.Context, query IntegrationUsageQuery) ([]*ent.IntegrationUsage, error)
}

type IntegrationUsecase struct {
	repo     IntegrationRepo
	registry *infraintegration.Registry
	log      *slog.Logger
}

func NewIntegrationUsecase(repo IntegrationRepo, registry *infraintegration.Registry, logger *slog.Logger) *IntegrationUsecase {
	return &IntegrationUsecase{repo: repo, registry: registry, log: logger.With("module", "biz/integration")}
}

func IntegrationHealthy(instance *ent.Integration) bool {
	return instance != nil &&
		string(instance.HealthStatus) == IntegrationHealthHealthy
}

func (uc *IntegrationUsecase) ListIntegrationTemplates(_ context.Context, req *v1.ListIntegrationTemplatesRequest) (*v1.ListIntegrationTemplatesResponse, error) {
	category, err := protoCategoryToDomain(req.GetCategory(), true)
	if err != nil {
		return nil, err
	}
	serviceTypes, err := protoServiceTypesToDomain(req.GetServiceTypes())
	if err != nil {
		return nil, err
	}
	templates := uc.registry.ListFiltered(req.GetKeyword(), category, serviceTypes)
	items := make([]*v1.IntegrationTemplate, 0, len(templates))
	for _, template := range templates {
		def := template.Definition()
		configSchema, err := valueToStruct(template.ConfigSchema())
		if err != nil {
			return nil, fmt.Errorf("encode integration template %s config schema: %w", def.Key, err)
		}
		credentialSchema, err := valueToStruct(template.CredentialSchema())
		if err != nil {
			return nil, fmt.Errorf("encode integration template %s credential schema: %w", def.Key, err)
		}
		categories := make([]v1.CapabilityCategory, 0, len(def.Services))
		for _, current := range def.ServiceCategories() {
			categories = append(categories, domainCategoryToProto(current))
		}
		services := make([]*v1.IntegrationServiceDescriptor, 0, len(def.Services))
		for _, service := range def.Services {
			category, _ := service.Type.Category()
			services = append(services, &v1.IntegrationServiceDescriptor{
				Type:         domainServiceTypeToProto(service.Type),
				Category:     domainCategoryToProto(category),
				Discoverable: service.Discoverable,
			})
		}
		items = append(items, &v1.IntegrationTemplate{
			Key:                  def.Key,
			Name:                 def.Name,
			Description:          def.Description,
			Icon:                 def.Icon,
			ProviderKey:          def.ProviderKey,
			DefinitionVersion:    int32(def.Version),
			CapabilityCategories: categories,
			ConfigSchema:         configSchema,
			CredentialSchema:     credentialSchema,
			DefaultEndpoint:      def.DefaultEndpoint,
			Services:             services,
		})
	}
	return &v1.ListIntegrationTemplatesResponse{Items: items}, nil
}

func (uc *IntegrationUsecase) GetIntegration(ctx context.Context, req *v1.GetIntegrationRequest) (*v1.Integration, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	instance, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return integrationToProto(instance), nil
}

func (uc *IntegrationUsecase) ListIntegrations(ctx context.Context, req *v1.ListIntegrationsRequest) (*v1.ListIntegrationsResponse, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	page, pageSize := req.GetPage(), req.GetPageSize()
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	opts := []querybiz.ListOption{querybiz.ListOffset(int((page - 1) * pageSize)), querybiz.ListLimit(int(pageSize))}
	if req.Status != nil && req.GetStatus() != v1.IntegrationStatus_INTEGRATION_STATUS_UNSPECIFIED {
		status, err := protoIntegrationStatusToString(req.GetStatus())
		if err != nil {
			return nil, err
		}
		opts = append(opts, querybiz.ListFilterByIntegrationStatus(status))
	}
	if req.Health != nil && req.GetHealth() != v1.IntegrationHealth_INTEGRATION_HEALTH_UNSPECIFIED {
		health, err := protoIntegrationHealthToString(req.GetHealth())
		if err != nil {
			return nil, err
		}
		opts = append(opts, querybiz.ListFilterByHealthStatus(health))
	}
	if req.Category != nil && req.GetCategory() != v1.CapabilityCategory_CAPABILITY_CATEGORY_UNSPECIFIED {
		category, err := protoCategoryToDomain(req.GetCategory(), false)
		if err != nil {
			return nil, err
		}
		opts = append(opts, querybiz.ListFilterByCategory(string(category)))
	}
	if keyword := strings.TrimSpace(req.GetKeyword()); keyword != "" {
		opts = append(opts, querybiz.ListFilterByKeyword(keyword))
	}
	instances, total, err := uc.repo.ListIntegrations(ctx, opts...)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.IntegrationSummary, 0, len(instances))
	for _, instance := range instances {
		items = append(items, integrationSummaryToProto(instance))
	}
	return &v1.ListIntegrationsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *IntegrationUsecase) CreateIntegration(ctx context.Context, req *v1.CreateIntegrationRequest) (*v1.Integration, error) {
	tenantID, userID, err := integrationIdentity(ctx)
	if err != nil {
		return nil, err
	}
	template, err := uc.registry.MustGet(strings.TrimSpace(req.GetTemplateKey()))
	if err != nil {
		return nil, errors.BadRequest("INTEGRATION_TEMPLATE", err.Error())
	}
	def := template.Definition()
	config := structMap(req.GetConfig())
	endpoint := resolveIntegrationEndpoint(def.DefaultEndpoint, req.GetEndpoint(), config)
	credentialPayload := credentialData(req.GetCredential())
	if err := template.Validate(endpoint, config, credentialPayload); err != nil {
		return nil, errors.BadRequest("INTEGRATION_CONFIG", err.Error())
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, errors.BadRequest("INTEGRATION_NAME", "集成名称不能为空")
	}
	var lastTestAt *time.Time
	validated := false
	if req.GetValidateConnection() {
		result, testErr := template.TestConnection(ctx, endpoint, config, credentialPayload)
		if testErr != nil {
			return nil, errors.BadRequest("INTEGRATION_TEST", "集成连接测试失败")
		}
		if result == nil || !result.Success {
			message := "连接验证失败"
			if result != nil && strings.TrimSpace(result.Message) != "" {
				message = result.Message
			}
			return nil, errors.BadRequest("INTEGRATION_TEST", message)
		}
		testedAt := time.Now()
		lastTestAt = &testedAt
		validated = true
	}
	instance := &ent.Integration{
		TenantID:          tenantID,
		CreatorID:         userID,
		TemplateKey:       def.Key,
		ProviderKey:       def.ProviderKey,
		DefinitionVersion: def.Version,
		Name:              name,
		Description:       strings.TrimSpace(req.GetDescription()),
		Endpoint:          endpoint,
		Region:            strings.TrimSpace(req.GetRegion()),
		Config:            config,
		Status:            IntegrationStatusDraft,
		HealthStatus:      IntegrationHealthUnknown,
		LastTestAt:        lastTestAt,
	}
	if validated {
		instance.HealthStatus = IntegrationHealthHealthy
	}
	credential := buildCredentialMutation(req.GetCredential(), def, tenantID, userID, name, 0)
	capabilities := make([]*ent.IntegrationCapability, 0, len(req.GetCapabilities()))
	defaultTypes := make(map[string]struct{})
	for _, input := range req.GetCapabilities() {
		service, ok := def.Service(infraintegration.ServiceType(input.GetCapabilityType()))
		if !ok {
			return nil, errors.BadRequest("CAPABILITY_TYPE", fmt.Sprintf("提供方 %q 不支持服务 %q", def.Key, input.GetCapabilityType()))
		}
		if !service.Discoverable || strings.TrimSpace(service.AdapterKey) == "" {
			return nil, errors.BadRequest("CAPABILITY_TYPE", fmt.Sprintf("服务 %q 无法在 MindCore 中执行", input.GetCapabilityType()))
		}
		capability, err := capabilityFromInput(tenantID, 0, service.AdapterKey, input)
		if err != nil {
			return nil, err
		}
		serviceCategory, _ := service.Type.Category()
		if serviceCategory != infraintegration.CapabilityCategory(capability.Category) {
			return nil, errors.BadRequest("CAPABILITY_CATEGORY", fmt.Sprintf("提供方 %q 不支持类别 %q", def.Key, capability.Category))
		}
		if capability.IsDefault {
			if _, exists := defaultTypes[capability.CapabilityType]; exists {
				return nil, errors.BadRequest("CAPABILITY_DEFAULT", fmt.Sprintf("只能设置一个默认的 %s 能力", capability.CapabilityType))
			}
			defaultTypes[capability.CapabilityType] = struct{}{}
		}
		capabilities = append(capabilities, capability)
	}
	created, err := uc.repo.CreateIntegration(ctx, instance, credential, capabilities)
	if err != nil {
		return nil, err
	}
	return integrationToProto(created), nil
}

func (uc *IntegrationUsecase) UpdateIntegration(ctx context.Context, req *v1.UpdateIntegrationRequest) (*v1.Integration, error) {
	tenantID, userID, err := integrationIdentity(ctx)
	if err != nil {
		return nil, err
	}
	existing, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	template, err := uc.registry.MustGet(existing.TemplateKey)
	if err != nil {
		return nil, errors.BadRequest("INTEGRATION_TEMPLATE", err.Error())
	}
	def := template.Definition()
	config, err := cloneMap(existing.Config)
	if err != nil {
		return nil, err
	}
	endpoint, region := existing.Endpoint, existing.Region
	if req.Region != nil {
		region = strings.TrimSpace(req.GetRegion())
	}
	if req.GetConfig() != nil {
		config = structMap(req.GetConfig())
	}
	requestedEndpoint := endpoint
	if req.Endpoint != nil {
		requestedEndpoint = req.GetEndpoint()
	}
	endpoint = resolveIntegrationEndpoint(def.DefaultEndpoint, requestedEndpoint, config)
	credentialPayload, _, err := uc.repo.LoadCredential(ctx, existing.ID)
	if err != nil {
		return nil, err
	}
	if req.GetCredential() != nil {
		credentialPayload = credentialData(req.GetCredential())
	}
	if err := template.Validate(endpoint, config, credentialPayload); err != nil {
		return nil, errors.BadRequest("INTEGRATION_CONFIG", err.Error())
	}
	connectionChanged := endpoint != existing.Endpoint || region != existing.Region || !reflect.DeepEqual(config, existing.Config) || req.GetCredential() != nil
	if req.Name != nil {
		existing.Name = strings.TrimSpace(req.GetName())
	}
	if req.Description != nil {
		existing.Description = strings.TrimSpace(req.GetDescription())
	}
	existing.Endpoint, existing.Region, existing.Config = endpoint, region, config
	if connectionChanged {
		existing.HealthStatus = IntegrationHealthUnknown
		existing.LastTestAt = nil
		existing.LastErrorCode = ""
		existing.LastErrorMessage = ""
		if string(existing.Status) != IntegrationStatusDisabled {
			existing.Status = IntegrationStatusDraft
		}
	}
	credential := buildCredentialMutation(req.GetCredential(), def, tenantID, userID, existing.Name, credentialID(existing))
	updated, err := uc.repo.UpdateIntegration(ctx, existing, credential)
	if err != nil {
		return nil, err
	}
	return integrationToProto(updated), nil
}

func (uc *IntegrationUsecase) DeleteIntegration(ctx context.Context, req *v1.DeleteIntegrationRequest) (*emptypb.Empty, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	existing, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	refs, err := uc.repo.FindCapabilityReferences(ctx, existing.ID, 0)
	if err != nil {
		return nil, err
	}
	if len(refs) > 0 {
		return nil, integrationReferencedError(refs)
	}
	if err := uc.repo.DeleteIntegration(ctx, existing.ID); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (uc *IntegrationUsecase) EnableIntegration(ctx context.Context, req *v1.ChangeIntegrationStatusRequest) (*v1.Integration, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	instance, err := uc.repo.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if !IntegrationHealthy(instance) {
		return nil, ErrIntegrationNotValidated
	}
	updated, err := uc.repo.SetIntegrationStatus(ctx, instance.ID, IntegrationStatusActive)
	if err != nil {
		return nil, err
	}
	return integrationToProto(updated), nil
}

func (uc *IntegrationUsecase) DisableIntegration(ctx context.Context, req *v1.ChangeIntegrationStatusRequest) (*v1.Integration, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	updated, err := uc.repo.SetIntegrationStatus(ctx, req.GetId(), IntegrationStatusDisabled)
	if err != nil {
		return nil, err
	}
	return integrationToProto(updated), nil
}

func (uc *IntegrationUsecase) TestIntegration(ctx context.Context, req *v1.TestIntegrationRequest) (*v1.TestIntegrationResponse, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	var template infraintegration.Template
	var endpoint string
	var config, credential map[string]any
	var instance *ent.Integration
	var err error
	if id := req.GetIntegrationId(); id > 0 {
		instance, err = uc.repo.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		template, err = uc.registry.MustGet(instance.TemplateKey)
		if err != nil {
			return nil, err
		}
		config, err = cloneMap(instance.Config)
		if err != nil {
			return nil, err
		}
		endpoint = instance.Endpoint
		credential, _, err = uc.repo.LoadCredential(ctx, instance.ID)
		if err != nil {
			return nil, err
		}
	} else if input := req.GetInput(); input != nil {
		template, err = uc.registry.MustGet(input.GetTemplateKey())
		if err != nil {
			return nil, err
		}
		config, credential = structMap(input.GetConfig()), credentialData(input.GetCredential())
		endpoint = resolveIntegrationEndpoint(template.Definition().DefaultEndpoint, input.GetEndpoint(), config)
	} else {
		return nil, errors.BadRequest("INTEGRATION_TEST_TARGET", "integration_id 或 input 不能为空")
	}
	if err := template.Validate(endpoint, config, credential); err != nil {
		return nil, errors.BadRequest("INTEGRATION_CONFIG", err.Error())
	}
	result, err := template.TestConnection(ctx, endpoint, config, credential)
	if err != nil {
		return nil, err
	}
	if instance != nil {
		status := string(instance.Status)
		health := IntegrationHealthUnhealthy
		if result.Success {
			health = IntegrationHealthHealthy
			if status == IntegrationStatusError {
				status = IntegrationStatusDraft
			}
		} else if status != IntegrationStatusDisabled {
			status = IntegrationStatusError
		}
		if _, updateErr := uc.repo.SetIntegrationTestResult(ctx, instance.ID, status, health, result, time.Now()); updateErr != nil {
			uc.log.Error("failed to persist integration test result", "integration_id", instance.ID, "err", updateErr)
		}
	}
	return &v1.TestIntegrationResponse{Success: result.Success, Message: result.Message, ErrorCode: result.ErrorCode, LatencyMs: result.LatencyMS}, nil
}

func (uc *IntegrationUsecase) ListIntegrationCapabilities(ctx context.Context, req *v1.ListIntegrationCapabilitiesRequest) (*v1.ListIntegrationCapabilitiesResponse, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	if _, err := uc.repo.FindByID(ctx, req.GetIntegrationId()); err != nil {
		return nil, err
	}
	items, err := uc.repo.ListCapabilities(ctx, req.GetIntegrationId())
	if err != nil {
		return nil, err
	}
	keyword := strings.ToLower(strings.TrimSpace(req.GetKeyword()))
	filtered := make([]*v1.IntegrationCapability, 0, len(items))
	for _, item := range items {
		if req.Category != nil && req.GetCategory() != v1.CapabilityCategory_CAPABILITY_CATEGORY_UNSPECIFIED && capabilityCategoryToProto(string(item.Category)) != req.GetCategory() {
			continue
		}
		if req.Status != nil && req.GetStatus() != v1.CapabilityStatus_CAPABILITY_STATUS_UNSPECIFIED && capabilityStatusToProto(string(item.Status)) != req.GetStatus() {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(item.Name+" "+item.ExternalID+" "+item.CapabilityType), keyword) {
			continue
		}
		filtered = append(filtered, capabilityToProto(item))
	}
	return &v1.ListIntegrationCapabilitiesResponse{Items: filtered, Total: int32(len(filtered))}, nil
}

func (uc *IntegrationUsecase) GetIntegrationCapability(ctx context.Context, req *v1.GetIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindCapabilityByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return capabilityToProto(item), nil
}

func (uc *IntegrationUsecase) CreateIntegrationCapability(ctx context.Context, req *v1.CreateIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	tenantID, _, err := integrationIdentity(ctx)
	if err != nil {
		return nil, err
	}
	instance, err := uc.repo.FindByID(ctx, req.GetIntegrationId())
	if err != nil {
		return nil, err
	}
	template, err := uc.registry.MustGet(instance.TemplateKey)
	if err != nil {
		return nil, errors.BadRequest("INTEGRATION_TEMPLATE", err.Error())
	}
	service, ok := template.Definition().Service(infraintegration.ServiceType(req.GetCapabilityType()))
	if !ok {
		return nil, errors.BadRequest("CAPABILITY_TYPE", fmt.Sprintf("提供方 %q 不支持服务 %q", instance.TemplateKey, req.GetCapabilityType()))
	}
	if !service.Discoverable || strings.TrimSpace(service.AdapterKey) == "" {
		return nil, errors.BadRequest("CAPABILITY_TYPE", fmt.Sprintf("服务 %q 无法在 MindCore 中执行", req.GetCapabilityType()))
	}
	capability, err := capabilityFromCreateRequest(tenantID, service.AdapterKey, req)
	if err != nil {
		return nil, err
	}
	created, err := uc.repo.CreateCapability(ctx, capability)
	if err != nil {
		return nil, err
	}
	return capabilityToProto(created), nil
}

func (uc *IntegrationUsecase) UpdateIntegrationCapability(ctx context.Context, req *v1.UpdateIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindCapabilityByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if req.ExternalId != nil {
		item.ExternalID = strings.TrimSpace(req.GetExternalId())
	}
	if req.Name != nil {
		item.Name = strings.TrimSpace(req.GetName())
	}
	if req.Description != nil {
		item.Description = strings.TrimSpace(req.GetDescription())
	}
	if req.ExecutionMode != nil {
		if err := setCapabilityExecutionMode(item, req.GetExecutionMode()); err != nil {
			return nil, err
		}
	}
	if req.IsDefault != nil {
		item.IsDefault = req.GetIsDefault()
	}
	if req.Priority != nil {
		item.Priority = int(req.GetPriority())
	}
	if req.ContextWindow != nil {
		value := int64(req.GetContextWindow())
		item.ContextWindow = &value
	}
	if req.MaxOutputTokens != nil {
		value := int64(req.GetMaxOutputTokens())
		item.MaxOutputTokens = &value
	}
	if req.Dimensions != nil {
		value := int64(req.GetDimensions())
		item.Dimensions = &value
	}
	if req.Features != nil {
		item.Features = req.GetFeatures()
	}
	if req.InputModalities != nil {
		item.InputModalities = req.GetInputModalities()
	}
	if req.OutputModalities != nil {
		item.OutputModalities = req.GetOutputModalities()
	}
	if req.SupportedFormats != nil {
		item.SupportedFormats = req.GetSupportedFormats()
	}
	if req.BillingRates != nil {
		item.BillingRates = billingRatesFromProto(req.GetBillingRates())
	}
	if req.MetadataAvailable != nil {
		item.MetadataAvailable = req.GetMetadataAvailable()
	}
	if err := validateCapability(item); err != nil {
		return nil, err
	}
	updated, err := uc.repo.UpdateCapability(ctx, item)
	if err != nil {
		return nil, err
	}
	return capabilityToProto(updated), nil
}

func (uc *IntegrationUsecase) DeleteIntegrationCapability(ctx context.Context, req *v1.DeleteIntegrationCapabilityRequest) (*emptypb.Empty, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.FindCapabilityByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	refs, err := uc.repo.FindCapabilityReferences(ctx, item.IntegrationID, item.ID)
	if err != nil {
		return nil, err
	}
	if len(refs) > 0 {
		return nil, integrationReferencedError(refs)
	}
	if err := uc.repo.DeleteCapability(ctx, item.ID); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (uc *IntegrationUsecase) EnableIntegrationCapability(ctx context.Context, req *v1.ChangeCapabilityStatusRequest) (*v1.IntegrationCapability, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.SetCapabilityStatus(ctx, req.GetId(), CapabilityStatusActive)
	if err != nil {
		return nil, err
	}
	return capabilityToProto(item), nil
}

func (uc *IntegrationUsecase) DisableIntegrationCapability(ctx context.Context, req *v1.ChangeCapabilityStatusRequest) (*v1.IntegrationCapability, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	item, err := uc.repo.SetCapabilityStatus(ctx, req.GetId(), CapabilityStatusDisabled)
	if err != nil {
		return nil, err
	}
	return capabilityToProto(item), nil
}

func (uc *IntegrationUsecase) DiscoverIntegrationCapabilities(ctx context.Context, req *v1.DiscoverIntegrationCapabilitiesRequest) (*v1.DiscoverIntegrationCapabilitiesResponse, error) {
	if _, _, err := integrationIdentity(ctx); err != nil {
		return nil, err
	}
	var template infraintegration.Template
	var endpoint string
	var config, credential map[string]any
	var err error
	if id := req.GetIntegrationId(); id > 0 {
		instance, findErr := uc.repo.FindByID(ctx, id)
		if findErr != nil {
			return nil, findErr
		}
		template, err = uc.registry.MustGet(instance.TemplateKey)
		if err != nil {
			return nil, err
		}
		config, err = cloneMap(instance.Config)
		if err != nil {
			return nil, err
		}
		endpoint = instance.Endpoint
		credential, _, err = uc.repo.LoadCredential(ctx, instance.ID)
		if err != nil {
			return nil, err
		}
	} else if input := req.GetInput(); input != nil {
		template, err = uc.registry.MustGet(strings.TrimSpace(input.GetTemplateKey()))
		if err != nil {
			return nil, errors.BadRequest("INTEGRATION_TEMPLATE", err.Error())
		}
		config, credential = structMap(input.GetConfig()), credentialData(input.GetCredential())
		endpoint = resolveIntegrationEndpoint(template.Definition().DefaultEndpoint, input.GetEndpoint(), config)
	} else {
		return nil, errors.BadRequest("INTEGRATION_DISCOVERY_TARGET", "integration_id 或 input 不能为空")
	}
	// Model catalogs can require a remote round trip. Keep discovery bounded,
	// but do not make a healthy provider fail because of a 1s budget.
	discoveryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	discovered, err := template.DiscoverCapabilities(discoveryCtx, endpoint, config, credential)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.DiscoveredCapability, 0, len(discovered))
	for _, item := range discovered {
		items = append(items, &v1.DiscoveredCapability{
			Category:          domainCategoryToProto(item.Category),
			CapabilityType:    item.CapabilityType,
			ExternalId:        item.ExternalID,
			Name:              item.Name,
			Description:       item.Description,
			ExecutionMode:     executionModeStringToProto(item.ExecutionMode),
			Features:          item.Features,
			InputModalities:   item.InputModalities,
			OutputModalities:  item.OutputModalities,
			ContextWindow:     item.ContextWindow,
			MaxOutputTokens:   item.MaxOutputTokens,
			MetadataAvailable: item.MetadataAvailable,
			BillingRates:      billingRatesToProto(item.BillingRates),
		})
	}
	return &v1.DiscoverIntegrationCapabilitiesResponse{Items: items}, nil
}

func billingRatesToProto(rates []infraintegration.BillingRate) []*v1.CapabilityBillingRate {
	result := make([]*v1.CapabilityBillingRate, 0, len(rates))
	for _, rate := range rates {
		result = append(result, &v1.CapabilityBillingRate{
			Metric:       billingMetricToProto(rate.Metric),
			UnitQuantity: rate.UnitQuantity,
			Price:        rate.Price,
			Currency:     rate.Currency,
		})
	}
	return result
}

func billingRatesFromProto(rates []*v1.CapabilityBillingRate) []map[string]any {
	if len(rates) == 0 {
		return []map[string]any{}
	}
	result := make([]map[string]any, 0, len(rates))
	for _, rate := range rates {
		if rate == nil || rate.GetUnitQuantity() <= 0 {
			continue
		}
		metric := billingMetricFromProto(rate.GetMetric())
		if metric == "UNSPECIFIED" {
			continue
		}
		item := map[string]any{
			"metric":        metric,
			"unit_quantity": rate.GetUnitQuantity(),
			"currency":      strings.TrimSpace(rate.GetCurrency()),
		}
		if rate.Price != nil {
			item["price"] = rate.GetPrice()
		}
		result = append(result, item)
	}
	return result
}

func billingRatesToJSON(rates []map[string]interface{}) []map[string]any {
	if rates == nil {
		return []map[string]any{}
	}
	return rates
}

func billingRatesFromJSON(rates []map[string]interface{}) []*v1.CapabilityBillingRate {
	result := make([]*v1.CapabilityBillingRate, 0, len(rates))
	for _, rate := range rates {
		metric, _ := rate["metric"].(string)
		metricValue := billingMetricFromString(metric)
		if metricValue == v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_UNSPECIFIED {
			continue
		}
		unitQuantity, ok := jsonInt64(rate["unit_quantity"])
		if !ok || unitQuantity <= 0 {
			continue
		}
		item := &v1.CapabilityBillingRate{
			Metric:       metricValue,
			UnitQuantity: unitQuantity,
			Currency:     strings.TrimSpace(stringValue(rate["currency"])),
		}
		if price, ok := jsonFloat64(rate["price"]); ok {
			item.Price = &price
		}
		result = append(result, item)
	}
	return result
}

func billingMetricFromProto(metric v1.CapabilityBillingMetric) string {
	return strings.TrimPrefix(metric.String(), "CAPABILITY_BILLING_METRIC_")
}

func billingMetricFromString(metric string) v1.CapabilityBillingMetric {
	value := v1.CapabilityBillingMetric_value["CAPABILITY_BILLING_METRIC_"+strings.ToUpper(strings.TrimSpace(metric))]
	return v1.CapabilityBillingMetric(value)
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func jsonInt64(value any) (int64, bool) {
	switch typed := value.(type) {
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case float64:
		return int64(typed), typed == float64(int64(typed))
	case json.Number:
		parsed, err := typed.Int64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func jsonFloat64(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func billingMetricToProto(metric infraintegration.BillingMetric) v1.CapabilityBillingMetric {
	switch metric {
	case infraintegration.BillingMetricRequest:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_REQUEST
	case infraintegration.BillingMetricInputTokens:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_INPUT_TOKENS
	case infraintegration.BillingMetricOutputTokens:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS
	case infraintegration.BillingMetricImage:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_IMAGE
	case infraintegration.BillingMetricVideo:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_VIDEO
	case infraintegration.BillingMetricAudioDurationMS:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS
	case infraintegration.BillingMetricCharacter:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_CHARACTER
	case infraintegration.BillingMetricDocumentPage:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE
	default:
		return v1.CapabilityBillingMetric_CAPABILITY_BILLING_METRIC_UNSPECIFIED
	}
}

func capabilityFromCreateRequest(tenantID int64, adapterKey string, req *v1.CreateIntegrationCapabilityRequest) (*ent.IntegrationCapability, error) {
	return capabilityFromInput(tenantID, req.GetIntegrationId(), adapterKey, &v1.IntegrationCapabilityInput{
		Category:          req.GetCategory(),
		CapabilityType:    req.GetCapabilityType(),
		ExternalId:        req.GetExternalId(),
		Name:              req.GetName(),
		Description:       req.GetDescription(),
		ExecutionMode:     req.GetExecutionMode(),
		IsDefault:         req.GetIsDefault(),
		Priority:          req.GetPriority(),
		ContextWindow:     req.ContextWindow,
		MaxOutputTokens:   req.MaxOutputTokens,
		Dimensions:        req.Dimensions,
		Features:          req.GetFeatures(),
		InputModalities:   req.GetInputModalities(),
		OutputModalities:  req.GetOutputModalities(),
		SupportedFormats:  req.GetSupportedFormats(),
		BillingRates:      req.GetBillingRates(),
		MetadataAvailable: req.GetMetadataAvailable(),
	})
}

func capabilityFromInput(tenantID, integrationID int64, adapterKey string, req *v1.IntegrationCapabilityInput) (*ent.IntegrationCapability, error) {
	capabilityType := strings.TrimSpace(req.GetCapabilityType())
	if capabilityType == "" || strings.TrimSpace(req.GetExternalId()) == "" || strings.TrimSpace(req.GetName()) == "" {
		return nil, errors.BadRequest("CAPABILITY_CONFIG", "capability_type、external_id 和 name 不能为空")
	}
	item := &ent.IntegrationCapability{
		TenantID:          tenantID,
		IntegrationID:     integrationID,
		CapabilityType:    capabilityType,
		AdapterKey:        strings.TrimSpace(adapterKey),
		ExternalID:        strings.TrimSpace(req.GetExternalId()),
		Name:              strings.TrimSpace(req.GetName()),
		Description:       strings.TrimSpace(req.GetDescription()),
		Status:            CapabilityStatusActive,
		IsDefault:         req.GetIsDefault(),
		Priority:          int(req.GetPriority()),
		Features:          req.GetFeatures(),
		InputModalities:   req.GetInputModalities(),
		OutputModalities:  req.GetOutputModalities(),
		SupportedFormats:  req.GetSupportedFormats(),
		BillingRates:      billingRatesFromProto(req.GetBillingRates()),
		MetadataAvailable: req.GetMetadataAvailable(),
	}
	if err := setCapabilityCategory(item, req.GetCategory()); err != nil {
		return nil, err
	}
	if err := setCapabilityExecutionMode(item, req.GetExecutionMode()); err != nil {
		return nil, err
	}
	if req.ContextWindow != nil {
		value := int64(req.GetContextWindow())
		item.ContextWindow = &value
	}
	if req.MaxOutputTokens != nil {
		value := int64(req.GetMaxOutputTokens())
		item.MaxOutputTokens = &value
	}
	if req.Dimensions != nil {
		value := int64(req.GetDimensions())
		item.Dimensions = &value
	}
	if err := validateCapability(item); err != nil {
		return nil, err
	}
	return item, nil
}

func validateCapability(item *ent.IntegrationCapability) error {
	if !isSupportedCapabilityType(string(item.Category), item.CapabilityType) {
		return errors.BadRequest("CAPABILITY_CONFIG", fmt.Sprintf("能力类型 %q 不适用于类别 %q", item.CapabilityType, item.Category))
	}
	if strings.TrimSpace(item.ExternalID) == "" || strings.TrimSpace(item.Name) == "" {
		return errors.BadRequest("CAPABILITY_CONFIG", "external_id 和 name 不能为空")
	}
	if strings.TrimSpace(item.AdapterKey) == "" {
		return errors.BadRequest("CAPABILITY_CONFIG", "adapter_key 不能为空")
	}
	if item.Priority < 0 {
		return errors.BadRequest("CAPABILITY_CONFIG", "优先级不能为负数")
	}
	acceptsTokenLimits := string(item.Category) == CapabilityCategoryModel || item.CapabilityType == "ocr"
	if item.ContextWindow != nil && (!acceptsTokenLimits || *item.ContextWindow <= 0) {
		return errors.BadRequest("CAPABILITY_CONFIG", "context_window 必须为正数，且仅适用于模型或 OCR 能力")
	}
	if item.MaxOutputTokens != nil && ((item.CapabilityType != "chat" && item.CapabilityType != "ocr") || *item.MaxOutputTokens <= 0) {
		return errors.BadRequest("CAPABILITY_CONFIG", "max_output_tokens 必须为正数，且仅适用于对话或 OCR 能力")
	}
	if item.Dimensions != nil && (item.CapabilityType != "embedding" || *item.Dimensions <= 0) {
		return errors.BadRequest("CAPABILITY_CONFIG", "dimensions 必须为正数，且仅适用于向量嵌入能力")
	}
	return nil
}

func isSupportedCapabilityType(category string, capabilityType string) bool {
	allowed := map[string]map[string]struct{}{
		CapabilityCategoryModel: {
			"chat": {}, "embedding": {}, "rerank": {},
		},
		CapabilityCategoryProcessor: {
			"asr": {}, "ocr": {}, "document_parse": {}, "web_search": {}, "audio_event": {},
		},
		CapabilityCategoryGeneration: {
			"image_generation": {}, "video_generation": {}, "tts": {}, "music_generation": {}, "realtime_voice": {},
		},
	}
	_, ok := allowed[category][capabilityType]
	return ok
}

func definitionSupportsCategory(def infraintegration.Definition, category infraintegration.CapabilityCategory) bool {
	for _, supported := range def.ServiceCategories() {
		if supported == category {
			return true
		}
	}
	return false
}

func buildCredentialMutation(input *v1.CredentialInput, def infraintegration.Definition, tenantID, userID int64, integrationName string, id int64) *CredentialMutation {
	if input == nil {
		return nil
	}
	name := strings.TrimSpace(input.GetName())
	if name == "" {
		name = integrationName + " 凭据"
	}
	payload := credentialData(input)
	return &CredentialMutation{
		ID:             id,
		TenantID:       tenantID,
		CreatorID:      userID,
		Name:           name,
		CredentialType: def.CredentialType,
		SchemaKey:      def.CredentialSchemaKey,
		SchemaVersion:  def.Version,
		Payload:        payload,
		DisplayHint:    credentialDisplayHint(payload),
		Status:         CredentialStatusUnverified,
	}
}

func resolveIntegrationEndpoint(defaultEndpoint, requestedEndpoint string, config map[string]any) string {
	if mode, _ := config["endpoint_mode"].(string); strings.TrimSpace(mode) == "custom" {
		return strings.TrimSpace(requestedEndpoint)
	} else if strings.Contains(strings.TrimSpace(mode), "://") {
		// Templates may expose a finite set of official endpoint URLs through a
		// select field. Keeping the selected URL in config lets one provider offer
		// multiple official gateways without teaching the generic usecase about
		// provider-specific names.
		return strings.TrimSpace(mode)
	}
	if endpoint := strings.TrimSpace(defaultEndpoint); endpoint != "" {
		return endpoint
	}
	return strings.TrimSpace(requestedEndpoint)
}

func integrationIdentity(ctx context.Context) (int64, int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, 0, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	userID := claims.UserID
	if tenantID <= 0 {
		return 0, 0, authz.ErrForbidden
	}
	return tenantID, userID, nil
}

func credentialID(instance *ent.Integration) int64 {
	if instance != nil && instance.CredentialID != nil {
		return *instance.CredentialID
	}
	return 0
}

func credentialData(input *v1.CredentialInput) map[string]any {
	if input == nil || input.GetData() == nil {
		return map[string]any{}
	}
	return input.GetData().AsMap()
}

func credentialDisplayHint(payload map[string]any) string {
	for _, key := range []string{"api_key", "token", "access_key"} {
		value, _ := payload[key].(string)
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if len(value) <= 4 {
			return "••••"
		}
		return "••••" + value[len(value)-4:]
	}
	return "已配置"
}

func integrationReferencedError(refs []IntegrationReference) error {
	first := refs[0]
	resourceType := "资源"
	switch first.ResourceType {
	case "agent":
		resourceType = "智能体"
	case "workflow":
		resourceType = "工作流"
	}
	message := fmt.Sprintf("能力正被%s %q（%d）引用", resourceType, first.ResourceName, first.ResourceID)
	if len(refs) > 1 {
		message += fmt.Sprintf("，以及其他 %d 个资源", len(refs)-1)
	}
	return errors.BadRequest("INTEGRATION_REFERENCED", message)
}

func integrationToProto(instance *ent.Integration) *v1.Integration {
	if instance == nil {
		return nil
	}
	capabilities := make([]*v1.IntegrationCapability, 0, len(instance.Edges.Capabilities))
	for _, item := range instance.Edges.Capabilities {
		capabilities = append(capabilities, capabilityToProto(item))
	}
	sort.Slice(capabilities, func(i, j int) bool {
		if capabilities[i].Priority != capabilities[j].Priority {
			return capabilities[i].Priority < capabilities[j].Priority
		}
		return capabilities[i].Name < capabilities[j].Name
	})
	return &v1.Integration{
		Id:                instance.ID,
		TenantId:          instance.TenantID,
		CreatorId:         instance.CreatorID,
		TemplateKey:       instance.TemplateKey,
		ProviderKey:       instance.ProviderKey,
		DefinitionVersion: int32(instance.DefinitionVersion),
		Name:              instance.Name,
		Description:       instance.Description,
		Endpoint:          instance.Endpoint,
		Region:            instance.Region,
		Config:            mapToStruct(instance.Config),
		Status:            integrationStatusToProto(string(instance.Status)),
		Health:            integrationHealthToProto(string(instance.HealthStatus)),
		LastTestAt:        timeToProto(instance.LastTestAt),
		LastErrorCode:     instance.LastErrorCode,
		LastErrorMessage:  instance.LastErrorMessage,
		Credential:        credentialToProto(instance.Edges.Credential),
		Capabilities:      capabilities,
		CreatedAt:         timestamppb.New(instance.CreatedAt),
		UpdatedAt:         timestamppb.New(instance.UpdatedAt),
	}
}

func integrationSummaryToProto(instance *ent.Integration) *v1.IntegrationSummary {
	categories := map[v1.CapabilityCategory]struct{}{}
	for _, item := range instance.Edges.Capabilities {
		categories[capabilityCategoryToProto(string(item.Category))] = struct{}{}
	}
	categoryList := make([]v1.CapabilityCategory, 0, len(categories))
	for category := range categories {
		categoryList = append(categoryList, category)
	}
	sort.Slice(categoryList, func(i, j int) bool { return categoryList[i] < categoryList[j] })
	return &v1.IntegrationSummary{
		Id:                   instance.ID,
		TemplateKey:          instance.TemplateKey,
		ProviderKey:          instance.ProviderKey,
		Name:                 instance.Name,
		Description:          instance.Description,
		Endpoint:             instance.Endpoint,
		Region:               instance.Region,
		Status:               integrationStatusToProto(string(instance.Status)),
		Health:               integrationHealthToProto(string(instance.HealthStatus)),
		CapabilityCategories: categoryList,
		CapabilityCount:      int32(len(instance.Edges.Capabilities)),
		LastTestAt:           timeToProto(instance.LastTestAt),
		CreatedAt:            timestamppb.New(instance.CreatedAt),
		UpdatedAt:            timestamppb.New(instance.UpdatedAt),
	}
}

func capabilityToProto(item *ent.IntegrationCapability) *v1.IntegrationCapability {
	if item == nil {
		return nil
	}
	result := &v1.IntegrationCapability{
		Id:                item.ID,
		IntegrationId:     item.IntegrationID,
		Category:          capabilityCategoryToProto(string(item.Category)),
		CapabilityType:    item.CapabilityType,
		AdapterKey:        item.AdapterKey,
		ExternalId:        item.ExternalID,
		Name:              item.Name,
		Description:       item.Description,
		ExecutionMode:     capabilityExecutionModeToProto(string(item.ExecutionMode)),
		Status:            capabilityStatusToProto(string(item.Status)),
		IsDefault:         item.IsDefault,
		Priority:          int32(item.Priority),
		Features:          item.Features,
		InputModalities:   item.InputModalities,
		OutputModalities:  item.OutputModalities,
		SupportedFormats:  item.SupportedFormats,
		BillingRates:      billingRatesFromJSON(item.BillingRates),
		MetadataAvailable: item.MetadataAvailable,
		CreatedAt:         timestamppb.New(item.CreatedAt),
		UpdatedAt:         timestamppb.New(item.UpdatedAt),
	}
	if item.ContextWindow != nil {
		value := int32(*item.ContextWindow)
		result.ContextWindow = &value
	}
	if item.MaxOutputTokens != nil {
		value := int32(*item.MaxOutputTokens)
		result.MaxOutputTokens = &value
	}
	if item.Dimensions != nil {
		value := int32(*item.Dimensions)
		result.Dimensions = &value
	}
	return result
}

func credentialToProto(item *ent.Credential) *v1.CredentialSummary {
	if item == nil {
		return nil
	}
	return &v1.CredentialSummary{Id: item.ID, Name: item.Name, CredentialType: item.CredentialType, DisplayHint: item.DisplayHint, Status: item.Status.String(), LastValidatedAt: timeToProto(item.LastValidatedAt)}
}

func valueToStruct(value any) (*structpb.Struct, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return structpb.NewStruct(payload)
}

func mapToStruct(value map[string]any) *structpb.Struct {
	result, _ := structpb.NewStruct(value)
	return result
}

func structMap(value *structpb.Struct) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value.AsMap()
}

func cloneMap(value map[string]any) (map[string]any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("clone integration config: %w", err)
	}
	result := map[string]any{}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("clone integration config: %w", err)
	}
	return result, nil
}

func timeToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}

func protoCategoryToDomain(value v1.CapabilityCategory, allowEmpty bool) (infraintegration.CapabilityCategory, error) {
	switch value {
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_UNSPECIFIED:
		if allowEmpty {
			return "", nil
		}
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_MODEL:
		return infraintegration.CapabilityCategoryModel, nil
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_PROCESSOR:
		return infraintegration.CapabilityCategoryProcessor, nil
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_GENERATION:
		return infraintegration.CapabilityCategoryGeneration, nil
	}
	return "", errors.BadRequest("CAPABILITY_CATEGORY", "能力类别无效")
}

func domainCategoryToProto(value infraintegration.CapabilityCategory) v1.CapabilityCategory {
	switch value {
	case infraintegration.CapabilityCategoryModel:
		return v1.CapabilityCategory_CAPABILITY_CATEGORY_MODEL
	case infraintegration.CapabilityCategoryProcessor:
		return v1.CapabilityCategory_CAPABILITY_CATEGORY_PROCESSOR
	case infraintegration.CapabilityCategoryGeneration:
		return v1.CapabilityCategory_CAPABILITY_CATEGORY_GENERATION
	default:
		return v1.CapabilityCategory_CAPABILITY_CATEGORY_UNSPECIFIED
	}
}

func protoServiceTypesToDomain(values []v1.IntegrationServiceType) ([]infraintegration.ServiceType, error) {
	result := make([]infraintegration.ServiceType, 0, len(values))
	seen := make(map[infraintegration.ServiceType]struct{}, len(values))
	for _, value := range values {
		serviceType, err := protoServiceTypeToDomain(value)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[serviceType]; exists {
			continue
		}
		seen[serviceType] = struct{}{}
		result = append(result, serviceType)
	}
	return result, nil
}

func protoServiceTypeToDomain(value v1.IntegrationServiceType) (infraintegration.ServiceType, error) {
	switch value {
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_CHAT:
		return infraintegration.ServiceTypeChat, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_EMBEDDING:
		return infraintegration.ServiceTypeEmbedding, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_RERANK:
		return infraintegration.ServiceTypeRerank, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_IMAGE_GENERATION:
		return infraintegration.ServiceTypeImageGeneration, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_VIDEO_GENERATION:
		return infraintegration.ServiceTypeVideoGeneration, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_ASR:
		return infraintegration.ServiceTypeASR, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_TTS:
		return infraintegration.ServiceTypeTTS, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_OCR:
		return infraintegration.ServiceTypeOCR, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_DOCUMENT_PARSE:
		return infraintegration.ServiceTypeDocumentParse, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_WEB_SEARCH:
		return infraintegration.ServiceTypeWebSearch, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_MUSIC_GENERATION:
		return infraintegration.ServiceTypeMusicGeneration, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_REALTIME_VOICE:
		return infraintegration.ServiceTypeRealtimeVoice, nil
	case v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_AUDIO_EVENT:
		return infraintegration.ServiceTypeAudioEvent, nil
	default:
		return "", errors.BadRequest("INTEGRATION_SERVICE_TYPE", "集成服务类型无效")
	}
}

func domainServiceTypeToProto(value infraintegration.ServiceType) v1.IntegrationServiceType {
	switch value {
	case infraintegration.ServiceTypeChat:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_CHAT
	case infraintegration.ServiceTypeEmbedding:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_EMBEDDING
	case infraintegration.ServiceTypeRerank:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_RERANK
	case infraintegration.ServiceTypeImageGeneration:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_IMAGE_GENERATION
	case infraintegration.ServiceTypeVideoGeneration:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_VIDEO_GENERATION
	case infraintegration.ServiceTypeASR:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_ASR
	case infraintegration.ServiceTypeTTS:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_TTS
	case infraintegration.ServiceTypeOCR:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_OCR
	case infraintegration.ServiceTypeDocumentParse:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_DOCUMENT_PARSE
	case infraintegration.ServiceTypeWebSearch:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_WEB_SEARCH
	case infraintegration.ServiceTypeMusicGeneration:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_MUSIC_GENERATION
	case infraintegration.ServiceTypeRealtimeVoice:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_REALTIME_VOICE
	case infraintegration.ServiceTypeAudioEvent:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_AUDIO_EVENT
	default:
		return v1.IntegrationServiceType_INTEGRATION_SERVICE_TYPE_UNSPECIFIED
	}
}

func setCapabilityCategory(item *ent.IntegrationCapability, value v1.CapabilityCategory) error {
	switch value {
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_MODEL:
		item.Category = CapabilityCategoryModel
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_PROCESSOR:
		item.Category = CapabilityCategoryProcessor
	case v1.CapabilityCategory_CAPABILITY_CATEGORY_GENERATION:
		item.Category = CapabilityCategoryGeneration
	default:
		return errors.BadRequest("CAPABILITY_CATEGORY", "能力类别无效")
	}
	return nil
}

func capabilityCategoryToProto(value string) v1.CapabilityCategory {
	return domainCategoryToProto(infraintegration.CapabilityCategory(value))
}

func setCapabilityExecutionMode(item *ent.IntegrationCapability, value v1.CapabilityExecutionMode) error {
	switch value {
	case v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_UNSPECIFIED, v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_SYNC:
		item.ExecutionMode = CapabilityExecutionModeSync
	case v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_ASYNC:
		item.ExecutionMode = CapabilityExecutionModeAsync
	case v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_STREAMING:
		item.ExecutionMode = CapabilityExecutionModeStreaming
	default:
		return errors.BadRequest("CAPABILITY_EXECUTION_MODE", "执行模式无效")
	}
	return nil
}

func capabilityExecutionModeToProto(value string) v1.CapabilityExecutionMode {
	return executionModeStringToProto(value)
}

func executionModeStringToProto(value string) v1.CapabilityExecutionMode {
	switch value {
	case CapabilityExecutionModeAsync:
		return v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_ASYNC
	case CapabilityExecutionModeStreaming:
		return v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_STREAMING
	default:
		return v1.CapabilityExecutionMode_CAPABILITY_EXECUTION_MODE_SYNC
	}
}

func integrationStatusToProto(value string) v1.IntegrationStatus {
	switch value {
	case IntegrationStatusActive:
		return v1.IntegrationStatus_INTEGRATION_STATUS_ACTIVE
	case IntegrationStatusDisabled:
		return v1.IntegrationStatus_INTEGRATION_STATUS_DISABLED
	case IntegrationStatusError:
		return v1.IntegrationStatus_INTEGRATION_STATUS_ERROR
	default:
		return v1.IntegrationStatus_INTEGRATION_STATUS_DRAFT
	}
}

func protoIntegrationStatusToString(value v1.IntegrationStatus) (string, error) {
	switch value {
	case v1.IntegrationStatus_INTEGRATION_STATUS_DRAFT:
		return IntegrationStatusDraft, nil
	case v1.IntegrationStatus_INTEGRATION_STATUS_ACTIVE:
		return IntegrationStatusActive, nil
	case v1.IntegrationStatus_INTEGRATION_STATUS_DISABLED:
		return IntegrationStatusDisabled, nil
	case v1.IntegrationStatus_INTEGRATION_STATUS_ERROR:
		return IntegrationStatusError, nil
	default:
		return "", errors.BadRequest("INTEGRATION_STATUS", "集成状态无效")
	}
}

func integrationHealthToProto(value string) v1.IntegrationHealth {
	switch value {
	case IntegrationHealthHealthy:
		return v1.IntegrationHealth_INTEGRATION_HEALTH_HEALTHY
	case IntegrationHealthUnhealthy:
		return v1.IntegrationHealth_INTEGRATION_HEALTH_UNHEALTHY
	default:
		return v1.IntegrationHealth_INTEGRATION_HEALTH_UNKNOWN
	}
}

func protoIntegrationHealthToString(value v1.IntegrationHealth) (string, error) {
	switch value {
	case v1.IntegrationHealth_INTEGRATION_HEALTH_UNKNOWN:
		return IntegrationHealthUnknown, nil
	case v1.IntegrationHealth_INTEGRATION_HEALTH_HEALTHY:
		return IntegrationHealthHealthy, nil
	case v1.IntegrationHealth_INTEGRATION_HEALTH_UNHEALTHY:
		return IntegrationHealthUnhealthy, nil
	default:
		return "", errors.BadRequest("INTEGRATION_HEALTH", "集成健康状态无效")
	}
}

func capabilityStatusToProto(value string) v1.CapabilityStatus {
	switch value {
	case CapabilityStatusActive:
		return v1.CapabilityStatus_CAPABILITY_STATUS_ACTIVE
	case CapabilityStatusDisabled:
		return v1.CapabilityStatus_CAPABILITY_STATUS_DISABLED
	case CapabilityStatusError:
		return v1.CapabilityStatus_CAPABILITY_STATUS_ERROR
	default:
		return v1.CapabilityStatus_CAPABILITY_STATUS_UNSPECIFIED
	}
}
