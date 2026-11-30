package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// IntegrationService is the integration service.
type IntegrationService struct {
	v1.UnimplementedIntegrationServiceServer

	uc  *biz.IntegrationUsecase
	log *log.Helper
}

func NewIntegrationService(uc *biz.IntegrationUsecase, logger log.Logger) *IntegrationService {
	return &IntegrationService{uc: uc, log: log.NewHelper(logger)}
}

// Catalog

func (s *IntegrationService) ListIntegrationCatalog(ctx context.Context, req *v1.ListIntegrationCatalogRequest) (*v1.ListIntegrationCatalogResponse, error) {
	return s.uc.ListIntegrationCatalog(ctx, req)
}

// Instance CRUD

func (s *IntegrationService) GetIntegration(ctx context.Context, req *v1.GetIntegrationRequest) (*v1.Integration, error) {
	return s.uc.GetIntegration(ctx, req)
}

func (s *IntegrationService) CreateIntegration(ctx context.Context, req *v1.CreateIntegrationRequest) (*v1.Integration, error) {
	return s.uc.CreateIntegration(ctx, req)
}

func (s *IntegrationService) UpdateIntegration(ctx context.Context, req *v1.UpdateIntegrationRequest) (*v1.Integration, error) {
	return s.uc.UpdateIntegration(ctx, req)
}

func (s *IntegrationService) ListIntegrations(ctx context.Context, req *v1.ListIntegrationsRequest) (*v1.ListIntegrationsResponse, error) {
	return s.uc.ListIntegrations(ctx, req)
}

func (s *IntegrationService) DeleteIntegration(ctx context.Context, req *v1.DeleteIntegrationRequest) (*v1.Integration, error) {
	return s.uc.DeleteIntegration(ctx, req)
}

func (s *IntegrationService) TestIntegrationConnection(ctx context.Context, req *v1.TestIntegrationConnectionRequest) (*v1.TestIntegrationConnectionResponse, error) {
	return s.uc.TestIntegrationConnection(ctx, req)
}

func (s *IntegrationService) ListIntegrationItems(ctx context.Context, req *v1.ListIntegrationItemsRequest) (*v1.ListIntegrationItemsResponse, error) {
	return s.uc.ListIntegrationItems(ctx, req)
}

func (s *IntegrationService) CreateIntegrationItem(ctx context.Context, req *v1.CreateIntegrationItemRequest) (*v1.IntegrationItem, error) {
	return s.uc.CreateIntegrationItem(ctx, req)
}

func (s *IntegrationService) UpdateIntegrationItem(ctx context.Context, req *v1.UpdateIntegrationItemRequest) (*v1.IntegrationItem, error) {
	return s.uc.UpdateIntegrationItem(ctx, req)
}

func (s *IntegrationService) DeleteIntegrationItem(ctx context.Context, req *v1.DeleteIntegrationItemRequest) (*v1.IntegrationItem, error) {
	return s.uc.DeleteIntegrationItem(ctx, req)
}

func (s *IntegrationService) SetDefaultIntegrationItem(ctx context.Context, req *v1.SetDefaultIntegrationItemRequest) (*v1.IntegrationItem, error) {
	return s.uc.SetDefaultIntegrationItem(ctx, req)
}