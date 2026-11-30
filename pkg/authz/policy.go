package authz

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/aqcool/cool-platform/pkg/authn"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

type AccessMode uint8

const (
	// AccessUnspecified 是未解析策略的零值，必须由中间件拒绝。
	AccessUnspecified AccessMode = iota
	// Public 仅适用于明确登记的公共端点，不能作为解析失败时的默认值。
	Public
	// Authenticated 只要求可信身份，不执行细粒度权限匹配。
	Authenticated
	// Authorized 同时要求身份、租户上下文和具体权限码。
	Authorized
)

type TenantMode uint8

const (
	TenantNone TenantMode = iota
	TenantOptional
	TenantRequired
)

type EndpointPolicy struct {
	Access     AccessMode
	Tenant     TenantMode
	Permission string
	Subjects   []authn.SubjectType
}

type Endpoint struct {
	Operation string
	Path      string
	Method    string
}

type PolicyResolver interface {
	Resolve(ctx context.Context, endpoint Endpoint) (EndpointPolicy, error)
}

type ResolverConfig struct {
	PublicHTTP              *RoutePolicy
	AuthenticatedHTTP       *RoutePolicy
	PublicOperations        []string
	AuthenticatedOperations []string
	PermissionResolver      RoutePermissionResolver
	AuthenticatedSubjects   []authn.SubjectType
	AuthorizedSubjects      []authn.SubjectType
	AuthenticatedTenant     TenantMode
	AuthorizedTenant        TenantMode
	Fallback                EndpointPolicy
}

// EndpointPolicyResolver 将 HTTP 与 gRPC 入口统一映射为同一种访问策略，
// 避免两套传输协议对同一业务方法采用不同的认证或授权边界。
type EndpointPolicyResolver struct {
	publicHTTP         *RoutePolicy
	authenticatedHTTP  *RoutePolicy
	publicOperations   map[string]struct{}
	authOperations     map[string]struct{}
	permission         RoutePermissionResolver
	authSubjects       []authn.SubjectType
	authorizedSubjects []authn.SubjectType
	authTenant         TenantMode
	authorizedTenant   TenantMode
	fallback           EndpointPolicy
}

func NewEndpointPolicyResolver(config ResolverConfig) *EndpointPolicyResolver {
	fallback := config.Fallback
	fallback.Subjects = append([]authn.SubjectType(nil), config.Fallback.Subjects...)
	return &EndpointPolicyResolver{
		publicHTTP:         config.PublicHTTP,
		authenticatedHTTP:  config.AuthenticatedHTTP,
		publicOperations:   stringSet(config.PublicOperations),
		authOperations:     stringSet(config.AuthenticatedOperations),
		permission:         config.PermissionResolver,
		authSubjects:       append([]authn.SubjectType(nil), config.AuthenticatedSubjects...),
		authorizedSubjects: append([]authn.SubjectType(nil), config.AuthorizedSubjects...),
		authTenant:         config.AuthenticatedTenant,
		authorizedTenant:   config.AuthorizedTenant,
		fallback:           fallback,
	}
}

