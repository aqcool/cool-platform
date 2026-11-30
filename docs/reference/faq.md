# 常见问题

本文档收集开发过程中的常见问题和解决方案。

## 后端问题

### 端口被占用

**问题**：启动服务时报错 `bind: address already in use`

**解决方案**：

```bash
# 查找占用端口的进程
lsof -i :8000

# 终止进程
kill -9 <PID>

# 或修改配置文件中的端口
vim configs/config.yaml
```

### 数据库连接失败

**问题**：`connection refused` 或 `no such host`

**解决方案**：

1. 检查数据库服务是否启动
   ```bash
   docker ps | grep postgres
   ```

2. 检查配置文件中的数据库连接信息
   ```yaml
   data:
     database:
       driver: postgres
       source: postgres://user:REPLACE_ME@localhost:5432/dbname
   ```

3. 检查网络连通性
   ```bash
   telnet localhost 5432
   ```

### API 返回 401

**问题**：请求 API 返回 `401 Unauthorized`

**解决方案**：

1. 检查 Token 是否正确
   ```bash
   # 获取 Token
   curl -X POST http://localhost:8000/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"admin","password":"password"}'
   ```

2. 检查 Token 是否过期
   - JWT 默认有效期 24 小时
   - 重新登录获取新 Token

3. 检查 Authorization Header 格式
   ```http
   Authorization: Bearer {token}
   ```

### Wire 生成失败

**问题**：`wire: no injector found`

**解决方案**：

1. 确保 `wire.go` 文件有 `//go:build wireinject` 标签
   ```go
   //go:build wireinject
   
   package main
   ```

2. 确保 `wire.Build` 返回值正确
   ```go
   func initApp() (*App, error) {
       wire.Build(...)
       return nil, nil  // 必须有这行
   }
   ```

3. 重新生成
   ```bash
   wire ./cmd/core
   ```

### ENT 生成失败

**问题**：`ent: schema not found`

**解决方案**：

1. 确保 Schema 文件在正确位置
   ```
   internal/data/ent/schema/*.go
   ```

2. 确保 Schema 结构正确
   ```go
   type Account struct {
       ent.Schema
   }
   ```

3. 重新生成
   ```bash
   go generate ./internal/data/ent
   ```

## 前端问题

### 前端热重载失效

**问题**：修改代码后页面不自动刷新

**解决方案**：

1. 检查 Vite 配置
   ```typescript
   // vite.config.ts
   export default defineConfig({
     server: {
       watch: {
         usePolling: true  // 某些系统需要轮询
       }
     }
   })
   ```

2. 清除缓存重启
   ```bash
   rm -rf node_modules/.vite
   pnpm dev
   ```

### API 请求跨域

**问题**：`CORS error`

**解决方案**：

1. 后端配置 CORS
   ```go
   // server/http.go
   import "github.com/go-kratos/kratos/v2/middleware/cors"
   
   httpSrv := http.NewServer(
       http.Address(":8000"),
       http.Middleware(
           cors.Server(cors.WithAllowedOrigins("*")),
       ),
   )
   ```

2. 或前端配置代理
   ```typescript
   // vite.config.ts
   export default defineConfig({
     server: {
       proxy: {
         '/v1': {
           target: 'http://localhost:8000',
           changeOrigin: true
         }
       }
     }
   })
   ```

### TypeScript 类型错误

**问题**：`Property 'xxx' does not exist on type 'YYY'`

**解决方案**：

1. 检查类型定义
   ```typescript
   interface Account {
     id: string
     username: string
     realName?: string  // 可选字段
   }
   ```

2. 使用类型断言（谨慎使用）
   ```typescript
   const account = response.data as Account
   ```

3. 重新生成类型
   ```bash
   pnpm type-check
   ```

## 部署问题

### Docker 构建失败

**问题**：`COPY failed: file not found`

**解决方案**：

1. 检查 `.dockerignore` 文件
   ```
   # 不要忽略必要文件
   !bin/
   !configs/
   ```

2. 检查构建上下文
   ```bash
   docker build -t app -f Dockerfile .
   ```

3. 使用多阶段构建
   ```dockerfile
   FROM golang:1.25 AS builder
   WORKDIR /app
   COPY . .
   RUN go build -o /app/bin/app ./cmd/app

   FROM alpine:latest
   COPY --from=builder /app/bin/app /app/
   COPY --from=builder /app/configs /app/configs
   CMD ["/app/app", "-conf", "/app/configs"]
   ```

### 容器启动后立即退出

**问题**：容器启动后状态为 Exited

**解决方案**：

1. 查看容器日志
   ```bash
   docker logs <container_id>
   ```

2. 检查配置文件路径
   ```yaml
   # docker-compose.yaml
   volumes:
     - ./configs:/app/configs
   command: ["./app", "-conf", "/app/configs"]
   ```

3. 检查依赖服务
   ```bash
   docker-compose ps
   docker-compose logs postgres
   ```

### 数据库迁移失败

**问题**：`relation "xxx" already exists`

**解决方案**：

1. 检查迁移状态
   ```bash
   # 如果使用 ENT 自动迁移
   # 删除数据库重新创建
   docker-compose down -v
   docker-compose up -d
   ```

2. 手动修复
   ```sql
   -- 删除冲突表
   DROP TABLE IF EXISTS accounts CASCADE;
   ```

## 其他问题

### Git 提交被拒绝

**问题**：`pre-commit hook failed`

**解决方案**：

1. 检查代码格式
   ```bash
   pnpm lint
   go fmt ./...
   ```

2. 检查测试
   ```bash
   go test ./...
   ```

3. 跳过 hooks（不推荐）
   ```bash
   git commit --no-verify
   ```

### 依赖下载失败

**问题**：`timeout` 或 `connection refused`

**解决方案**：

1. Go 依赖
   ```bash
   # 设置代理
   go env -w GOPROXY=https://goproxy.cn,direct
   ```

2. NPM 依赖
   ```bash
   # 设置镜像
   pnpm config set registry https://registry.npmmirror.com
   ```

## 获取帮助

如果以上方案无法解决问题：

1. 查看 [GitHub Issues](https://github.com/aqcool/cool-platform/issues)
2. 提交新 Issue（附上错误日志和环境信息）
3. 联系维护团队
---

**更新时间**: 2026-05-17 03:18:00
