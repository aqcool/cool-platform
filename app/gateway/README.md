# Gateway

Cool-Platform API 网关服务，基于 Kratos 框架构建的高性能反向代理网关。

## 概述

Gateway 是 Cool-Platform 的统一入口，负责请求路由、负载均衡、认证授权、流量控制等核心功能。

### 核心特性

- **智能路由**：支持路径匹配、前缀匹配、正则匹配等多种路由策略
- **协议转换**：HTTP → HTTP、HTTP → gRPC、gRPC → gRPC
- **认证边界**：全局验证 JWT/API Key，清除伪造身份头并传播可信身份
- **流量治理**：熔断、限流、重试、超时控制
- **可观测性**：日志、追踪、指标监控
- **动态配置**：路由、后端和 Proxy 中间件支持热更新；Auth/CORS 变更需重启

## 架构设计

### 请求处理流程

```
HTTP Request
    ↓
[CORS] → 预检与跨域响应头
    ↓
[全局认证] → 被动验证 Bearer/API Key，无凭据匿名放行
    ↓
[路由匹配] → 根据 Path 选择后端服务
    ↓
[中间件链] → 日志、追踪、重写等
    ↓
[负载均衡] → 选择健康的后端实例
    ↓
[反向代理] → 转发请求到后端服务
    ↓
HTTP Response
```

### 核心组件

- **Proxy**：反向代理核心，负责请求转发和响应处理
- **Router**：路由匹配引擎，支持多种匹配策略
- **Middleware**：Proxy RoundTripper 中间件链，处理日志、追踪和流量治理
- **Client**：后端服务客户端，支持服务发现和负载均衡
- **Discovery**：服务发现，支持 Consul、Etcd 等注册中心

## 配置说明

### 配置文件结构

配置文件位于 `configs/config.yaml`，主要包含以下部分：

```yaml
name: gateway  # 网关名称

# 启动级认证配置
auth:
  redis:           # Redis 配置（API Key Session、Token 黑名单和限流；启动硬依赖）
    addr: localhost:6379
  jwt:
    jwks_url: http://localhost:8300/.well-known/jwks.json
    issuer: kratos
    audience: kratos-api
    cache_ttl: 55m
    max_stale: 24h
    clock_skew: 30s

cors:
  allow_origins: ["*"]
  allow_methods: ["GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"]
  allow_headers: ["Origin", "Content-Length", "Content-Type", "Authorization", "X-API-Key", "X-API-Secret"]

# 端点配置
endpoints:
  - path: /core/v1/*    # 路径模式
    backend:
      - target: localhost:8300  # 后端服务地址
    middlewares: [...]   # 中间件配置

# Proxy 内全局中间件
middlewares:
  - name: logging
```

### 端点配置示例

```yaml
endpoints:
  # 公开与受保护由目标服务 Authz 决定
  - path: /.well-known/*
    backend:
      - target: localhost:8300
    middlewares: []

  - path: /mindcore/v1/*
    backend:
      - target: localhost:8400
    middlewares:
      - name: rewrite
        options:
          strip_prefix: "/mindcore"  # 去掉路径前缀
```

### 支持的中间件

| 中间件 | 功能 | 配置示例 |
|--------|------|----------|
| `logging` | 访问日志 | 自动记录请求响应 |
| `tracing` | 分布式追踪 | 集成 Jaeger/Zipkin |
| `circuitbreaker` | 熔断器 | 自动熔断故障服务 |
| `bbr` | 限流 | 基于滑动窗口的限流 |
| `rewrite` | URL 重写 | `strip_prefix`, `path_prefix` |

## 服务路由

当前 Gateway 代理以下后端服务：

| 路径前缀 | 后端服务 | 端口 | 说明 |
|---------|---------|------|------|
| `/.well-known/*` | Core | 8300 | Well-Known 端点 |
| `/oauth/*` | Core | 8300 | OAuth 协议端点 |
| `/core/v1/*` | Core | 8300 | 核心业务服务 |
| `/mindcore/v1/*` | MindCore | 8400 | AI 核心服务 |
| `/message/v1/*` | Message | 8500 | 消息服务 |
| `/storage/v1/*` | Storage | 8103 | 存储服务 |

## 快速开始

### 环境要求

- Go 1.21+
- Redis 6.0+
- Kratos v2.8.0+

### 本地开发

```bash
# 1. 启动依赖服务（Redis、PostgreSQL）
docker-compose up -d

# 2. 启动后端服务
# Core 服务
cd app/core && make run

# MindCore 服务
cd app/mindcore && make run

# 3. 启动 Gateway
cd app/gateway
go run cmd/gateway/main.go -conf configs/config.yaml

# 或使用 Makefile
make run
```

### 命令行参数

```bash
./bin/gateway [options]

Options:
  -addr string
        代理监听地址 (默认 ":8888")
  -conf string
        配置文件路径 (默认 "../../configs/config.yaml")
  -conf.priority string
        优先配置目录（用于金丝雀发布）
  -debug
        启用调试处理器
  -ctrl.name string
        控制网关名称
  -ctrl.service string
        控制服务地址
  -discovery.dsn string
        服务发现 DSN（如：consul://127.0.0.1:8500）
```

