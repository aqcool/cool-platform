package authz

import (
	"fmt"
	"strconv"

	"github.com/casbin/govaluate"
)

// parseRoleID extracts the numeric role ID stored as a bare Casbin policy subject.
func parseRoleID(sub string) (int64, bool) {
	id, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// MakeIsTimeValidFunc wraps the time check as a Casbin custom function.
// Casbin calls it with args[0] = p.sub (the bare role ID).
func MakeIsTimeValidFunc(checker *PolicyChecker) govaluate.ExpressionFunction {
	return func(args ...interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("time policy function requires a role subject")
		}
		sub, ok := args[0].(string)
		if !ok {
			return false, fmt.Errorf("time policy role subject must be a string")
		}
		roleID, ok := parseRoleID(sub)
		if !ok {
			return false, fmt.Errorf("time policy role subject is invalid")
		}
		if checker == nil {
			return false, fmt.Errorf("policy checker is not initialized")
		}
		return checker.IsTimeValid(roleID)
	}
}

// MakeIsIPAllowedFunc wraps the IP check as a Casbin custom function.
// Casbin calls it with args[0] = p.sub and args[1] = r.ip.
func MakeIsIPAllowedFunc(checker *PolicyChecker) govaluate.ExpressionFunction {
	return func(args ...interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("IP policy function requires role and client IP")
		}
		sub, ok := args[0].(string)
		if !ok {
			return false, fmt.Errorf("IP policy role subject must be a string")
		}
		roleID, ok := parseRoleID(sub)
		if !ok {
			return false, fmt.Errorf("IP policy role subject is invalid")
		}
		ip, ok := args[1].(string)
		if !ok {
			return false, fmt.Errorf("IP policy client IP must be a string")
		}
		if checker == nil {
			return false, fmt.Errorf("policy checker is not initialized")
		}
		return checker.IsIPAllowed(roleID, ip)
	}
}

// MakeIsRegionAllowedFunc wraps the region check as a Casbin custom function.
// Casbin calls it with args[0] = p.sub and args[1] = r.ip.
func MakeIsRegionAllowedFunc(checker *PolicyChecker) govaluate.ExpressionFunction {
	return func(args ...interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("region policy function requires role and client IP")
		}
		sub, ok := args[0].(string)
		if !ok {
			return false, fmt.Errorf("region policy role subject must be a string")
		}
		roleID, ok := parseRoleID(sub)
		if !ok {
			return false, fmt.Errorf("region policy role subject is invalid")
		}
		ip, ok := args[1].(string)
		if !ok {
			return false, fmt.Errorf("region policy client IP must be a string")
		}
		if checker == nil {
			return false, fmt.Errorf("policy checker is not initialized")
		}
		return checker.IsRegionAllowed(roleID, ip)
	}
}

// RegisterCasbinFunctions registers all custom access policy functions on the given enforcer.
// The enforcer must implement AddFunction(name string, fn govaluate.ExpressionFunction).
type functionAdder interface {
	AddFunction(name string, fn govaluate.ExpressionFunction)
}

// RegisterCasbinFunctions registers all custom access policy functions.
func RegisterCasbinFunctions(enforcer functionAdder, checker *PolicyChecker) {
	if enforcer == nil {
		return
	}
	enforcer.AddFunction("isTimeValid", MakeIsTimeValidFunc(checker))
	enforcer.AddFunction("isIPAllowed", MakeIsIPAllowedFunc(checker))
	enforcer.AddFunction("isRegionAllowed", MakeIsRegionAllowedFunc(checker))
}

// ActionAccessPolicyMatcherExpr 接收 Authorizer 已从用户成员图解析出的直接角色，
// 再只沿 g4 角色继承图匹配 p2。g4 对同名节点的自反匹配在这里表示角色自己的权限，
// 不再把同 ID 的用户误认为角色。
const ActionAccessPolicyMatcherExpr = "r2.super || (g4(r2.sub, p2.sub, r2.dom) && r2.dom == p2.dom && r2.obj == p2.obj && (r2.act == p2.act || p2.act == '*') && isTimeValid(p2.sub) && isIPAllowed(p2.sub, r2.ip) && isRegionAllowed(p2.sub, r2.ip))"

// RequestDefWithIP is the Casbin request definition with an additional IP token.
const RequestDefWithIP = "sub, dom, obj, act, ip, super"

// formatMatcherError returns a human-readable error for matcher issues.
func formatMatcherError(reason string) string {
	return fmt.Sprintf("access policy check failed: %s", reason)
}
