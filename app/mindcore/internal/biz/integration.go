package biz

import (
	"context"
	"encoding/json"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entintegration "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	StatusUnconfigured = 0
	StatusConfigured   = 1
	StatusDisabled     = 2
	StatusError        = 3
)

type IntegrationRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Integration, error)
	FindByIDWithItems(ctx context.Context, id int64) (*ent.Integration, error)
	FindByIDPlain(ctx context.Context, id int64) (*ent.Integration, error)
	ListIntegrations(ctx context.Context, opts ...ListOption) ([]*ent.Integration, error)
	CountIntegrations(ctx context.Context, opts ListOptions) (int, error)
	CreateIntegration(ctx context.Context, instance *ent.Integration, items []*ent.IntegrationItem) (*ent.Integration, error)
	UpdateIntegration(ctx context.Context, instance *ent.Integration) (*ent.Integration, error)
	UpdateIntegrationTestStatus(ctx context.Context, id int64, status, lastTestStatus int, message, errorCode string, testedAt time.Time) error
	DeleteIntegration(ctx context.Context, id int64) error
	ListIntegrationItems(ctx context.Context, integrationID int64) ([]*ent.IntegrationItem, error)
	FindIntegrationItemByID(ctx context.Context, id int64) (*ent.IntegrationItem, error)
	CreateIntegrationItem(ctx context.Context, item *ent.IntegrationItem) (*ent.IntegrationItem, error)
	UpdateIntegrationItem(ctx context.Context, item *ent.IntegrationItem) (*ent.IntegrationItem, error)
	DeleteIntegrationItem(ctx context.Context, id int64) (*ent.IntegrationItem, error)
	SetDefaultIntegrationItem(ctx context.Context, id int64) (*ent.IntegrationItem, error)
}

type IntegrationUsecase struct {
	repo     IntegrationRepo
	registry *infraintegration.Registry
	log      *log.Helper
}

func NewIntegrationUsecase(repo IntegrationRepo, registry *infraintegration.Registry, logger log.Logger) *IntegrationUsecase {
	return &IntegrationUsecase{
		repo:     repo,
		registry: registry,
		log:      log.NewHelper(logger),
	}
}

// Service layer methods

func (uc *IntegrationUsecase) ListIntegrationCatalog(ctx context.Context, req *v1.ListIntegrationCatalogRequest) (*v1.ListIntegrationCatalogResponse, error) {
	templates := uc.registry.List(req.GetCategory(), req.GetIntegrationType())
	items := make([]*v1.IntegrationCatalogItem, 0, len(templates))
	for _, template := range templates {
		def := template.Definition()
		items = append(items, &v1.IntegrationCatalogItem{
			IntegrationType:        def.IntegrationType,
			IntegrationName:        def.IntegrationName,
			IntegrationDescription: def.IntegrationDescription,
			Category:               def.Category,
			ProviderType:           def.ProviderType,
			ProviderKey:            def.ProviderKey,
			Configurable:           def.Configurable,
			ConfigSchema:           infraintegration.MustJSON(template.ConfigSchema()),
			SecretSchema:           infraintegration.MustJSON(template.SecretSchema()),
			ItemSchema:             infraintegration.MustJSON(template.ItemSchema()),
			ProviderName:           def.ProviderName,
			ProviderDescription:    def.ProviderDescription,
		})
	}
	return &v1.ListIntegrationCatalogResponse{Items: items}, nil
}

