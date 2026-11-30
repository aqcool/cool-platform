# 权限系统

Cool-Platform 采用 OpenFGA 实现细粒度权限管理,结合 RBAC 角色模板,提供灵活统一的权限控制。

## 权限架构

```
┌─────────────────────────────────────────────────────────────┐
│                      权限控制层                              │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  租户级权限                                                  │
│  ├── owner: 租户所有者                                       │
│  ├── admin: 租户管理员                                       │
│  └── member: 租户成员                                        │
│                                                             │
│  功能权限 (菜单/操作)                                        │
│  ├── role viewer: 角色可访问菜单                              │
│  ├── role editor: 角色可编辑菜单                              │
│  └── action permitted: 允许执行操作                           │
│                                                             │
│  数据权限 (行级)                                             │
│  ├── dept member: 部门成员可见                               │
│  ├── dept manager: 部门经理可管理                             │
│  └── document owner/editor/viewer                           │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## OpenFGA 权限模型

### 核心类型定义

```yaml
model
  schema 1.1

# 租户
type tenant
  relations
    define owner: [user]
    define admin: [user] or owner
    define member: [user]
    define can_manage: admin or owner
    define can_view: member or admin

# 用户
type user
  relations
    define tenant: [tenant]
    define dept: [dept]
    define posts: [post]

# 部门
type dept
  relations
    define parent: [dept]
    define member: [user] or member from parent
    define manager: [user]
    define can_view: member or manager
    define can_manage: manager

# 角色
type role
  relations
    define assignee: [user]
    define tenant: [tenant]
    define can_view: assignee or can_manage from tenant
    define can_edit: assignee or can_manage from tenant

# 菜单
type menu
  relations
    define viewer: [role]
    define editor: [role]
    define tenant: [tenant]
    define can_view: viewer or can_manage from tenant
    define can_edit: editor or can_manage from tenant

# 操作
type action
  relations
    define permitted: [role]
    define tenant: [tenant]
    define can_execute: permitted or can_manage from tenant
```

### 权限关系说明

| 关系 | 说明 | 示例 |
|------|------|------|
| `owner` | 资源所有者 | 租户所有者 |
| `admin` | 管理员权限 | 租户管理员 |
| `member` | 成员权限 | 租户普通成员 |
| `assignee` | 分配关系 | 用户分配角色 |
| `viewer` | 查看权限 | 角色可查看菜单 |
| `editor` | 编辑权限 | 角色可编辑菜单 |
| `permitted` | 允许执行 | 角色可执行操作 |

## RBAC 集成

### 角色作为权限模板

虽然使用 OpenFGA 管理权限关系,但 `role` 表仍保留作为权限模板:

```go
type Role struct {
    ID          int64
    TenantID    int64
    Name        string  // 角色名称
    Key         string  // 角色标识 (admin, manager, user)
    DataScope   int     // 数据范围
    Status      int
}
```

**角色的作用**:
1. 定义角色的默认权限集
2. 创建/更新角色时同步到 OpenFGA
3. 用于角色列表展示和权限模板管理
4. 简化批量权限分配

### 权限分配流程

```
1. 创建角色
   ↓
2. 为角色分配菜单权限 (OpenFGA: role viewer/editor)
   ↓
3. 为角色分配操作权限 (OpenFGA: action permitted)
   ↓
4. 将用户分配到角色 (OpenFGA: role assignee)
   ↓
5. 用户继承角色的所有权限
```

**代码实现**:

```go
// 创建角色并同步到 OpenFGA
func (uc *RoleUsecase) CreateRole(ctx context.Context, role *biz.Role) error {
    // 1. 保存角色到数据库
    if err := uc.roleRepo.Create(ctx, role); err != nil {
        return err
    }
    
    // 2. 同步到 OpenFGA
    tuples := []*openfga.Tuple{
        {
            User:     fmt.Sprintf("role:%d", role.ID),
            Relation: "can_view",
            Object:   fmt.Sprintf("menu:*"),
        },
    }
    return uc.openfgaRepo.WriteTuples(ctx, tuples)
}

