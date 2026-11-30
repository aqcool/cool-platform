# OpenFGA 权限系统

本目录包含 OpenFGA 权限系统的客户端实现和权限模型定义。

## 文件说明

| 文件 | 说明 |
|------|------|
| `client.go` | OpenFGA 客户端封装 |
| `middleware.go` | 权限中间件 |
| `model.fga` | OpenFGA 权限模型定义 (DSL 格式) |
| `model.json` | OpenFGA 权限模型定义 (JSON 格式) |

## 前置条件

1. 安装并运行 OpenFGA 服务
   ```bash
   # 使用 Docker 运行 OpenFGA
   docker run -d --name openfga -p 8080:8080 -p 3000:3000 openfga/openfga:latest run
   ```

2. 确保 OpenFGA 服务正常运行
   ```bash
   curl http://localhost:8080/healthz
   ```

## 初始化步骤

### 1. 运行初始化脚本

```bash
cd /Users/anqiang/Desktop/cool-platform
go run scripts/init_openfga.go -api-url http://127.0.0.1:8080
```

脚本会：
- 创建 OpenFGA Store
- 上传权限模型
- 输出 Store ID 和 Authorization Model ID

### 2. 更新配置文件

将输出的 Store ID 更新到 `app/core/configs/config.yaml`:

```yaml
data:
  openfga:
    api_url: http://127.0.0.1:8080
    store_id: <your-store-id>  # 从初始化脚本输出获取
    timeout: 30s
```

### 3. 验证配置

启动应用，查看日志确认 OpenFGA 验证成功：

```bash
cd app/core
go run ./cmd/core -conf ./configs
```

日志应显示：
```
INFO OpenFGA validation successful - Store ID: <your-store-id>
```

## 权限模型

权限模型定义在 `model.fga` (可读格式) 和 `model.json` (机器格式) 中：

- **tenant**: 租户，支持 owner/admin/member 角色
- **user**: 用户，属于租户
- **role**: 角色，可分配给用户
- **menu**: 菜单，支持 viewer/editor 权限
- **action**: 操作权限
- **document**: 文档资源，支持 owner/editor/viewer 权限
- **file**: 文件资源，支持 owner/viewer 权限

## 数据迁移

初始化完成后，运行数据迁移脚本将现有数据同步到 OpenFGA：

```bash
cd app/core
go run ./cmd/migration/sync_openfga.go \
  -db-host 127.0.0.1 \
  -db-port 5432 \
  -db-user postgres \
  -db-password 12345678 \
  -db-name core \
  -api-url http://127.0.0.1:8080 \
  -store-id <your-store-id>
```

### 迁移选项

- `-dry-run`: 模拟运行，不实际写入 OpenFGA
- `-batch-size`: 批量写入大小（默认 1000）

## 故障排查

### OpenFGA 连接失败

检查 OpenFGA 服务是否运行：
```bash
curl http://localhost:8080/healthz
```

### Store ID 未配置

如果看到警告 "OpenFGA store_id is not configured"，请运行初始化脚本并更新配置文件。

### 权限检查失败

1. 确认数据已迁移到 OpenFGA
2. 检查用户-角色关系是否正确
3. 检查角色-菜单关系是否正确

## 参考资料

- [OpenFGA 官方文档](https://openfga.dev/docs)
- [OpenFGA Go SDK](https://github.com/openfga/go-sdk)
- [权限架构设计](../../docs/architecture/permissions.md)
