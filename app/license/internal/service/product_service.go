package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ProductService struct {
	v1.UnimplementedProductServiceServer
	uc *biz.LicenseUsecase
}

func NewProductService(uc *biz.LicenseUsecase) *ProductService {
	return &ProductService{uc: uc}
}

func (s *ProductService) ListProducts(ctx context.Context, req *v1.ListProductsRequest) (*v1.ListProductsResponse, error) {
	items, err := s.uc.ListProducts(ctx, biz.ListProductsFilter{
		Keyword: req.GetKeyword(),
		Status:  int16(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	resp := &v1.ListProductsResponse{
		Items: make([]*v1.Product, 0, len(items)),
		Total: int32(len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toProtoProduct(item))
	}
	return resp, nil
}

func (s *ProductService) GetProduct(ctx context.Context, req *v1.GetProductRequest) (*v1.Product, error) {
	item, err := s.uc.GetProduct(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return toProtoProduct(item), nil
}

func (s *ProductService) CreateProduct(ctx context.Context, req *v1.CreateProductRequest) (*v1.Product, error) {
	item, err := s.uc.CreateProduct(
		ctx,
		req.GetName(),
		req.GetSlug(),
		req.GetIcon(),
		req.GetSigningAlg(),
		req.GetPrivateKey(),
		req.GetLegacyAccountId(),
		req.GetLegacyProductId(),
	)
	if err != nil {
		return nil, err
	}
	return toProtoProduct(item), nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, req *v1.UpdateProductRequest) (*v1.Product, error) {
	item, err := s.uc.UpdateProduct(
		ctx,
		req.GetId(),
		req.GetName(),
		req.GetIcon(),
		int16(req.GetStatus()),
		req.GetLegacyAccountId(),
		req.GetLegacyProductId(),
	)
	if err != nil {
		return nil, err
	}
	return toProtoProduct(item), nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, req *v1.DeleteProductRequest) (*v1.DeleteProductResponse, error) {
	if err := s.uc.DeleteProduct(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.DeleteProductResponse{Deleted: true}, nil
}

func (s *ProductService) ImportProductKey(ctx context.Context, req *v1.ImportProductKeyRequest) (*v1.Product, error) {
	item, err := s.uc.ImportProductKey(
		ctx,
		req.GetId(),
		req.GetSigningAlg(),
		req.GetPrivateKey(),
		req.GetLegacyAccountId(),
	)
	if err != nil {
		return nil, err
	}
	return toProtoProduct(item), nil
}

func toProtoProduct(p *biz.Product) *v1.Product {
	if p == nil {
		return nil
	}
	return &v1.Product{
		Id:                 p.ID,
		TenantId:           p.TenantID,
		Name:               p.Name,
		Slug:               p.Slug,
		Icon:               p.Icon,
		SigningAlg:         p.SigningAlg,
		PublicKey:          p.PublicKey,
		LegacyAccountId:    p.LegacyAccountID,
		LegacyProductId:    p.LegacyProductID,
		Status:             int32(p.Status),
		LicenseCount:       p.LicenseCount,
		ActiveLicenseCount: p.ActiveLicenseCount,
		PlanCount:          p.PlanCount,
		CreatedAt:          timestamppb.New(p.CreatedAt),
		UpdatedAt:          timestamppb.New(p.UpdatedAt),
	}
}
