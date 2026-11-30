# 常见问题

本文档收集开发、联调与部署过程中的常见问题和解决方案。

## 后端问题

### 端口被占用

**问题**：启动服务时报错 `bind: address already in use`

**解决方案**：

先确认各服务默认端口：Gateway `8080`、Core `8300`/`9300`、MindCore `8400`/`9400`、Message `8500`/`8600`、Storage `8103`/`9103`。

```bash
# 查找占用端口的进程（以 Gateway 8080 或 Core 8300 为例）
lsof -i :8080
lsof -i :8300

# 终止进程
kill -9 <PID>

# 或修改对应服务 configs/config.yaml 中的监听端口
```

### 数据库连接失败

**问题**：`connection refused` 或 `no such host`

**解决方案**：

1. 检查数据库容器是否健康运行：
   ```bash
   cd docker && docker compose ps
   ```
2. 核对 `docker/.env` 与服务 `configs/config.yaml` 中的连接串（密码是否一致）：
   ```yaml
   data:
     database:
       driver: postgres
       source: postgres://postgres:<password>@127.0.0.1:5432/cool-platform?sslmode=disable
   ```
3. 首次启动请确认已通过 `cp docker/.env.example docker/.env` 或 `./docker/generate-secrets.sh` 初始化密钥。

### API 返回 401

**问题**：请求 API 返回 `401 Unauthorized`

**解决方案**：

1. 检查是否通过 Gateway 登录获取 Token（或直连 Core `:8300/v1/auth/login`）：
   ```bash
   curl -X POST http://localhost:8080/core/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"admin","password":"123456"}'
   ```
2. 检查请求头格式：`Authorization: Bearer <access_token>`。
3. **Gateway 转发到下游服务报 401**：
   - Gateway 校验外部 Token 后，会签发短生命周期的内部 JWT 并通过 `X-Internal-Token` 请求头传递给下游服务（不再信任客户端明文 `X-User-*` 请求头）。
   - 检查 Gateway 与下游微服务配置的 `INTERNAL_JWT_SECRET`（或 `COOL_INTERNAL_JWT_SECRET`）是否完全一致。
   - 切勿绕过 Gateway 直接向受保护的下游端口发送无有效 `X-Internal-Token` 的请求。

### 出站 HTTP 请求被拒绝或离线环境拉取失败

**问题**：Workflow HTTP 节点、插件或模型集成请求内网地址报错 `outbound address ... is not allowed`，或在断网环境下 MindCore 尝试访问 `models.dev`。

**解决方案**：

1. **政企内网私有网段访问**：后端通过 `pkg/security` 对出站请求执行 SSRF 防护，默认禁止访问私有 IP 段。如需访问内网模型服务或业务系统，可设置环境变量：
   ```bash
   export COOL_ALLOW_PRIVATE_OUTBOUND=true
   ```
   > 注意：即便开启该开关，平台仍始终禁止访问回环地址（`127.0.0.1`/`localhost`）、链路本地/云元数据地址（`169.254.169.254`）以及平台自身内部服务域名（`core`、`gateway`、`postgres`、`redis` 等）。
2. **完全离线/断网环境**：设置环境变量禁用公网模型目录拉取：
   ```bash
   export COOL_OFFLINE_MODE=true
   ```

### Wire 生成失败

**问题**：`wire: no injector found`

**解决方案**：

1. 确保 `wire.go` 文件包含 `//go:build wireinject` 标签。
2. 确保 `wire.Build` 所在函数体末尾返回占位值（如 `return nil, nil, nil`）。
3. 在服务目录重新生成：
   ```bash
   cd app/core
   make generate
   # 或直接执行
   wire ./cmd/core
   ```

### ENT 生成失败

**问题**：`ent: schema not found`

**解决方案**：

1. 确保 Schema 文件位于 `app/<service>/internal/data/ent/schema/*.go`。
2. 确保结构体嵌入 `ent.Schema`。
3. 在服务目录重新生成：
   ```bash
   go generate ./internal/data/ent
   ```

## 前端问题

### 前端热重载失效

**问题**：修改代码后页面不自动刷新

**解决方案**：

1. 清除 Vite 缓存并重启：
   ```bash
   cd web
   pnpm clean:cache
   pnpm dev
   ```
2. 若在虚拟文件系统或容器挂载目录下运行，可在 `web/vite.config.ts` 中为 `server.watch` 开启 `usePolling: true`。

### API 请求跨域

**问题**：浏览器控制台提示 `CORS error`

**解决方案**：

1. **本地开发**：前端默认运行在 `http://localhost:8002`，`web/vite.config.ts` 已将 `/core/v1`、`/mindcore/v1`、`/message/v1`、`/storage/v1`、`/socket.io` 代理到 `http://127.0.0.1:8080`，优先使用同源代理路径请求，避免直接跨域请求后端端口。
2. **Gateway CORS 配置**：检查 `app/gateway/configs/config.yaml`（或 `docker/config/gateway/config.yaml`）中的 `cors.allow_origins`，确保包含前端访问源。

### TypeScript 类型错误

**问题**：`Property 'xxx' does not exist on type 'YYY'`

**解决方案**：

1. 运行类型检查定位问题：
   ```bash
   cd web
   pnpm typecheck
   ```
2. 若后端 Proto 定义有变更，先重新生成前端 API 类型或同步对应 `web/src/api/<service>/` 定义：
   ```bash
   cd web
   pnpm gen:api-types
   ```

## 部署问题

### Docker 环境变量缺失或密钥未初始化

**问题**：`docker compose up` 提示环境变量未设置或服务因密钥为空退出

**解决方案**：

```bash
cd docker
# 生成包含 PostgreSQL / Redis / RustFS / Qdrant / Neo4j / MindCore / INTERNAL_JWT_SECRET 的随机密钥
./generate-secrets.sh
# 或从模板复制后手动填写
cp .env.example .env
```

### 容器启动后立即退出

**问题**：容器启动后状态为 `Exited`

**解决方案**：

1. 查看容器日志：
   ```bash
   docker logs <container_name>
   ```
2. 检查挂载的配置文件路径和依赖容器健康状态：
   ```bash
   cd docker
   docker compose ps
   docker compose logs postgres redis etcd
   ```

### 本地开发重置数据库

**问题**：开发过程中表结构冲突或需要清空测试数据

**解决方案**：

```bash
cd docker
docker compose down -v
docker compose up -d postgres redis etcd rustfs
```

> 警告：`down -v` 会删除所有持久化卷数据，严禁在生产环境执行。

## 其他问题

### Git 提交被拒绝

**问题**：`pre-commit hook failed` 或提交信息校验失败

**解决方案**：

1. 运行格式化与检查：
   ```bash
   # 前端
   cd web && pnpm lint && pnpm typecheck
   # 后端
   go fmt ./... && go test ./...
   ```
2. 确保提交信息符合 Conventional Commits 规范（如 `feat(core): ...`）。

### 依赖下载失败

**问题**：`timeout` 或 `connection refused`

**解决方案**：

```bash
# Go 代理
go env -w GOPROXY=https://goproxy.cn,direct

# pnpm 镜像
pnpm config set registry https://registry.npmmirror.com
```

## 获取帮助

如果以上方案无法解决问题：

1. 查看 [文档总索引](../INDEX.md) 定位对应服务文档
2. 搜索或提交 [GitHub Issues](https://github.com/aqcool/cool-platform/issues)（附上错误日志和环境信息）

---

**更新时间**: 2026-11-27
