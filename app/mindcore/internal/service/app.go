package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// AppService is the app service.
type AppService struct {
	v1.UnimplementedAppServiceServer

	uc  *biz.AppUsecase
	log *log.Helper
}

// NewAppService new a AppService.
func NewAppService(uc *biz.AppUsecase, logger log.Logger) *AppService {
	return &AppService{uc: uc, log: log.NewHelper(logger)}
}

func (s *AppService) CreateApp(ctx context.Context, req *v1.CreateAppRequest) (*v1.App, error) {
	return s.uc.CreateApp(ctx, req)
}

func (s *AppService) GetApp(ctx context.Context, req *v1.GetAppRequest) (*v1.App, error) {
	return s.uc.GetApp(ctx, req)
}

func (s *AppService) UpdateApp(ctx context.Context, req *v1.UpdateAppRequest) (*v1.App, error) {
	return s.uc.UpdateApp(ctx, req)
}

func (s *AppService) ListApps(ctx context.Context, req *v1.ListAppsRequest) (*v1.ListAppsResponse, error) {
	return s.uc.ListApps(ctx, req)
}

func (s *AppService) DeleteApp(ctx context.Context, req *v1.DeleteAppRequest) (*v1.App, error) {
	return s.uc.DeleteApp(ctx, req)
}

func (s *AppService) PublishApp(ctx context.Context, req *v1.PublishAppRequest) (*v1.PublishAppResponse, error) {
	return s.uc.PublishAppForService(ctx, req)
}

func (s *AppService) GetAppPublishRecord(ctx context.Context, req *v1.GetAppPublishRecordRequest) (*v1.AppPublishRecord, error) {
	return s.uc.GetAppPublishRecord(ctx, req)
}

func (s *AppService) ListAppReleases(ctx context.Context, req *v1.ListAppReleasesRequest) (*v1.ListAppReleasesResponse, error) {
	return s.uc.ListAppReleases(ctx, req)
}

func (s *AppService) CopyApp(ctx context.Context, req *v1.CopyAppRequest) (*v1.App, error) {
	return s.uc.CopyApp(ctx, req)
}

func (s *AppService) GetOnlineAppData(ctx context.Context, req *v1.GetOnlineAppDataRequest) (*v1.GetOnlineAppDataResponse, error) {
	return s.uc.GetOnlineAppData(ctx, req)
}

func (s *AppService) ListAppConversationTemplates(ctx context.Context, req *v1.ListAppConversationTemplatesRequest) (*v1.ListAppConversationTemplatesResponse, error) {
	return s.uc.ListAppConversationTemplates(ctx, req)
}

func (s *AppService) SaveAppConversationTemplate(ctx context.Context, req *v1.SaveAppConversationTemplateRequest) (*v1.AppConversationTemplate, error) {
	return s.uc.SaveAppConversationTemplate(ctx, req)
}

func (s *AppService) DeleteAppConversationTemplate(ctx context.Context, req *v1.DeleteAppConversationTemplateRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteAppConversationTemplate(ctx, req)
}