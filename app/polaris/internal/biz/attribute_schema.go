package biz

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var attrKeyRegexp = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{1,63}$`)

type AttributeSchemaRepo interface {
	List(ctx context.Context, tenantID int64) ([]*ent.UserAttributeSchema, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.UserAttributeSchema, error)
	Create(ctx context.Context, s *ent.UserAttributeSchema) (*ent.UserAttributeSchema, error)
	Update(ctx context.Context, s *ent.UserAttributeSchema) (*ent.UserAttributeSchema, error)
	Delete(ctx context.Context, tenantID, id int64) error
}

type AttributeSchemaUsecase struct {
	repo AttributeSchemaRepo
}

func NewAttributeSchemaUsecase(repo AttributeSchemaRepo) *AttributeSchemaUsecase {
	return &AttributeSchemaUsecase{repo: repo}
}

func validAttrValueType(t string) bool {
	switch t {
	case "string", "number", "bool", "enum", "array":
		return true
	default:
		return false
	}
}

func (uc *AttributeSchemaUsecase) ListFromProto(ctx context.Context) (*v1.ListAttributeSchemasResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.UserAttributeSchema, 0, len(items))
	for _, item := range items {
		res = append(res, convertAttrSchemaToProto(item))
	}
	return &v1.ListAttributeSchemasResponse{Items: res}, nil
}

func (uc *AttributeSchemaUsecase) CreateFromProto(ctx context.Context, req *v1.CreateAttributeSchemaRequest) (*v1.UserAttributeSchema, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	key := strings.TrimSpace(req.GetKey())
	if !attrKeyRegexp.MatchString(key) {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "属性键名必须以字母开头，仅含字母/数字/下划线，长度 2-64")
	}
	label := strings.TrimSpace(req.GetLabel())
	if label == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "展示名称不能为空")
	}
	valueType := strings.TrimSpace(req.GetValueType())
	if valueType == "" {
		valueType = "string"
	}
	if !validAttrValueType(valueType) {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "不支持的属性类型")
	}

	created, err := uc.repo.Create(ctx, &ent.UserAttributeSchema{
		TenantID:     tenantID,
		Key:          key,
		Label:        label,
		ValueType:    valueType,
		Required:     req.GetRequired(),
		UserEditable: req.GetUserEditable(),
		OidcClaim:    strings.TrimSpace(req.GetOidcClaim()),
		EnumOptions:  cleanStringSlice(req.GetEnumOptions()),
		Sort:         int(req.GetSort()),
	})
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "attribute_schema.create",
		OperationType: "CREATE",
		ResourceType:  "attribute_schema",
		TargetType:    "attribute_schema",
		TargetID:      strconv.FormatInt(created.ID, 10),
		TargetName:    created.Key,
	})
	return convertAttrSchemaToProto(created), nil
}

func (uc *AttributeSchemaUsecase) UpdateFromProto(ctx context.Context, req *v1.UpdateAttributeSchemaRequest) (*v1.UserAttributeSchema, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	existing, err := uc.repo.FindByID(ctx, tenantID, req.GetId())
	if err != nil {
		return nil, err
	}
	merged := *existing
	if label := strings.TrimSpace(req.GetLabel()); label != "" {
		merged.Label = label
	}
	if vt := strings.TrimSpace(req.GetValueType()); vt != "" {
		if !validAttrValueType(vt) {
			return nil, errors.BadRequest("INVALID_ARGUMENT", "不支持的属性类型")
		}
		merged.ValueType = vt
	}
	if req.Required != nil {
		merged.Required = *req.Required
	}
	if req.UserEditable != nil {
		merged.UserEditable = *req.UserEditable
	}
	if req.OidcClaim != nil {
		merged.OidcClaim = strings.TrimSpace(*req.OidcClaim)
	}
	if req.GetUpdateEnumOptions() || len(req.GetEnumOptions()) > 0 {
		merged.EnumOptions = cleanStringSlice(req.GetEnumOptions())
	}
	if req.Sort != nil {
		merged.Sort = int(*req.Sort)
	}

	updated, err := uc.repo.Update(ctx, &merged)
	if err != nil {
		return nil, err
	}
	return convertAttrSchemaToProto(updated), nil
}

func (uc *AttributeSchemaUsecase) DeleteFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.Delete(ctx, tenantID, id)
}

func convertAttrSchemaToProto(po *ent.UserAttributeSchema) *v1.UserAttributeSchema {
	return &v1.UserAttributeSchema{
		Id:           po.ID,
		TenantId:     po.TenantID,
		Key:          po.Key,
		Label:        po.Label,
		ValueType:    po.ValueType,
		Required:     po.Required,
		UserEditable: po.UserEditable,
		OidcClaim:    po.OidcClaim,
		EnumOptions:  po.EnumOptions,
		Sort:         int32(po.Sort),
		CreatedAt:    timestamppb.New(po.CreatedAt),
		UpdatedAt:    timestamppb.New(po.UpdatedAt),
	}
}