## 开发指南

### 目录结构

```
app/gateway/
├── cmd/
│   └── gateway/        # 入口程序
│       └── main.go
├── config/             # 配置加载
├── configs/            # 配置文件
│   └── config.yaml
├── middleware/         # 中间件实现
│   ├── authn/         # 全局 JWT/API Key 认证 Handler
│   ├── bbr/           # 限流
│   ├── circuitbreaker/ # 熔断器
│   ├── cors/          # 跨域
│   ├── logging/       # 日志
│   ├── rewrite/       # URL 重写
│   └── tracing/       # 追踪
├── proxy/             # 反向代理核心
├── client/            # 后端客户端
├── discovery/         # 服务发现
└── Makefile
```

### 添加新中间件

1. 在 `middleware/` 目录下创建新包：

```go
// middleware/custom/custom.go
package custom

import (
    "net/http"
    "github.com/aqcool/cool-platform/app/gateway/config"
    "github.com/aqcool/cool-platform/app/gateway/middleware"
)

func init() {
    middleware.Register("custom", New)
}

func New(cfg *config.Middleware) (middleware.Middleware, error) {
    return func(next http.RoundTripper) http.RoundTripper {
        return middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
            // 中间件逻辑
            return next.RoundTrip(req)
        })
    }, nil
}
```

2. 在 `cmd/gateway/main.go` 中导入：

```go
import _ "github.com/aqcool/cool-platform/app/gateway/middleware/custom"
```

3. 在配置文件中启用：

```yaml
middlewares:
  - name: custom
    options:
      key: value
```

### 添加新服务路由

在 `configs/config.yaml` 中添加端点配置：

```yaml
endpoints:
  - path: /newservice/v1/*
    backend:
      - target: localhost:9000
    middlewares:
      - name: rewrite
        options:
          strip_prefix: "/newservice"
```

## 认证授权

### JWT 认证流程

1. Gateway 先清除所有客户端传入的可信身份头
2. 携带 `X-API-Key` 时只接受 `X-API-Key + X-API-Secret`；否则只识别 Bearer
3. Bearer 使用 RS256/JWKS 验签，并在 Redis 检查 JTI 与用户级吊销
4. 验证成功后写入可信身份头并删除已消费凭据；无凭据匿名转发
5. Basic 和其他 Authorization 协议原样传给 OAuth 等协议端点

### 服务授权

公开路由、允许的主体类型、Scope 和 Casbin 权限均由各目标服务的 Authz 策略决定。Gateway 不根据 URL 推断接口是否公开。

### 租户隔离

已认证主体的租户标识由 Gateway 从凭据恢复：

```
X-Tenant-ID: <tenant_id>
```

## 运维指南

### 监控指标

Gateway 暴露以下 Prometheus 指标：

- `go_gateway_authentication_total`：按凭据方式、结果和失败原因分类的认证计数
- `gateway_requests_total`：请求总数
- `gateway_request_duration_seconds`：请求延迟
- `gateway_backend_requests_total`：后端请求数
- `gateway_circuit_breaker_state`：熔断器状态

### 日志

- 访问日志：记录所有请求的详细信息
- 错误日志：记录认证失败、路由错误等
- 结构化日志：JSON 格式，便于日志聚合

### 故障排查

**认证失败**：
```bash
# 检查 JWKS 端点是否可访问
curl http://localhost:8300/.well-known/jwks.json

# 检查 Redis 连接
redis-cli -h localhost -p 6379 ping
```

**路由错误**：
```bash
# 启用调试模式查看详细路由信息
./bin/gateway -debug -conf configs/config.yaml

# 访问调试端点
curl http://localhost:8888/debug/proxy
curl http://localhost:8888/debug/config
```

**熔断器触发**：
```bash
# 检查后端服务健康状态
curl http://localhost:8400/health

# 查看熔断器状态
curl http://localhost:8888/debug/circuitbreaker
```

### 性能调优

1. **连接池配置**：调整后端连接池大小
2. **超时设置**：合理设置连接超时和读写超时
3. **限流策略**：根据业务需求调整限流阈值
4. **缓存策略**：根据密钥轮换周期调整 JWKS TTL 与最大陈旧时间

## 技术栈

- **框架**：[Kratos v2.8.0](https://github.com/go-kratos/kratos)
- **认证**：JWT + JWKS / API Key + bcrypt
- **服务发现**：Consul / Etcd
- **缓存**：Redis
- **监控**：Prometheus + Grafana
- **追踪**：OpenTelemetry

## 相关文档

- [Kratos 官方文档](https://go-kratos.dev/)
- [Casbin 文档](https://casbin.org/)
- [JWT 最佳实践](https://auth0.com/blog/jwt-authentication-best-practices/)

## License

Copyright © 2025 Cool-Platform Team