func (uc *IntegrationUsecase) GetIntegration(ctx context.Context, req *v1.GetIntegrationRequest) (*v1.Integration, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	instance, err := uc.repo.FindByIDWithItems(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if instance.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	return convertIntegrationToProto(instance), nil
}

func (uc *IntegrationUsecase) CreateIntegration(ctx context.Context, req *v1.CreateIntegrationRequest) (*v1.Integration, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	template, err := uc.registry.MustGet(req.IntegrationType, req.ProviderType)
	if err != nil {
		return nil, err
	}
	if err := template.ValidateConfig(req.Config, req.Secret); err != nil {
		return nil, err
	}

	def := template.Definition()
	instance := &ent.Integration{
		TenantID:        actor.TenantID,
		Category:        entintegration.Category(def.Category),
		IntegrationType: entintegration.IntegrationType(req.IntegrationType),
		ProviderType:    entintegration.ProviderType(req.ProviderType),
		ProviderKey:     req.ProviderKey,
		Name:            req.Name,
		Description:     req.Description,
		Config:          req.Config,
		Secret:          req.Secret,
		Status:          StatusConfigured,
		Metadata:        req.Metadata,
	}
	if req.Config == "" && req.Secret == "" {
		instance.Status = StatusUnconfigured
	}

	items, err := buildCreateItems(actor.TenantID, 0, req.Items)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		defaultItems, err := template.DefaultItems(req.Config)
		if err != nil {
			return nil, err
		}
		items = buildTemplateItems(actor.TenantID, defaultItems)
	}

	created, err := uc.repo.CreateIntegration(ctx, instance, items)
	if err != nil {
		return nil, err
	}
	return convertIntegrationToProto(created), nil
}

func (uc *IntegrationUsecase) UpdateIntegration(ctx context.Context, req *v1.UpdateIntegrationRequest) (*v1.Integration, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindByIDPlain(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}

	configToValidate := existing.Config
	secretToValidate := existing.Secret
	if req.Config != nil {
		configToValidate = *req.Config
	}
	if req.Secret != nil && *req.Secret != `{"masked":true}` {
		secretToValidate = *req.Secret
	}
	template, err := uc.registry.MustGet(string(existing.IntegrationType), string(existing.ProviderType))
	if err != nil {
		return nil, err
	}
	if err := template.ValidateConfig(configToValidate, secretToValidate); err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Config != nil {
		existing.Config = *req.Config
	}
	if req.Secret != nil && *req.Secret != `{"masked":true}` {
		existing.Secret = *req.Secret
	}
	if req.Status != nil {
		existing.Status = int(*req.Status)
	}
	if req.ProviderKey != nil {
		existing.ProviderKey = *req.ProviderKey
	}
	if req.Metadata != nil {
		existing.Metadata = *req.Metadata
	}
	if req.Status == nil && existing.Status != StatusDisabled {
		existing.Status = StatusConfigured
		if existing.Config == "" && existing.Secret == "" {
			existing.Status = StatusUnconfigured
		}
	}

	updated, err := uc.repo.UpdateIntegration(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertIntegrationToProto(updated), nil
}

func (uc *IntegrationUsecase) ListIntegrations(ctx context.Context, req *v1.ListIntegrationsRequest) (*v1.ListIntegrationsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if req.Page < 1 {
		req.Page = 1
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}
	if req.Category != nil && *req.Category != "" {
		opts = append(opts, ListFilterByCategory(*req.Category))
	}
	if req.IntegrationType != nil && *req.IntegrationType != "" {
		opts = append(opts, ListFilterByType(*req.IntegrationType))
	}
	if req.ProviderType != nil && *req.ProviderType != "" {
		opts = append(opts, ListFilterByProviderType(*req.ProviderType))
	}
	if req.Status != nil {
		opts = append(opts, ListFilterByStatus(int(*req.Status)))
	}
	if req.Keyword != nil && *req.Keyword != "" {
		opts = append(opts, ListFilterByKeyword(*req.Keyword))
	}
	instances, err := uc.repo.ListIntegrations(ctx, opts...)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.Integration, 0, len(instances))
	for _, inst := range instances {
		if inst.TenantID == actor.TenantID {
			items = append(items, convertIntegrationToProto(inst))
		}
	}
	filterOpts := ListOptions{}
	for _, opt := range opts {
		opt(&filterOpts)
	}
	filterOpts.Offset = 0
	filterOpts.Limit = 0
	total, err := uc.repo.CountIntegrations(ctx, filterOpts)
	if err != nil {
		return nil, err
	}
	return &v1.ListIntegrationsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *IntegrationUsecase) DeleteIntegration(ctx context.Context, req *v1.DeleteIntegrationRequest) (*v1.Integration, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	if err := uc.repo.DeleteIntegration(ctx, req.Id); err != nil {
		return nil, err
	}
	return convertIntegrationToProto(existing), nil
}

