package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type CertificateService struct {
	v1.UnimplementedCertificateServiceServer
	uc *biz.CertificateUsecase
}

func NewCertificateService(uc *biz.CertificateUsecase) *CertificateService {
	return &CertificateService{uc: uc}
}

func (s *CertificateService) ListCertificates(ctx context.Context, req *v1.ListCertificatesRequest) (*v1.ListCertificatesResponse, error) {
	return s.uc.ListCertificatesFromProto(ctx, req)
}

func (s *CertificateService) RotateCertificate(ctx context.Context, req *v1.RotateCertificateRequest) (*v1.RotateCertificateResponse, error) {
	return s.uc.RotateCertificateFromProto(ctx, req)
}

func (s *CertificateService) RevokeCertificate(ctx context.Context, req *v1.RevokeCertificateRequest) (*emptypb.Empty, error) {
	if err := s.uc.RevokeCertificateFromProto(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
