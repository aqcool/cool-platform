package service

import (
	"context"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type LicenseService struct {
	v1.UnimplementedLicenseServiceServer
	uc *biz.LicenseUsecase
}

func NewLicenseService(uc *biz.LicenseUsecase) *LicenseService {
	return &LicenseService{uc: uc}
}

func (s *LicenseService) GetDashboard(ctx context.Context, _ *v1.GetDashboardRequest) (*v1.GetDashboardResponse, error) {
	d, err := s.uc.GetDashboard(ctx)
	if err != nil {
		return nil, err
	}
	resp := &v1.GetDashboardResponse{
		TotalLicenses:     d.TotalLicenses,
		ActiveLicenses:    d.ActiveLicenses,
		TotalProducts:     d.TotalProducts,
		TotalCustomers:    d.TotalCustomers,
		ExpiringSoonCount: d.ExpiringSoonCount,
		ExportCount_30D:   d.ExportCount30d,
		IssuedCount_30D:   d.IssuedCount30d,
		Trend:             make([]*v1.DailyIssuePoint, 0, len(d.Trend)),
		Products:          make([]*v1.Product, 0, len(d.Products)),
	}
	for _, pt := range d.Trend {
		resp.Trend = append(resp.Trend, &v1.DailyIssuePoint{
			Date:  pt.Date,
			Count: pt.Count,
		})
	}
	for _, p := range d.Products {
		resp.Products = append(resp.Products, toProtoProduct(p))
	}
	return resp, nil
}

func (s *LicenseService) ListLicenses(ctx context.Context, req *v1.ListLicensesRequest) (*v1.ListLicensesResponse, error) {
	var tenantFilter *int64
	if req.GetTenantId() > 0 {
		v := req.GetTenantId()
		tenantFilter = &v
	}
	items, total, err := s.uc.ListLicenses(ctx, biz.ListLicensesFilter{
		Page:        req.GetPage(),
		PageSize:    req.GetPageSize(),
		ProductID:   req.GetProductId(),
		TenantID:    tenantFilter,
		OwnerUserID: req.GetOwnerUserId(),
		Kind:        req.GetKind(),
		Status:      int16(req.GetStatus()),
		Keyword:     req.GetKeyword(),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ListLicensesResponse{
		Items: make([]*v1.License, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toProtoLicense(item))
	}
	return resp, nil
}

func (s *LicenseService) GetLicense(ctx context.Context, req *v1.GetLicenseRequest) (*v1.License, error) {
	item, err := s.uc.GetLicense(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return toProtoLicense(item), nil
}

func (s *LicenseService) IssueLicense(ctx context.Context, req *v1.IssueLicenseRequest) (*v1.IssueLicenseResponse, error) {
	var meta map[string]any
	if req.GetMetadata() != nil {
		meta = req.GetMetadata().AsMap()
	}
	items, err := s.uc.IssueLicense(ctx, biz.IssueLicenseInput{
		ProductID:     req.GetProductId(),
		PlanID:        req.GetPlanId(),
		TenantID:      req.GetTenantId(),
		OwnerUserID:   req.GetOwnerUserId(),
		Kind:          req.GetKind(),
		Name:          req.GetName(),
		CustomerEmail: req.GetCustomerEmail(),
		DurationDays:  req.GetDurationDays(),
		MaxMachines:   req.GetMaxMachines(),
		MaxUses:       req.GetMaxUses(),
		Features:      req.GetFeatures(),
		Fingerprint:   req.GetFingerprint(),
		CertAlg:       req.GetCertAlg(),
		Metadata:      meta,
		Count:         req.GetCount(),
		ClientIP:      pkgMiddleware.GetClientIPFromContext(ctx),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.IssueLicenseResponse{
		Items: make([]*v1.License, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toProtoLicense(item))
	}
	return resp, nil
}

func (s *LicenseService) RenewLicense(ctx context.Context, req *v1.RenewLicenseRequest) (*v1.License, error) {
	var exp *time.Time
	if req.GetExpiresAt() != nil {
		t := req.GetExpiresAt().AsTime()
		exp = &t
	}
	item, err := s.uc.RenewLicense(
		ctx,
		req.GetId(),
		req.GetExtendDays(),
		exp,
		req.GetPerpetual(),
		pkgMiddleware.GetClientIPFromContext(ctx),
	)
	if err != nil {
		return nil, err
	}
	return toProtoLicense(item), nil
}

func (s *LicenseService) UpdateLicenseStatus(ctx context.Context, req *v1.UpdateLicenseStatusRequest) (*v1.License, error) {
	item, err := s.uc.UpdateLicenseStatus(
		ctx,
		req.GetId(),
		int16(req.GetStatus()),
		req.GetReason(),
		pkgMiddleware.GetClientIPFromContext(ctx),
	)
	if err != nil {
		return nil, err
	}
	return toProtoLicense(item), nil
}

func (s *LicenseService) ExportLicenseFile(ctx context.Context, req *v1.ExportLicenseFileRequest) (*v1.ExportLicenseFileResponse, error) {
	out, err := s.uc.ExportLicenseFile(
		ctx,
		req.GetId(),
		req.GetCertAlg(),
		req.GetFingerprint(),
		pkgMiddleware.GetClientIPFromContext(ctx),
	)
	if err != nil {
		return nil, err
	}
	return &v1.ExportLicenseFileResponse{
		LicenseKey: out.LicenseKey,
		Filename:   out.Filename,
		CertAlg:    out.CertAlg,
		Content:    out.Content,
	}, nil
}

func (s *LicenseService) ListCustomerStats(ctx context.Context, req *v1.ListCustomerStatsRequest) (*v1.ListCustomerStatsResponse, error) {
	items, total, err := s.uc.ListCustomerStats(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	resp := &v1.ListCustomerStatsResponse{
		Items: make([]*v1.CustomerStat, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		stat := &v1.CustomerStat{
			TenantId:       item.TenantID,
			TotalLicenses:  item.TotalLicenses,
			ActiveLicenses: item.ActiveLicenses,
		}
		if item.LastIssuedAt != nil {
			stat.LastIssuedAt = timestamppb.New(*item.LastIssuedAt)
		}
		resp.Items = append(resp.Items, stat)
	}
	return resp, nil
}

func (s *LicenseService) ListUserStats(ctx context.Context, _ *v1.ListUserStatsRequest) (*v1.ListUserStatsResponse, error) {
	items, err := s.uc.ListUserStats(ctx)
	if err != nil {
		return nil, err
	}
	resp := &v1.ListUserStatsResponse{
		Items: make([]*v1.UserLicenseStat, 0, len(items)),
	}
	for _, item := range items {
		row := &v1.UserLicenseStat{
			OwnerUserId:    item.OwnerUserID,
			TotalLicenses:  item.TotalLicenses,
			ActiveLicenses: item.ActiveLicenses,
		}
		if item.LastIssuedAt != nil {
			row.LastIssuedAt = timestamppb.New(*item.LastIssuedAt)
		}
		resp.Items = append(resp.Items, row)
	}
	return resp, nil
}

func toProtoLicense(l *biz.License) *v1.License {
	if l == nil {
		return nil
	}
	out := &v1.License{
		Id:              l.ID,
		TenantId:        l.TenantID,
		ProductId:       l.ProductID,
		ProductName:     l.ProductName,
		ProductSlug:     l.ProductSlug,
		LicenseKey:      l.LicenseKey,
		Kind:            l.Kind,
		Name:            l.Name,
		CustomerEmail:   l.CustomerEmail,
		Status:          int32(l.Status),
		MaxMachines:     l.MaxMachines,
		MaxUses:         l.MaxUses,
		Features:        l.Features,
		Fingerprint:     l.Fingerprint,
		CertAlg:         l.CertAlg,
		LegacyLicenseId: l.LegacyLicenseID,
		CreatedAt:       timestamppb.New(l.CreatedAt),
		UpdatedAt:       timestamppb.New(l.UpdatedAt),
	}
	if l.PlanID != nil {
		out.PlanId = *l.PlanID
	}
	if l.OwnerUserID != nil {
		out.OwnerUserId = *l.OwnerUserID
	}
	if l.IssuedByUserID != nil {
		out.IssuedByUserId = *l.IssuedByUserID
	}
	if l.ExpiresAt != nil {
		out.ExpiresAt = timestamppb.New(*l.ExpiresAt)
	}
	if len(l.Metadata) > 0 {
		if st, err := structpb.NewStruct(l.Metadata); err == nil {
			out.Metadata = st
		}
	}
	return out
}
