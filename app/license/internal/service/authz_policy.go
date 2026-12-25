package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/license/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
)

const (
	PermProductRead  = "license:product:read"
	PermProductWrite = "license:product:write"
	PermPlanRead     = "license:plan:read"
	PermPlanWrite    = "license:plan:write"
	PermLicenseRead  = "license:license:read"
	PermLicenseWrite = "license:license:write"
	PermAuditRead    = "license:audit:read"
)

var operationPermissions = map[string]string{
	v1.OperationProductServiceListProducts:     PermProductRead,
	v1.OperationProductServiceGetProduct:       PermProductRead,
	v1.OperationProductServiceCreateProduct:    PermProductWrite,
	v1.OperationProductServiceUpdateProduct:    PermProductWrite,
	v1.OperationProductServiceDeleteProduct:    PermProductWrite,
	v1.OperationProductServiceImportProductKey: PermProductWrite,

	v1.OperationPlanServiceListPlans:  PermPlanRead,
	v1.OperationPlanServiceCreatePlan: PermPlanWrite,
	v1.OperationPlanServiceUpdatePlan: PermPlanWrite,
	v1.OperationPlanServiceDeletePlan: PermPlanWrite,

	v1.OperationLicenseServiceGetDashboard:        PermLicenseRead,
	v1.OperationLicenseServiceListLicenses:        PermLicenseRead,
	v1.OperationLicenseServiceGetLicense:          PermLicenseRead,
	v1.OperationLicenseServiceListCustomerStats:   PermLicenseRead,
	v1.OperationLicenseServiceListUserStats:       PermLicenseRead,
	v1.OperationLicenseServiceIssueLicense:        PermLicenseWrite,
	v1.OperationLicenseServiceRenewLicense:        PermLicenseWrite,
	v1.OperationLicenseServiceUpdateLicenseStatus: PermLicenseWrite,
	v1.OperationLicenseServiceExportLicenseFile:   PermLicenseWrite,

	v1.OperationMachineServiceListMachines:           PermLicenseRead,
	v1.OperationMachineServiceAdminDeactivateMachine: PermLicenseWrite,

	v1.OperationAuditServiceListAuditLogs: PermAuditRead,
}

// publicOperations 为面向客户端凭 license_key + fingerprint 直接调用的公开在线授权接口。
var publicOperations = map[string]bool{
	v1.OperationMachineServiceValidateLicense:   true,
	v1.OperationMachineServiceActivateMachine:   true,
	v1.OperationMachineServiceHeartbeatMachine:  true,
	v1.OperationMachineServiceDeactivateMachine: true,
}

var allowedSubjects = []authn.SubjectType{
	authn.SubjectUser,
	authn.SubjectAPIKey,
	authn.SubjectOAuthClient,
}

type licensePolicyResolver struct{}

// NewAuthorizationPolicy 返回基于 Kratos Operation 的 Fail-Closed 静态权限解析器（零主库 SQL 依赖）。
func NewAuthorizationPolicy() authz.PolicyResolver {
	return &licensePolicyResolver{}
}

func (r *licensePolicyResolver) Resolve(_ context.Context, endpoint authz.Endpoint) (authz.EndpointPolicy, error) {
	if publicOperations[endpoint.Operation] {
		return authz.EndpointPolicy{
			Access: authz.Public,
		}, nil
	}
	perm := operationPermissions[endpoint.Operation]
	return authz.EndpointPolicy{
		Access:     authz.Authorized,
		Tenant:     authz.TenantRequired,
		Permission: perm,
		Subjects:   append([]authn.SubjectType(nil), allowedSubjects...),
	}, nil
}
