package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ConfigurationService struct {
	v1.UnimplementedConfigurationServiceServer
	uc *biz.ConfigurationUsecase
}

func NewConfigurationService(uc *biz.ConfigurationUsecase) *ConfigurationService {
	return &ConfigurationService{
		uc: uc,
	}
}

func (s *ConfigurationService) GetConfiguration(ctx context.Context, req *v1.GetConfigurationRequest) (*v1.Configuration, error) {
	return s.uc.GetConfiguration(ctx, req)
}

func (s *ConfigurationService) GetConfigurationByGroup(ctx context.Context, req *v1.GetConfigurationByGroupRequest) (*v1.ConfigurationList, error) {
	return s.uc.GetConfigurationByGroupFromProto(ctx, req)
}

func (s *ConfigurationService) ListConfigurations(ctx context.Context, req *v1.ListConfigurationsRequest) (*v1.ConfigurationList, error) {
	return s.uc.ListConfigurations(ctx, req)
}

func (s *ConfigurationService) CreateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	return s.uc.CreateConfiguration(ctx, req)
}

func (s *ConfigurationService) UpdateConfiguration(ctx context.Context, req *v1.Configuration) (*v1.Configuration, error) {
	return s.uc.UpdateConfiguration(ctx, req)
}

func (s *ConfigurationService) DeleteConfiguration(ctx context.Context, req *v1.DeleteConfigurationRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteConfiguration(ctx, req)
}

func (s *ConfigurationService) BatchUpdateConfigurations(ctx context.Context, req *v1.BatchUpdateConfigurationsRequest) (*v1.ConfigurationList, error) {
	return s.uc.BatchUpdateConfigurations(ctx, req)
}

func (s *ConfigurationService) GetConfigurationValue(ctx context.Context, req *v1.GetConfigurationValueRequest) (*v1.GetConfigurationValueResponse, error) {
	return s.uc.GetConfigurationValueFromProto(ctx, req)
}

func (s *ConfigurationService) GetPublicLoginConfig(ctx context.Context, req *emptypb.Empty) (*v1.PublicLoginConfig, error) {
	return s.uc.GetPublicLoginConfigFromProto(ctx, req)
}

func (s *ConfigurationService) TestEmailConfig(ctx context.Context, req *v1.TestEmailConfigRequest) (*emptypb.Empty, error) {
	return s.uc.TestEmailConfig(ctx, req)
}

func (s *ConfigurationService) TestSMSConfig(ctx context.Context, req *v1.TestSMSConfigRequest) (*emptypb.Empty, error) {
	return s.uc.TestSMSConfig(ctx, req)
}
