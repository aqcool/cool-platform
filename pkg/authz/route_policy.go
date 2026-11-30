package authz

import "strings"

// RoutePolicy matches exact paths and path prefixes owned by one service.
type RoutePolicy struct {
	exact    map[string]struct{}
	prefixes []string
}

func NewRoutePolicy(paths, prefixes []string) *RoutePolicy {
	policy := &RoutePolicy{
		exact:    make(map[string]struct{}, len(paths)),
		prefixes: make([]string, 0, len(prefixes)),
	}
	for _, path := range paths {
		if path != "" {
			policy.exact[path] = struct{}{}
		}
	}
	for _, prefix := range prefixes {
		// 空前缀会匹配全部路径，公共端点配置绝不能因此意外退化为全公开。
		if prefix != "" {
			policy.prefixes = append(policy.prefixes, prefix)
		}
	}
	return policy
}

func (p *RoutePolicy) Matches(path string) bool {
	if p == nil || path == "" {
		return false
	}
	if _, ok := p.exact[path]; ok {
		return true
	}
	for _, prefix := range p.prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
