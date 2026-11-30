package service

import (
	"context"
	"log/slog"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	"google.golang.org/protobuf/types/known/emptypb"
)

type IntegrationService struct {
	v1.UnimplementedIntegrationServiceServer
	uc  *integrationbiz.IntegrationUsecase
	log *slog.Logger
}

func NewIntegrationService(uc *integrationbiz.IntegrationUsecase, logger *slog.Logger) *IntegrationService {
	return &IntegrationService{uc: uc, log: logger}
}

func (s *IntegrationService) ListIntegrationTemplates(ctx context.Context, req *v1.ListIntegrationTemplatesRequest) (*v1.ListIntegrationTemplatesResponse, error) {
	return s.uc.ListIntegrationTemplates(ctx, req)
}

func (s *IntegrationService) GetIntegration(ctx context.Context, req *v1.GetIntegrationRequest) (*v1.Integration, error) {
	return s.uc.GetIntegration(ctx, req)
}

func (s *IntegrationService) ListIntegrations(ctx context.Context, req *v1.ListIntegrationsRequest) (*v1.ListIntegrationsResponse, error) {
	return s.uc.ListIntegrations(ctx, req)
}

func (s *IntegrationService) CreateIntegration(ctx context.Context, req *v1.CreateIntegrationRequest) (*v1.Integration, error) {
	return s.uc.CreateIntegration(ctx, req)
}

func (s *IntegrationService) UpdateIntegration(ctx context.Context, req *v1.UpdateIntegrationRequest) (*v1.Integration, error) {
	return s.uc.UpdateIntegration(ctx, req)
}

func (s *IntegrationService) DeleteIntegration(ctx context.Context, req *v1.DeleteIntegrationRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteIntegration(ctx, req)
}

func (s *IntegrationService) EnableIntegration(ctx context.Context, req *v1.ChangeIntegrationStatusRequest) (*v1.Integration, error) {
	return s.uc.EnableIntegration(ctx, req)
}

func (s *IntegrationService) DisableIntegration(ctx context.Context, req *v1.ChangeIntegrationStatusRequest) (*v1.Integration, error) {
	return s.uc.DisableIntegration(ctx, req)
}

func (s *IntegrationService) TestIntegration(ctx context.Context, req *v1.TestIntegrationRequest) (*v1.TestIntegrationResponse, error) {
	return s.uc.TestIntegration(ctx, req)
}

func (s *IntegrationService) ListIntegrationCapabilities(ctx context.Context, req *v1.ListIntegrationCapabilitiesRequest) (*v1.ListIntegrationCapabilitiesResponse, error) {
	return s.uc.ListIntegrationCapabilities(ctx, req)
}

func (s *IntegrationService) GetIntegrationCapability(ctx context.Context, req *v1.GetIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	return s.uc.GetIntegrationCapability(ctx, req)
}

func (s *IntegrationService) CreateIntegrationCapability(ctx context.Context, req *v1.CreateIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	return s.uc.CreateIntegrationCapability(ctx, req)
}

func (s *IntegrationService) UpdateIntegrationCapability(ctx context.Context, req *v1.UpdateIntegrationCapabilityRequest) (*v1.IntegrationCapability, error) {
	return s.uc.UpdateIntegrationCapability(ctx, req)
}

func (s *IntegrationService) DeleteIntegrationCapability(ctx context.Context, req *v1.DeleteIntegrationCapabilityRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteIntegrationCapability(ctx, req)
}

func (s *IntegrationService) EnableIntegrationCapability(ctx context.Context, req *v1.ChangeCapabilityStatusRequest) (*v1.IntegrationCapability, error) {
	return s.uc.EnableIntegrationCapability(ctx, req)
}

func (s *IntegrationService) DisableIntegrationCapability(ctx context.Context, req *v1.ChangeCapabilityStatusRequest) (*v1.IntegrationCapability, error) {
	return s.uc.DisableIntegrationCapability(ctx, req)
}

func (s *IntegrationService) DiscoverIntegrationCapabilities(ctx context.Context, req *v1.DiscoverIntegrationCapabilitiesRequest) (*v1.DiscoverIntegrationCapabilitiesResponse, error) {
	return s.uc.DiscoverIntegrationCapabilities(ctx, req)
}

func (s *IntegrationService) GetIntegrationUsageSummary(ctx context.Context, req *v1.GetIntegrationUsageSummaryRequest) (*v1.GetIntegrationUsageSummaryResponse, error) {
	return s.uc.GetIntegrationUsageSummary(ctx, req)
}

func (s *IntegrationService) GetIntegrationUsageTrend(ctx context.Context, req *v1.GetIntegrationUsageTrendRequest) (*v1.GetIntegrationUsageTrendResponse, error) {
	return s.uc.GetIntegrationUsageTrend(ctx, req)
}