func (r *EndpointPolicyResolver) Resolve(ctx context.Context, endpoint Endpoint) (EndpointPolicy, error) {
	// Kratos 的 HTTP handler 同样携带 RPC operation；operation 白名单只表示显式保留的
	// gRPC 能力，HTTP 必须继续按真实 path 清单判断，不能被同名 RPC 意外放宽。
	if endpoint.Path == "" {
		if _, ok := r.publicOperations[endpoint.Operation]; ok {
			return EndpointPolicy{Access: Public, Tenant: TenantNone}, nil
		}
		if _, ok := r.authOperations[endpoint.Operation]; ok {
			return EndpointPolicy{Access: Authenticated, Tenant: r.authTenant, Subjects: append([]authn.SubjectType(nil), r.authSubjects...)}, nil
		}
	}
	if r.publicHTTP != nil && r.publicHTTP.Matches(endpoint.Path) {
		return EndpointPolicy{Access: Public, Tenant: TenantNone}, nil
	}
	if r.authenticatedHTTP != nil && r.authenticatedHTTP.Matches(endpoint.Path) {
		return EndpointPolicy{Access: Authenticated, Tenant: r.authTenant, Subjects: append([]authn.SubjectType(nil), r.authSubjects...)}, nil
	}
	if method, path, ok := HTTPRouteFromOperation(endpoint.Operation); ok {
		// gRPC 请求没有原始 HTTP 路径时，仅为权限资源查询恢复 Proto 路由；
		// HTTP 公共清单不能隐式扩大为同 RPC 的 gRPC 公共能力。
		endpoint.Method = method
		endpoint.Path = path
	}
	if r.permission != nil && endpoint.Path != "" {
		code, found, err := r.permission.FindPermissionByPathMethod(ctx, endpoint.Path, endpoint.Method)
		if err != nil {
			return EndpointPolicy{}, err
		}
		if found {
			return EndpointPolicy{
				Access:     Authorized,
				Tenant:     r.authorizedTenant,
				Permission: code,
				Subjects:   append([]authn.SubjectType(nil), r.authorizedSubjects...),
			}, nil
		}
	}
	// 未登记端点必须进入显式 fallback；配置应选择拒绝或受保护策略，不能因解析不到权限而自动公开。
	fallback := r.fallback
	fallback.Subjects = append([]authn.SubjectType(nil), r.fallback.Subjects...)
	return fallback, nil
}

// HTTPRouteFromOperation 从生成描述符读取 google.api.http 规则，
// 以 Proto 契约作为 HTTP/gRPC 权限映射的共同事实来源。
func HTTPRouteFromOperation(operation string) (method, path string, ok bool) {
	name := strings.TrimPrefix(operation, "/")
	separator := strings.LastIndex(name, "/")
	if separator <= 0 || separator == len(name)-1 {
		return "", "", false
	}
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(
		protoreflect.FullName(name[:separator] + "." + name[separator+1:]),
	)
	if err != nil {
		return "", "", false
	}
	methodDescriptor, ok := descriptor.(protoreflect.MethodDescriptor)
	if !ok {
		return "", "", false
	}
	options, ok := methodDescriptor.Options().(*descriptorpb.MethodOptions)
	if !ok || !proto.HasExtension(options, annotations.E_Http) {
		return "", "", false
	}
	rule, ok := proto.GetExtension(options, annotations.E_Http).(*annotations.HttpRule)
	if !ok {
		return "", "", false
	}
	switch pattern := rule.Pattern.(type) {
	case *annotations.HttpRule_Get:
		return "GET", pattern.Get, true
	case *annotations.HttpRule_Post:
		return "POST", pattern.Post, true
	case *annotations.HttpRule_Put:
		return "PUT", pattern.Put, true
	case *annotations.HttpRule_Patch:
		return "PATCH", pattern.Patch, true
	case *annotations.HttpRule_Delete:
		return "DELETE", pattern.Delete, true
	case *annotations.HttpRule_Custom:
		return strings.ToUpper(pattern.Custom.Kind), pattern.Custom.Path, true
	default:
		return "", "", false
	}
}

func stringSet(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		result[value] = struct{}{}
	}
	return result
}

func ValidateEndpointPolicy(policy EndpointPolicy) error {
	switch policy.Access {
	case Public:
		return nil
	case Authenticated:
		if len(policy.Subjects) == 0 {
			return fmt.Errorf("authenticated endpoint has no allowed subject types")
		}
	case Authorized:
		if len(policy.Subjects) == 0 {
			return fmt.Errorf("authorized endpoint has no allowed subject types")
		}
		if policy.Permission == "" {
			return fmt.Errorf("authorized endpoint has no permission")
		}
	default:
		return fmt.Errorf("endpoint access mode is unspecified or unsupported")
	}
	if policy.Tenant > TenantRequired {
		return fmt.Errorf("endpoint tenant mode is unsupported")
	}
	return nil
}

// AllowsSubject enforces the explicit principal boundary of a protected endpoint.
// An empty list denies all subjects; it is never interpreted as a wildcard.
func (p EndpointPolicy) AllowsSubject(subject authn.SubjectType) bool {
	return slices.Contains(p.Subjects, subject)
}
