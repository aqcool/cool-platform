package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// AuditService 审计日志服务
// 统一查询和管理 IAM 双流审计事件（admin_event 与 login_log）
type AuditService struct {
	v1.UnimplementedAuditServiceServer
	uc *biz.AuditUsecase
}

// NewAuditService 创建审计日志服务
func NewAuditService(uc *biz.AuditUsecase) *AuditService {
	return &AuditService{uc: uc}
}

// ListAuditLogs 查询审计日志列表
func (s *AuditService) ListAuditLogs(ctx context.Context, req *v1.ListAuditLogsRequest) (*v1.ListAuditLogsResponse, error) {
	return s.uc.ListAuditLogs(ctx, req)
}

// GetAuditLog 获取单条审计日志详情
func (s *AuditService) GetAuditLog(ctx context.Context, req *v1.GetAuditLogRequest) (*v1.AuditLogEntry, error) {
	return s.uc.GetAuditLog(ctx, req)
}

// DeleteAuditLogs 删除指定时间范围和类型的日志
func (s *AuditService) DeleteAuditLogs(ctx context.Context, req *v1.DeleteAuditLogsRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteAuditLogs(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
