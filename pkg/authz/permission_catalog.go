package authz

import (
	"context"
	"fmt"
	"strings"

	"entgo.io/ent/dialect/sql"
)

// PermissionCatalog 读取共享授权库里已启用的接口策略。角色关系由 Casbin 独立维护。
// 从权威表读取可使禁用、改码和删除立即对所有实例生效。
type PermissionCatalog struct {
	driver *sql.Driver
}

func NewPermissionCatalog(driver *sql.Driver) *PermissionCatalog {
	return &PermissionCatalog{driver: driver}
}

func (c *PermissionCatalog) FindPermissionByPathMethod(ctx context.Context, path, method string) (string, bool, error) {
	table := sql.Table("permission")
	query, args := sql.Dialect(c.driver.Dialect()).Select("code").From(table).
		Where(sql.And(sql.EQ("path", path), sql.EqualFold("method", strings.ToUpper(method)), sql.EQ("status", 1))).
		Limit(2).Query()
	rows, err := c.driver.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return "", false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return "", false, rows.Err()
	}
	var code string
	if err := rows.Scan(&code); err != nil {
		return "", false, err
	}
	if rows.Next() {
		return "", false, fmt.Errorf("multiple permissions for %s %s", method, path)
	}
	if err := rows.Err(); err != nil {
		return "", false, err
	}
	return code, true, nil
}