func (uc *IntegrationUsecase) TestIntegrationConnection(ctx context.Context, req *v1.TestIntegrationConnectionRequest) (*v1.TestIntegrationConnectionResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	instance, err := uc.repo.FindByIDPlain(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if instance.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	template, err := uc.registry.MustGet(string(instance.IntegrationType), string(instance.ProviderType))
	if err != nil {
		return nil, err
	}
	result, err := template.TestConnection(ctx, instance.Config, instance.Secret)
	if err != nil {
		return nil, err
	}
	status := StatusError
	lastTestStatus := infraintegration.TestStatusFailed
	if result.Success {
		status = StatusConfigured
		lastTestStatus = infraintegration.TestStatusSuccess
	}
	if err := uc.repo.UpdateIntegrationTestStatus(ctx, instance.ID, status, lastTestStatus, result.Message, result.ErrorCode, time.Now()); err != nil {
		uc.log.Errorf("failed to update integration test status: %v", err)
	}
	return &v1.TestIntegrationConnectionResponse{
		Success:   result.Success,
		Message:   result.Message,
		ErrorCode: result.ErrorCode,
		LatencyMs: result.LatencyMS,
	}, nil
}

func (uc *IntegrationUsecase) ListIntegrationItems(ctx context.Context, req *v1.ListIntegrationItemsRequest) (*v1.ListIntegrationItemsResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	instance, err := uc.repo.FindByID(ctx, req.IntegrationId)
	if err != nil {
		return nil, err
	}
	if instance.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	items, err := uc.repo.ListIntegrationItems(ctx, req.IntegrationId)
	if err != nil {
		return nil, err
	}
	result := make([]*v1.IntegrationItem, 0, len(items))
	for _, item := range items {
		result = append(result, convertIntegrationItemToProto(item))
	}
	return &v1.ListIntegrationItemsResponse{Items: result, Total: int32(len(result))}, nil
}

func (uc *IntegrationUsecase) CreateIntegrationItem(ctx context.Context, req *v1.CreateIntegrationItemRequest) (*v1.IntegrationItem, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	instance, err := uc.repo.FindByID(ctx, req.IntegrationId)
	if err != nil {
		return nil, err
	}
	if instance.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	template, err := uc.registry.MustGet(string(instance.IntegrationType), string(instance.ProviderType))
	if err != nil {
		return nil, err
	}
	if err := template.ValidateItem(req.Data); err != nil {
		return nil, err
	}
	item := createRequestToEntItem(actor.TenantID, req.IntegrationId, req)
	created, err := uc.repo.CreateIntegrationItem(ctx, item)
	if err != nil {
		return nil, err
	}
	return convertIntegrationItemToProto(created), nil
}

func (uc *IntegrationUsecase) UpdateIntegrationItem(ctx context.Context, req *v1.UpdateIntegrationItemRequest) (*v1.IntegrationItem, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindIntegrationItemByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	parent, err := uc.repo.FindByIDPlain(ctx, existing.IntegrationID)
	if err != nil {
		return nil, err
	}
	template, err := uc.registry.MustGet(string(parent.IntegrationType), string(parent.ProviderType))
	if err != nil {
		return nil, err
	}
	if req.Data != nil {
		if err := template.ValidateItem(*req.Data); err != nil {
			return nil, err
		}
	}
	item := &ent.IntegrationItem{ID: req.Id, TenantID: actor.TenantID}
	if req.ItemKey != nil {
		item.ItemKey = *req.ItemKey
	}
	if req.Name != nil {
		item.Name = *req.Name
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.Status != nil {
		item.Status = int(*req.Status)
	} else {
		item.Status = -1
	}
	if req.IsDefault != nil {
		item.IsDefault = *req.IsDefault
	}
	if req.Priority != nil {
		item.Priority = int(*req.Priority)
	} else {
		item.Priority = -1
	}
	if req.Data != nil {
		item.Data = parseJSONMap(*req.Data)
	}
	updated, err := uc.repo.UpdateIntegrationItem(ctx, item)
	if err != nil {
		return nil, err
	}
	return convertIntegrationItemToProto(updated), nil
}

func (uc *IntegrationUsecase) DeleteIntegrationItem(ctx context.Context, req *v1.DeleteIntegrationItemRequest) (*v1.IntegrationItem, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindIntegrationItemByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	deleted, err := uc.repo.DeleteIntegrationItem(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertIntegrationItemToProto(deleted), nil
}

func (uc *IntegrationUsecase) SetDefaultIntegrationItem(ctx context.Context, req *v1.SetDefaultIntegrationItemRequest) (*v1.IntegrationItem, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	existing, err := uc.repo.FindIntegrationItemByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if existing.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	updated, err := uc.repo.SetDefaultIntegrationItem(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertIntegrationItemToProto(updated), nil
}

func buildCreateItems(tenantID, integrationID int64, requests []*v1.CreateIntegrationItemRequest) ([]*ent.IntegrationItem, error) {
	items := make([]*ent.IntegrationItem, 0, len(requests))
	for _, req := range requests {
		items = append(items, createRequestToEntItem(tenantID, integrationID, req))
	}
	return items, nil
}

func buildTemplateItems(tenantID int64, templates []infraintegration.ItemTemplate) []*ent.IntegrationItem {
	items := make([]*ent.IntegrationItem, 0, len(templates))
	for _, template := range templates {
		items = append(items, &ent.IntegrationItem{
			TenantID:    tenantID,
			ItemKey:     template.ItemKey,
			Name:        template.Name,
			Description: template.Description,
			Status:      int(template.Status),
			IsDefault:   template.IsDefault,
			Priority:    int(template.Priority),
			Data:        template.Data,
		})
	}
	return items
}

func createRequestToEntItem(tenantID, integrationID int64, req *v1.CreateIntegrationItemRequest) *ent.IntegrationItem {
	status := int(req.Status)
	if status == 0 {
		status = 1
	}
	return &ent.IntegrationItem{
		TenantID:      tenantID,
		IntegrationID: integrationID,
		ItemKey:       req.ItemKey,
		Name:          req.Name,
		Description:   req.Description,
		Status:        status,
		IsDefault:     req.IsDefault,
		Priority:      int(req.Priority),
		Data:          parseJSONMap(req.Data),
	}
}

func convertIntegrationToProto(m *ent.Integration) *v1.Integration {
	if m == nil {
		return nil
	}
	items := make([]*v1.IntegrationItem, 0, len(m.Edges.Items))
	for _, item := range m.Edges.Items {
		items = append(items, convertIntegrationItemToProto(item))
	}
	return &v1.Integration{
		Id:              m.ID,
		TenantId:        m.TenantID,
		Category:        string(m.Category),
		IntegrationType: string(m.IntegrationType),
		ProviderType:    string(m.ProviderType),
		ProviderKey:     m.ProviderKey,
		Name:            m.Name,
		Description:     m.Description,
		Config:          m.Config,
		Secret:          m.Secret,
		Status:          int32(m.Status),
		LastTestStatus:  int32(m.LastTestStatus),
		LastTestMessage: m.LastTestMessage,
		LastTestAt:      timestampOrNil(m.LastTestAt),
		LastErrorCode:   m.LastErrorCode,
		Metadata:        m.Metadata,
		Items:           items,
		CreatedAt:       timestamppb.New(m.CreatedAt),
		UpdatedAt:       timestamppb.New(m.UpdatedAt),
	}
}

func convertIntegrationItemToProto(m *ent.IntegrationItem) *v1.IntegrationItem {
	if m == nil {
		return nil
	}
	return &v1.IntegrationItem{
		Id:            m.ID,
		TenantId:      m.TenantID,
		IntegrationId: m.IntegrationID,
		ItemKey:       m.ItemKey,
		Name:          m.Name,
		Description:   m.Description,
		Status:        int32(m.Status),
		IsDefault:     m.IsDefault,
		Priority:      int32(m.Priority),
		Data:          infraintegration.MustJSON(m.Data),
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
}

func parseJSONMap(raw string) map[string]any {
	if raw == "" {
		return map[string]any{}
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return map[string]any{}
	}
	return value
}

func timestampOrNil(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}