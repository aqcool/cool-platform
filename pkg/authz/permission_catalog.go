package authz

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

const defaultPermissionCatalogTTL = 30 * time.Second

type catalogCacheEntry struct {
	code      string
	expiresAt time.Time
}

// PermissionCatalog 读取共享授权库里已启用的接口策略。授权关系由 OpenFGA 独立维护。
// 查询按 tenant_id IN (0, 当前租户) 限定作用域，并带短 TTL 内存缓存避免每次请求直查权限表。
type PermissionCatalog struct {
	driver  *sql.Driver
	ttl     time.Duration
	mu      sync.RWMutex
	entries map[string]catalogCacheEntry
}

// NewPermissionCatalog 创建带默认 30 秒 TTL 缓存的权限目录。
func NewPermissionCatalog(driver *sql.Driver) *PermissionCatalog {
	return NewPermissionCatalogWithTTL(driver, defaultPermissionCatalogTTL)
}

// NewPermissionCatalogWithTTL 创建指定缓存 TTL 的权限目录（ttl<=0 时禁用缓存）。
func NewPermissionCatalogWithTTL(driver *sql.Driver, ttl time.Duration) *PermissionCatalog {
	return &PermissionCatalog{
		driver:  driver,
		ttl:     ttl,
		entries: make(map[string]catalogCacheEntry),
	}
}

// Invalidate 清空内存中的路由权限缓存。
func (c *PermissionCatalog) Invalidate() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries = make(map[string]catalogCacheEntry)
	c.mu.Unlock()
}

func resolveCatalogTenantID(ctx context.Context) int64 {
	if claims, ok := authn.FromContext(ctx); ok && claims.TenantID > 0 {
		return claims.TenantID
	}
	if tid := pkgMiddleware.GetTenantIDFromContext(ctx); tid > 0 {
		return tid
	}
	return 0
}

func (c *PermissionCatalog) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	methodUpper := strings.ToUpper(strings.TrimSpace(method))
	tenantID := resolveCatalogTenantID(ctx)
	cacheKey := fmt.Sprintf("%d|%s|%s", tenantID, methodUpper, path)

	if c.ttl > 0 {
		now := time.Now()
		c.mu.RLock()
		entry, ok := c.entries[cacheKey]
		c.mu.RUnlock()
		if ok && now.Before(entry.expiresAt) {
			return entry.code, true, nil
		}
	}

	table := sql.Table("permission")
	predicates := []*sql.Predicate{
		sql.EQ("path", path),
		sql.EqualFold("method", methodUpper),
		sql.EQ("status", 1),
	}
	if tenantID > 0 {
		predicates = append(predicates, sql.Or(sql.EQ("tenant_id", 0), sql.EQ("tenant_id", tenantID)))
	} else {
		predicates = append(predicates, sql.EQ("tenant_id", 0))
	}

	query, args := sql.Dialect(c.driver.Dialect()).Select("code", "tenant_id").From(table).
		Where(sql.And(predicates...)).
		Query()
	rows, err := c.driver.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return "", false, err
	}
	defer rows.Close()

	var tenantCodes []string
	var platformCodes []string
	for rows.Next() {
		var code string
		var rowTenantID int64
		if err := rows.Scan(&code, &rowTenantID); err != nil {
			return "", false, err
		}
		if tenantID > 0 && rowTenantID == tenantID {
			tenantCodes = append(tenantCodes, code)
		} else if rowTenantID == 0 {
			platformCodes = append(platformCodes, code)
		}
	}
	if err := rows.Err(); err != nil {
		return "", false, err
	}

	var resolved string
	switch {
	case len(tenantCodes) > 1:
		return "", false, fmt.Errorf("multiple permissions for %s %s (tenant %d)", methodUpper, path, tenantID)
	case len(tenantCodes) == 1:
		resolved = tenantCodes[0]
	case len(platformCodes) > 1:
		return "", false, fmt.Errorf("multiple permissions for %s %s", methodUpper, path)
	case len(platformCodes) == 1:
		resolved = platformCodes[0]
	default:
		return "", false, nil
	}

	if c.ttl > 0 {
		c.mu.Lock()
		c.entries[cacheKey] = catalogCacheEntry{
			code:      resolved,
			expiresAt: time.Now().Add(c.ttl),
		}
		c.mu.Unlock()
	}
	return resolved, true, nil
}

// StaticPermissionCatalog 为独立微服务提供零 SQL 依赖的静态路由权限映射。
type StaticPermissionCatalog struct {
	routes map[string]string
}

// NewStaticPermissionCatalog 构建静态路由权限映射，键格式为 "METHOD /path"。
func NewStaticPermissionCatalog(routes map[string]string) *StaticPermissionCatalog {
	normalized := make(map[string]string, len(routes))
	for k, code := range routes {
		parts := strings.Fields(strings.TrimSpace(k))
		if len(parts) != 2 || code == "" {
			continue
		}
		normalized[strings.ToUpper(parts[0])+" "+parts[1]] = code
	}
	return &StaticPermissionCatalog{routes: normalized}
}

// FindPermissionByPathMethod 在内存中按方法和路径直接解析权限编码。
func (c *StaticPermissionCatalog) FindPermissionByPathMethod(_ context.Context, path, method string) (string, bool, error) {
	if c == nil || len(c.routes) == 0 {
		return "", false, nil
	}
	key := strings.ToUpper(strings.TrimSpace(method)) + " " + strings.TrimSpace(path)
	code, ok := c.routes[key]
	return code, ok, nil
}
