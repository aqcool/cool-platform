package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PlanService struct {
	v1.UnimplementedPlanServiceServer
	uc *biz.LicenseUsecase
}

func NewPlanService(uc *biz.LicenseUsecase) *PlanService {
	return &PlanService{uc: uc}
}

func (s *PlanService) ListPlans(ctx context.Context, req *v1.ListPlansRequest) (*v1.ListPlansResponse, error) {
	items, err := s.uc.ListPlans(ctx, biz.ListPlansFilter{
		ProductID: req.GetProductId(),
		Status:    int16(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ListPlansResponse{
		Items: make([]*v1.Plan, 0, len(items)),
		Total: int32(len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toProtoPlan(item))
	}
	return resp, nil
}

func (s *PlanService) CreatePlan(ctx context.Context, req *v1.CreatePlanRequest) (*v1.Plan, error) {
	item, err := s.uc.CreatePlan(ctx, &biz.Plan{
		ProductID:    req.GetProductId(),
		Name:         req.GetName(),
		Kind:         req.GetKind(),
		DurationDays: req.GetDurationDays(),
		MaxMachines:  req.GetMaxMachines(),
		MaxUses:      req.GetMaxUses(),
		Features:     req.GetFeatures(),
		PriceCents:   req.GetPriceCents(),
		Status:       int16(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	return toProtoPlan(item), nil
}

func (s *PlanService) UpdatePlan(ctx context.Context, req *v1.UpdatePlanRequest) (*v1.Plan, error) {
	item, err := s.uc.UpdatePlan(ctx, &biz.Plan{
		ID:           req.GetId(),
		Name:         req.GetName(),
		Kind:         req.GetKind(),
		DurationDays: req.GetDurationDays(),
		MaxMachines:  req.GetMaxMachines(),
		MaxUses:      req.GetMaxUses(),
		Features:     req.GetFeatures(),
		PriceCents:   req.GetPriceCents(),
		Status:       int16(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	return toProtoPlan(item), nil
}

func (s *PlanService) DeletePlan(ctx context.Context, req *v1.DeletePlanRequest) (*v1.DeletePlanResponse, error) {
	if err := s.uc.DeletePlan(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.DeletePlanResponse{Deleted: true}, nil
}

func toProtoPlan(p *biz.Plan) *v1.Plan {
	if p == nil {
		return nil
	}
	return &v1.Plan{
		Id:           p.ID,
		TenantId:     p.TenantID,
		ProductId:    p.ProductID,
		Name:         p.Name,
		Kind:         p.Kind,
		DurationDays: p.DurationDays,
		MaxMachines:  p.MaxMachines,
		MaxUses:      p.MaxUses,
		Features:     p.Features,
		PriceCents:   p.PriceCents,
		Status:       int32(p.Status),
		CreatedAt:    timestamppb.New(p.CreatedAt),
		UpdatedAt:    timestamppb.New(p.UpdatedAt),
	}
}