// 分配角色给用户
func (uc *RoleUsecase) AssignRole(ctx context.Context, userID, roleID int64) error {
    // 在 OpenFGA 中创建关系
    tuple := &openfga.Tuple{
        User:     fmt.Sprintf("user:%d", userID),
        Relation: "assignee",
        Object:   fmt.Sprintf("role:%d", roleID),
    }
    return uc.openfgaRepo.WriteTuple(ctx, tuple)
}
```

## 权限检查

### 菜单权限检查

```go
// 检查用户是否有权访问菜单
func (uc *MenuUsecase) CheckPermission(ctx context.Context, userID, menuID int64) error {
    // 查询 OpenFGA
    allowed, err := uc.openfgaRepo.Check(ctx, &openfga.CheckRequest{
        User:     fmt.Sprintf("user:%d", userID),
        Relation: "can_view",
        Object:   fmt.Sprintf("menu:%d", menuID),
    })
    
    if !allowed {
        return auth.ErrForbidden
    }
    return nil
}
```

### 操作权限检查

```go
// 中间件: 检查操作权限
func PermissionMiddleware(action string) middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            userID := auth.GetUserID(ctx)
            
            // 检查权限
            allowed, _ := openfga.Check(ctx, &openfga.CheckRequest{
                User:     fmt.Sprintf("user:%d", userID),
                Relation: "can_execute",
                Object:   fmt.Sprintf("action:%s", action),
            })
            
            if !allowed {
                return nil, errors.Forbidden("PERMISSION_DENIED", "无权限执行此操作")
            }
            
            return handler(ctx, req)
        }
    }
}
```

### 数据权限检查

```go
// 数据范围过滤
func (r *accountRepo) List(ctx context.Context) ([]*biz.Account, error) {
    userID := auth.GetUserID(ctx)
    dataScope := auth.GetDataScope(ctx)
    
    query := r.data.db.Account.Query()
    
    switch dataScope {
    case biz.DataScopeAll:
        // 全部数据
    case biz.DataScopeDept:
        // 本部门数据
        deptID := auth.GetDeptID(ctx)
        query = query.Where(account.DeptID(deptID))
    case biz.DataScopeDeptAndChildren:
        // 本部门及下级
        deptID := auth.GetDeptID(ctx)
        query = query.Where(account.DeptIDIn(getChildDepts(ctx, deptID)...))
    case biz.DataScopeSelf:
        // 仅本人
        query = query.Where(account.ID(userID))
    }
    
    return query.All(ctx)
}
```

## 权限迁移

### RBAC → OpenFGA 迁移

已从传统 RBAC 中间表迁移到 OpenFGA:

**删除的表**:
- `account_role`: 用户-角色关联
- `role_menu`: 角色-菜单关联

**迁移脚本**:

```go
func MigrateRBAC2OpenFGA(ctx context.Context) error {
    // 1. 读取所有 account_role 关系
    accountRoles, _ := db.AccountRole.Query().All(ctx)
    
    // 2. 转换为 OpenFGA tuples
    for _, ar := range accountRoles {
        tuple := &openfga.Tuple{
            User:     fmt.Sprintf("user:%d", ar.AccountID),
            Relation: "assignee",
            Object:   fmt.Sprintf("role:%d", ar.RoleID),
        }
        openfga.WriteTuple(ctx, tuple)
    }
    
    // 3. 读取所有 role_menu 关系
    roleMenus, _ := db.RoleMenu.Query().All(ctx)
    
    // 4. 转换为 OpenFGA tuples
    for _, rm := range roleMenus {
        tuple := &openfga.Tuple{
            User:     fmt.Sprintf("role:%d", rm.RoleID),
            Relation: "viewer",
            Object:   fmt.Sprintf("menu:%d", rm.MenuID),
        }
        openfga.WriteTuple(ctx, tuple)
    }
    
    // 5. 删除中间表
    db.AccountRole.Delete().Exec(ctx)
    db.RoleMenu.Delete().Exec(ctx)
    
    return nil
}
```

## 客户端封装

### OpenFGA Client

```go
type OpenFGAClient struct {
    client *sdk.OpenFgaClient
    storeID string
}

// 检查权限
func (c *OpenFGAClient) Check(ctx context.Context, req *CheckRequest) (bool, error) {
    resp, err := c.client.Check(ctx).Body(openfgaclient.ClientCheckRequest{
        User:     req.User,
        Relation: req.Relation,
        Object:   req.Object,
    }).Execute()
    
    return resp.Allowed, err
}

// 写入权限关系
func (c *OpenFGAClient) WriteTuple(ctx context.Context, tuple *Tuple) error {
    _, err := c.client.WriteTuples(ctx).Body(openfgaclient.ClientWriteRequest{
        Writes: &[]openfgaclient.ClientTupleKey{
            {
                User:     tuple.User,
                Relation: tuple.Relation,
                Object:   tuple.Object,
            },
        },
    }).Execute()
    
    return err
}

// 批量查询用户权限
func (c *OpenFGAClient) ListObjects(ctx context.Context, userID, relation, objType string) ([]string, error) {
    resp, err := c.client.ListObjects(ctx).Body(openfgaclient.ClientListObjectsRequest{
        User:     userID,
        Relation: relation,
        Type:     objType,
    }).Execute()
    
    return resp.Objects, err
}
```

## 权限模型配置

### model.fga

完整的权限模型定义在 `pkg/authz/model.fga`:

```yaml
model
  schema 1.1

type tenant
  relations
    define owner: [user]
    define admin: [user] or owner
    define member: [user]
    define can_manage: admin or owner
    define can_view: member or admin

