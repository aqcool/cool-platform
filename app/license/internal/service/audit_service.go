package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuditService struct {
	v1.UnimplementedAuditServiceServer
	uc *biz.LicenseUsecase
}

func NewAuditService(uc *biz.LicenseUsecase) *AuditService {
	return &AuditService{uc: uc}
}

func (s *AuditService) ListAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	items, total, err := s.uc.ListAuditLogs(ctx, biz.ListAuditLogsFilter{
		Page:      req.GetPage(),
		PageSize:  req.GetPageSize(),
		LicenseID: req.GetLicenseId(),
		Action:    req.GetAction(),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ListAuditLogsResponse{
		Items: make([]*v1.AuditLog, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		row := &v1.AuditLog{
			Id:          item.ID,
			TenantId:    item.TenantID,
			LicenseId:   item.LicenseID,
			LicenseKey:  item.LicenseKey,
			ActorUserId: item.ActorUserID,
			Action:      item.Action,
			Ip:          item.IP,
			CreatedAt:   timestamppb.New(item.CreatedAt),
		}
		if len(item.Detail) > 0 {
			if st, err := structpb.NewStruct(item.Detail); err == nil {
				row.Detail = st
			}
		}
		resp.Items = append(resp.Items, row)
	}
	return resp, nil
}
