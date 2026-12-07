package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AttributeSchemaService struct {
	v1.UnimplementedAttributeSchemaServiceServer
	uc *biz.AttributeSchemaUsecase
}

func NewAttributeSchemaService(uc *biz.AttributeSchemaUsecase) *AttributeSchemaService {
	return &AttributeSchemaService{uc: uc}
}

func (s *AttributeSchemaService) ListAttributeSchemas(ctx context.Context, _ *emptypb.Empty) (*v1.ListAttributeSchemasResponse, error) {
	return s.uc.ListFromProto(ctx)
}

func (s *AttributeSchemaService) CreateAttributeSchema(ctx context.Context, req *v1.CreateAttributeSchemaRequest) (*v1.UserAttributeSchema, error) {
	return s.uc.CreateFromProto(ctx, req)
}

func (s *AttributeSchemaService) UpdateAttributeSchema(ctx context.Context, req *v1.UpdateAttributeSchemaRequest) (*v1.UserAttributeSchema, error) {
	return s.uc.UpdateFromProto(ctx, req)
}

func (s *AttributeSchemaService) DeleteAttributeSchema(ctx context.Context, req *v1.DeleteAttributeSchemaRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
