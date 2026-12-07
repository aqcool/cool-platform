package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type DomainService struct {
	v1.UnimplementedDomainServiceServer
	uc *biz.DomainUsecase
}

func NewDomainService(uc *biz.DomainUsecase) *DomainService {
	return &DomainService{uc: uc}
}

func (s *DomainService) ListDomains(ctx context.Context, _ *emptypb.Empty) (*v1.ListDomainsResponse, error) {
	return s.uc.ListFromProto(ctx)
}

func (s *DomainService) CreateDomain(ctx context.Context, req *v1.CreateDomainRequest) (*v1.TenantDomain, error) {
	return s.uc.CreateFromProto(ctx, req)
}

func (s *DomainService) VerifyDomain(ctx context.Context, req *v1.VerifyDomainRequest) (*v1.VerifyDomainResponse, error) {
	return s.uc.VerifyFromProto(ctx, req.GetId())
}

func (s *DomainService) BindDomainProvider(ctx context.Context, req *v1.BindDomainProviderRequest) (*v1.TenantDomain, error) {
	return s.uc.BindProviderFromProto(ctx, req)
}

func (s *DomainService) DeleteDomain(ctx context.Context, req *v1.DeleteDomainRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *DomainService) ResolveHomeRealm(ctx context.Context, req *v1.ResolveHomeRealmRequest) (*v1.ResolveHomeRealmResponse, error) {
	return s.uc.ResolveHomeRealmFromProto(ctx, req)
}
