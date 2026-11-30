# 多租户架构

Cool-Platform 采用 Shared + Dedicated 混合多租户架构,支持从中小企业到大型企业的灵活部署。

## 架构模式

### 混合模式

- **Shared(共享数据库)**: 小租户通过 `tenant_id` 字段隔离,成本低
- **Dedicated(独立数据库)**: 大企业客户独立数据库,物理隔离,安全性高

```
┌──────────────────────────────────────────────────────┐
│                 共享数据库 (Shared)                    │
│                                                      │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐    │
│  │ tenant_1   │  │ tenant_2   │  │ tenant_3   │    │
│  │ (字段隔离)  │  │ (字段隔离)  │  │ (字段隔离)  │    │
│  └────────────┘  └────────────┘  └────────────┘    │
└──────────────────────────────────────────────────────┘

┌──────────────────────┐    ┌──────────────────────┐
│  独立数据库 (Tenant A)│    │  独立数据库 (Tenant B)│
│                      │    │                      │
│  ┌──────────────┐   │    │  ┌──────────────┐   │
│  │ accounts     │   │    │  │ accounts     │   │
│  │ documents    │   │    │  │ documents    │   │
│  └──────────────┘   │    │  └──────────────┘   │
└──────────────────────┘    └──────────────────────┘
```

## 租户模型

### tenant 表

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |
| `name` | string | 租户名称 |
| `slug` | string | 租户标识(用于域名识别) |
| `type` | int | 租户类型(1企业 2个人) |
| `db_type` | string | 数据库类型(shared/dedicated) |
| `db_dsn` | string | 数据库连接信息(仅 dedicated 使用) |
| `max_users` | int | 最大用户数 |
| `max_storage` | int | 最大存储空间(GB) |
| `status` | int | 状态(1正常 2暂停 3删除) |

### 用户归属

**设计决策: 用户只能属于一个租户**

- `account.tenant_id` 直接标识用户归属
- 用户注册时绑定租户
- 不可跨租户登录

## 数据隔离策略

### Level 1: 字段隔离 (Shared)

通过 `tenant_id` 字段区分不同租户的数据。

**适用场景**: 小租户、共享数据库

**实现**:
```go
// 所有业务表包含 tenant_id 字段
type Account struct {
    ID       int64
    TenantID int64  // 租户隔离字段
    Username string
    // ...
}
```

### Level 2: Schema 隔离

不同租户使用不同的数据库 Schema(规划中)。

**适用场景**: 中型租户

### Level 3: 数据库隔离 (Dedicated)

不同租户使用独立的数据库实例。

**适用场景**: 大企业客户

**实现**:
```go
// 根据租户类型路由到不同数据库
func GetDB(tenantID string) *sql.DB {
    tenant := GetTenant(tenantID)
    if tenant.DBType == "dedicated" {
        return GetDedicatedDB(tenant.DSN)
    }
    return GetSharedDB()
}
```

## 租户识别

系统支持三种租户识别方式:

### 1. JWT Token 识别

```go
// 从 JWT Claims 中提取 tenant_id
claims, _ := auth.FromContext(ctx)
tenantID := claims.TenantID
```

**JWT 结构**:
```json
{
  "uid": "123456789",
  "tid": "1",        // 租户 ID
  "acc": "admin"
}
```

### 2. HTTP Header 识别

```http
GET /v1/accounts
X-Tenant-Slug: company-a
Authorization: Bearer {token}
```

### 3. 域名识别

```
tenant-a.example.com  →  tenant slug: tenant-a
tenant-b.example.com  →  tenant slug: tenant-b
```

**Nginx 配置**:
```nginx
server {
    server_name ~^(?<tenant>.+)\.example\.com$;
    
    location / {
        proxy_set_header X-Tenant-Slug $tenant;
        proxy_pass http://core_service;
    }
}
```

## 数据路由实现

### TenantDBManager

负责管理共享数据库和独立数据库的连接池:

```go
type TenantDBManager struct {
    sharedDB    *ent.Client          // 共享数据库
    dedicatedDB map[string]*ent.Client // 独立数据库缓存
    mu          sync.RWMutex
}

// 获取租户数据库
func (m *TenantDBManager) GetClient(tenantID int64) (*ent.Client, error) {
    tenant, err := m.GetTenant(tenantID)
    if err != nil {
        return nil, err
    }
    
    if tenant.DBType == "dedicated" {
        return m.getDedicatedClient(tenant)
    }
    return m.sharedDB, nil
}
```

