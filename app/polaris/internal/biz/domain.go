package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DomainRepo interface {
	List(ctx context.Context, tenantID int64) ([]*ent.TenantDomain, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.TenantDomain, error)
	FindVerifiedByDomain(ctx context.Context, domain string) (*ent.TenantDomain, error)
	Create(ctx context.Context, d *ent.TenantDomain) (*ent.TenantDomain, error)
	MarkVerified(ctx context.Context, id int64) (*ent.TenantDomain, error)
	UpdateProvider(ctx context.Context, id, providerID int64) (*ent.TenantDomain, error)
	Delete(ctx context.Context, tenantID, id int64) error
}

type DomainUsecase struct {
	repo         DomainRepo
	providerRepo OAuthProviderRepo
}

func NewDomainUsecase(repo DomainRepo, providerRepo OAuthProviderRepo) *DomainUsecase {
	return &DomainUsecase{repo: repo, providerRepo: providerRepo}
}

func generateDomainVerifyToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "polaris-verify=" + hex.EncodeToString(b)
}

func normalizeDomain(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func (uc *DomainUsecase) ListFromProto(ctx context.Context) (*v1.ListDomainsResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, err := uc.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	res := make([]*v1.TenantDomain, 0, len(items))
	for _, item := range items {
		res = append(res, uc.convertDomainToProto(ctx, item))
	}
	return &v1.ListDomainsResponse{Items: res}, nil
}

func (uc *DomainUsecase) CreateFromProto(ctx context.Context, req *v1.CreateDomainRequest) (*v1.TenantDomain, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	dom := normalizeDomain(req.GetDomain())
	if dom == "" || !strings.Contains(dom, ".") || strings.ContainsAny(dom, " /@:") {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "请输入有效的企业域名（例如 corp.com）")
	}
	created, err := uc.repo.Create(ctx, &ent.TenantDomain{
		TenantID:          tenantID,
		Domain:            dom,
		VerificationToken: generateDomainVerifyToken(),
		Verified:          false,
		ProviderID:        req.GetProviderId(),
	})
	if err != nil {
		return nil, err
	}
	return uc.convertDomainToProto(ctx, created), nil
}

func (uc *DomainUsecase) VerifyFromProto(ctx context.Context, id int64) (*v1.VerifyDomainResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	po, err := uc.repo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if po.Verified {
		return &v1.VerifyDomainResponse{
			Domain:   uc.convertDomainToProto(ctx, po),
			Verified: true,
			Message:  "域名已完成验证",
		}, nil
	}

	records, err := net.LookupTXT(po.Domain)
	if err != nil {
		return &v1.VerifyDomainResponse{
			Domain:   uc.convertDomainToProto(ctx, po),
			Verified: false,
			Message:  "DNS TXT 记录查询失败或尚未生效，请确认已添加 " + po.VerificationToken,
		}, nil
	}
	matched := false
	for _, rec := range records {
		if strings.TrimSpace(rec) == po.VerificationToken {
			matched = true
			break
		}
	}
	if !matched {
		return &v1.VerifyDomainResponse{
			Domain:   uc.convertDomainToProto(ctx, po),
			Verified: false,
			Message:  "未在 DNS TXT 记录中匹配到 " + po.VerificationToken,
		}, nil
	}
	updated, err := uc.repo.MarkVerified(ctx, po.ID)
	if err != nil {
		return nil, err
	}
	return &v1.VerifyDomainResponse{
		Domain:   uc.convertDomainToProto(ctx, updated),
		Verified: true,
		Message:  "域名所有权验证通过",
	}, nil
}

func (uc *DomainUsecase) BindProviderFromProto(ctx context.Context, req *v1.BindDomainProviderRequest) (*v1.TenantDomain, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	po, err := uc.repo.FindByID(ctx, tenantID, req.GetId())
	if err != nil {
		return nil, err
	}
	updated, err := uc.repo.UpdateProvider(ctx, po.ID, req.GetProviderId())
	if err != nil {
		return nil, err
	}
	return uc.convertDomainToProto(ctx, updated), nil
}

func (uc *DomainUsecase) DeleteFromProto(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	return uc.repo.Delete(ctx, tenantID, id)
}

// ResolveHomeRealmFromProto 根据输入邮箱后缀解析绑定的企业 SSO（HRD）。
func (uc *DomainUsecase) ResolveHomeRealmFromProto(ctx context.Context, req *v1.ResolveHomeRealmRequest) (*v1.ResolveHomeRealmResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	at := strings.LastIndex(email, "@")
	if at <= 0 || at >= len(email)-1 {
		return &v1.ResolveHomeRealmResponse{Matched: false}, nil
	}
	dom := email[at+1:]
	skipCtx := middleware.SkipTenantScope(ctx)
	po, err := uc.repo.FindVerifiedByDomain(skipCtx, dom)
	if err != nil || po == nil || po.ProviderID <= 0 {
		return &v1.ResolveHomeRealmResponse{Matched: false, Domain: dom}, nil
	}
	if uc.providerRepo == nil {
		return &v1.ResolveHomeRealmResponse{Matched: false, Domain: dom}, nil
	}
	provider, err := uc.providerRepo.FindByID(skipCtx, po.ProviderID)
	if err != nil || provider == nil || provider.Status != 1 {
		return &v1.ResolveHomeRealmResponse{Matched: false, Domain: dom}, nil
	}
	return &v1.ResolveHomeRealmResponse{
		Matched:             true,
		Domain:              dom,
		ProviderId:          provider.ID,
		ProviderName:        provider.Name,
		ProviderDisplayName: provider.DisplayName,
		ProviderType:        provider.ProviderType,
	}, nil
}

func (uc *DomainUsecase) convertDomainToProto(ctx context.Context, po *ent.TenantDomain) *v1.TenantDomain {
	providerName := ""
	if po.ProviderID > 0 && uc.providerRepo != nil {
		if p, err := uc.providerRepo.FindByID(middleware.SkipTenantScope(ctx), po.ProviderID); err == nil && p != nil {
			providerName = p.DisplayName
			if providerName == "" {
				providerName = p.Name
			}
		}
	}
	item := &v1.TenantDomain{
		Id:                po.ID,
		TenantId:          po.TenantID,
		Domain:            po.Domain,
		VerificationToken: po.VerificationToken,
		Verified:          po.Verified,
		ProviderId:        po.ProviderID,
		ProviderName:      providerName,
		CreatedAt:         timestamppb.New(po.CreatedAt),
	}
	if po.VerifiedAt != nil {
		item.VerifiedAt = timestamppb.New(*po.VerifiedAt)
	}
	return item
}
