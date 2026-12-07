package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type WebhookService struct {
	v1.UnimplementedWebhookServiceServer
	uc *biz.WebhookUsecase
}

func NewWebhookService(uc *biz.WebhookUsecase) *WebhookService {
	return &WebhookService{uc: uc}
}

func (s *WebhookService) ListWebhooks(ctx context.Context, _ *emptypb.Empty) (*v1.ListWebhooksResponse, error) {
	return s.uc.ListFromProto(ctx)
}

func (s *WebhookService) CreateWebhook(ctx context.Context, req *v1.CreateWebhookRequest) (*v1.CreateWebhookResponse, error) {
	return s.uc.CreateFromProto(ctx, req)
}

func (s *WebhookService) UpdateWebhook(ctx context.Context, req *v1.UpdateWebhookRequest) (*v1.WebhookConfig, error) {
	return s.uc.UpdateFromProto(ctx, req)
}

func (s *WebhookService) DeleteWebhook(ctx context.Context, req *v1.DeleteWebhookRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *WebhookService) ListWebhookDeliveries(ctx context.Context, req *v1.ListWebhookDeliveriesRequest) (*v1.ListWebhookDeliveriesResponse, error) {
	return s.uc.ListDeliveriesFromProto(ctx, req)
}

func (s *WebhookService) ReplayWebhookDelivery(ctx context.Context, req *v1.ReplayWebhookDeliveryRequest) (*v1.WebhookDeliveryRecord, error) {
	return s.uc.ReplayDeliveryFromProto(ctx, req.GetId())
}

func (s *WebhookService) TestWebhook(ctx context.Context, req *v1.TestWebhookRequest) (*v1.WebhookDeliveryRecord, error) {
	return s.uc.TestWebhookFromProto(ctx, req.GetId())
}