### TenantInterceptor (中间件)

自动注入租户上下文到请求:

```go
func TenantInterceptor() middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            // 1. 识别租户
            tenantID, err := resolveTenant(ctx)
            if err != nil {
                return nil, err
            }
            
            // 2. 验证租户状态
            tenant, err := tenantRepo.GetByID(ctx, tenantID)
            if tenant.Status != 1 {
                return nil, errors.Forbidden("TENANT_DISABLED", "租户已禁用")
            }
            
            // 3. 注入租户上下文
            ctx = auth.NewContext(ctx, &auth.Claims{
                TenantID: tenantID,
            })
            
            // 4. 获取数据库连接
            db, err := dbManager.GetClient(tenantID)
            ctx = data.NewContext(ctx, db)
            
            return handler(ctx, req)
        }
    }
}
```

### ENT 查询拦截

自动为所有查询添加 `tenant_id` 过滤:

```go
// ENT Hook 自动注入 tenant_id
func TenantHook() ent.Hook {
    return func(next ent.Mutator) ent.Mutator {
        return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
            tenantID := auth.GetTenantID(ctx)
            
            // 为查询添加 tenant_id 条件
            if mq, ok := m.(interface{ Where(...predicate) }); ok {
                mq.Where(account.TenantID(tenantID))
            }
            
            // 为创建设置 tenant_id
            if m.Op() == ent.OpCreate {
                m.SetField("tenant_id", tenantID)
            }
            
            return next.Mutate(ctx, m)
        })
    }
}
```

## 数据迁移

### Shared → Dedicated 迁移

支持租户从共享数据库迁移到独立数据库:

```go
type TenantMigrator struct {
    sharedDB    *ent.Client
    dedicatedDB *ent.Client
}

// 迁移租户数据
func (m *TenantMigrator) Migrate(ctx context.Context, tenantID int64) error {
    // 1. 创建独立数据库
    // 2. 创建表结构
    // 3. 迁移数据
    // 4. 验证数据完整性
    // 5. 切换数据库路由
    // 6. 更新租户配置
}
```

## 安全策略

### 1. 强制租户隔离

- 所有查询自动注入 `tenant_id` 条件
- 禁止手动移除租户过滤
- 跨租户访问直接拒绝

### 2. 数据加密

- 敏感字段加密存储(密码、密钥)
- 租户间加密密钥隔离

### 3. 审计日志

- 记录所有跨租户操作尝试
- 租户数据访问审计

### 4. 资源限制

- `max_users`: 最大用户数限制
- `max_storage`: 最大存储空间限制
- 超限后拒绝创建

## 最佳实践

### 创建新租户

```go
// 1. 创建租户
tenant := &biz.Tenant{
    Name:       "企业名称",
    Slug:       "company-slug",
    Type:       1,
    DBType:     "shared",  // 或 "dedicated"
    MaxUsers:   100,
    MaxStorage: 10,
}

// 2. 创建默认管理员
admin := &biz.Account{
    TenantID: tenant.ID,
    Username: "admin",
    Role:     "admin",
}

// 3. 初始化租户数据
// - 默认角色
// - 默认菜单
// - 默认配置
```

### 查询租户数据

```go
// ✅ 正确: 自动注入 tenant_id
accounts, err := accountRepo.List(ctx)

// ❌ 错误: 尝试跨租户访问
ctx = auth.NewContext(ctx, &auth.Claims{TenantID: otherTenantID})
accounts, err := accountRepo.List(ctx)  // 返回空或错误
```

## 部署考虑

### 共享数据库部署

```yaml
# docker-compose.yaml
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_DB: cool_platform_shared
```

### 独立数据库部署

```yaml
# 为租户 A 创建独立数据库
services:
  postgres-tenant-a:
    image: postgres:16
    environment:
      POSTGRES_DB: cool_platform_tenant_a
    volumes:
      - tenant-a-data:/var/lib/postgresql/data
```

### Kubernetes 部署

```yaml
# 为独立数据库租户创建独立 StatefulSet
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres-tenant-a
spec:
  template:
    spec:
      containers:
      - name: postgres
        env:
        - name: POSTGRES_DB
          value: cool_platform_tenant_a
```

## 相关文档

- [系统管理 API](../module/core/api/system.md) - 租户管理接口
- [架构总览](./architecture.md) - 整体架构设计

---

**更新时间**: 2026-05-17 03:18:00