type user
  relations
    define tenant: [tenant]
    define dept: [dept]
    define posts: [post]

type dept
  relations
    define parent: [dept]
    define member: [user] or member from parent
    define manager: [user]
    define can_view: member or manager
    define can_manage: manager

type role
  relations
    define assignee: [user]
    define tenant: [tenant]
    define can_view: assignee or can_manage from tenant
    define can_edit: assignee or can_manage from tenant

type menu
  relations
    define viewer: [role]
    define editor: [role]
    define tenant: [tenant]
    define can_view: viewer or can_manage from tenant
    define can_edit: editor or can_manage from tenant

type action
  relations
    define permitted: [role]
    define tenant: [tenant]
    define can_execute: permitted or can_manage from tenant

type document
  relations
    define owner: [user]
    define editor: [user, role]
    define viewer: [user, role]
    define dept: [dept]
    define tenant: [tenant]
    define can_view: viewer or editor or owner or can_manage from tenant
    define can_edit: editor or owner or can_manage from tenant
    define can_delete: owner or can_manage from tenant
```

### 初始化配置

```bash
# 初始化 OpenFGA
cd scripts
go run init_openfga.go

# 加载权限模型
curl -X PUT http://localhost:8080/stores/{store_id}/authorization-model \
  -H "Content-Type: application/json" \
  -d @pkg/authz/model.json
```

## 最佳实践

### 1. 权限检查位置

- **Service 层**: 接口级权限检查
- **Middleware**: 通用权限中间件
- **Data 层**: 数据级权限过滤

### 2. 缓存策略

```go
// 缓存用户权限(5分钟)
func (uc *MenuUsecase) GetUserMenus(ctx context.Context, userID int64) ([]*biz.Menu, error) {
    cacheKey := fmt.Sprintf("user:menus:%d", userID)
    
    // 尝试从缓存获取
    if cached, err := uc.cache.Get(ctx, cacheKey); err == nil {
        return cached, nil
    }
    
    // 查询 OpenFGA
    menuIDs, _ := uc.openfga.ListObjects(ctx, 
        fmt.Sprintf("user:%d", userID), 
        "can_view", 
        "menu")
    
    // 查询菜单详情
    menus, _ := uc.menuRepo.GetByIDs(ctx, menuIDs)
    
    // 缓存结果
    uc.cache.Set(ctx, cacheKey, menus, 5*time.Minute)
    
    return menus, nil
}
```

### 3. 错误处理

```go
// 权限不足时返回标准错误
if !allowed {
    return nil, errors.Forbidden(
        "PERMISSION_DENIED",
        fmt.Sprintf("用户 %d 无权执行操作 %s", userID, action),
    )
}
```

## 权限中间件使用

权限中间件在 `pkg/middleware/authz.go` 中实现，提供以下拦截器：

| 拦截器 | 用途 |
|--------|------|
| `MenuAccessInterceptor` | 菜单访问权限 |
| `ActionPermissionInterceptor` | 操作权限 |
| `DocumentAccessInterceptor` | 文档访问权限 |
| `FileAccessInterceptor` | 文件访问权限 |
| `TenantAccessInterceptor` | 租户访问权限 |
| `TenantAdminInterceptor` | 租户管理员权限 |

### 使用方式

**方式一：Server 配置全局中间件**

```go
// app/core/internal/server/http.go
func NewHTTPServer(c *conf.Server, authzClient *authz.Client, ...) *http.Server {
    var opts = []http.ServerOption{
        http.Middleware(
            recovery.Recovery(),
            auth.Middleware(),
            // middleware.MenuAccessInterceptor(authzClient, "user_management"),
        ),
    }
    // ...
}
```

**方式二：Biz 层权限检查（推荐）**

```go
// app/core/internal/biz/account.go
func (uc *AccountUsecase) DeleteAccount(ctx context.Context, id int64) error {
    a, ok := auth.FromContext(ctx)
    if !ok {
        return auth.ErrUnauthorized
    }
    
    // 检查权限
    allowed, err := uc.authz.CheckActionPermission(ctx, a.UserID, "account_delete")
    if err != nil {
        return err
    }
    if !allowed {
        return auth.ErrForbidden
    }
    
    return uc.account.DeleteAccount(ctx, id)
}
```

### 最佳实践

1. **优先在 Biz 层检查权限**：更灵活，可根据业务逻辑动态调整
2. **使用 Action 权限**：为每个操作定义唯一标识符（如 `user_create`）
3. **缓存权限结果**：频繁检查可使用 Redis 缓存
4. **记录检查日志**：方便排查权限问题

## 相关文档

- [认证系统](./authentication.md)
- [微服务架构](./microservices.md)
- [多租户架构](./multi-tenant.md)
- [OpenFGA 配置](../configuration/openfga-config.md)

---

**更新时间**: 2026-05-17 13:00:03
