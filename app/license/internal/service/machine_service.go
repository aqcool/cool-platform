package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MachineService struct {
	v1.UnimplementedMachineServiceServer
	uc *biz.LicenseUsecase
}

func NewMachineService(uc *biz.LicenseUsecase) *MachineService {
	return &MachineService{uc: uc}
}

func (s *MachineService) ValidateLicense(ctx context.Context, req *v1.ValidateLicenseRequest) (*v1.ValidateLicenseResponse, error) {
	out, err := s.uc.ValidateLicense(ctx, req.GetLicenseKey(), req.GetFingerprint(), req.GetProductSlug())
	if err != nil {
		return nil, err
	}
	resp := &v1.ValidateLicenseResponse{
		Valid:          out.Valid,
		Code:           out.Code,
		Message:        out.Message,
		LicenseId:      out.LicenseID,
		Kind:           out.Kind,
		Licensee:       out.Licensee,
		MaxMachines:    out.MaxMachines,
		ActiveMachines: out.ActiveMachines,
		MaxUses:        out.MaxUses,
		Features:       out.Features,
	}
	if out.ExpiresAt != nil {
		resp.ExpiresAt = timestamppb.New(*out.ExpiresAt)
	}
	return resp, nil
}

func (s *MachineService) ActivateMachine(ctx context.Context, req *v1.ActivateMachineRequest) (*v1.ActivateMachineResponse, error) {
	out, err := s.uc.ActivateMachine(ctx, biz.ActivateMachineInput{
		LicenseKey:       req.GetLicenseKey(),
		Fingerprint:      req.GetFingerprint(),
		Name:             req.GetName(),
		Platform:         req.GetPlatform(),
		Arch:             req.GetArch(),
		ProductSlug:      req.GetProductSlug(),
		IssueOfflineCert: req.GetIssueOfflineCert(),
		ClientIP:         pkgMiddleware.GetClientIPFromContext(ctx),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ActivateMachineResponse{
		Activated:      out.Activated,
		Code:           out.Code,
		Message:        out.Message,
		Machine:        toProtoMachine(out.Machine),
		ActiveMachines: out.ActiveMachines,
		MaxMachines:    out.MaxMachines,
		Features:       out.Features,
		OfflineCert:    out.OfflineCert,
	}
	if out.ExpiresAt != nil {
		resp.ExpiresAt = timestamppb.New(*out.ExpiresAt)
	}
	return resp, nil
}

func (s *MachineService) HeartbeatMachine(ctx context.Context, req *v1.HeartbeatMachineRequest) (*v1.HeartbeatMachineResponse, error) {
	out, err := s.uc.HeartbeatMachine(ctx, req.GetLicenseKey(), req.GetFingerprint(), pkgMiddleware.GetClientIPFromContext(ctx))
	if err != nil {
		return nil, err
	}
	resp := &v1.HeartbeatMachineResponse{
		Ok:         out.OK,
		Code:       out.Code,
		Message:    out.Message,
		ServerTime: timestamppb.New(out.ServerTime),
	}
	if out.ExpiresAt != nil {
		resp.ExpiresAt = timestamppb.New(*out.ExpiresAt)
	}
	return resp, nil
}

func (s *MachineService) DeactivateMachine(ctx context.Context, req *v1.DeactivateMachineRequest) (*v1.DeactivateMachineResponse, error) {
	ok, msg, err := s.uc.DeactivateMachine(ctx, req.GetLicenseKey(), req.GetFingerprint(), pkgMiddleware.GetClientIPFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return &v1.DeactivateMachineResponse{
		Deactivated: ok,
		Message:     msg,
	}, nil
}

func (s *MachineService) ListMachines(ctx context.Context, req *v1.ListMachinesRequest) (*v1.ListMachinesResponse, error) {
	items, total, err := s.uc.ListMachines(ctx, biz.ListMachinesFilter{
		Page:      req.GetPage(),
		PageSize:  req.GetPageSize(),
		ProductID: req.GetProductId(),
		LicenseID: req.GetLicenseId(),
		Status:    int16(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ListMachinesResponse{
		Items: make([]*v1.Machine, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toProtoMachine(item))
	}
	return resp, nil
}

func (s *MachineService) AdminDeactivateMachine(ctx context.Context, req *v1.AdminDeactivateMachineRequest) (*v1.AdminDeactivateMachineResponse, error) {
	if err := s.uc.AdminDeactivateMachine(ctx, req.GetId(), pkgMiddleware.GetClientIPFromContext(ctx)); err != nil {
		return nil, err
	}
	return &v1.AdminDeactivateMachineResponse{Deactivated: true}, nil
}

func toProtoMachine(m *biz.Machine) *v1.Machine {
	if m == nil {
		return nil
	}
	out := &v1.Machine{
		Id:          m.ID,
		TenantId:    m.TenantID,
		LicenseId:   m.LicenseID,
		LicenseKey:  m.LicenseKey,
		LicenseName: m.LicenseName,
		Fingerprint: m.Fingerprint,
		Name:        m.Name,
		Platform:    m.Platform,
		Arch:        m.Arch,
		Ip:          m.IP,
		Status:      int32(m.Status),
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
	if m.LastHeartbeatAt != nil {
		out.LastHeartbeatAt = timestamppb.New(*m.LastHeartbeatAt)
	}
	return out
}
