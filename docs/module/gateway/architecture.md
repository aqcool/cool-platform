# Gateway 网关

API 网关服务，负责路由、认证、限流、反向代理。

## 架构

```
app/gateway/
├── cmd/gateway/            # 应用入口
├── configs/                 # 配置文件
├── client/                  # 服务客户端
├── discovery/               # 服务发现
├── middleware/              # 中间件
│   ├── auth.go             # 认证中间件
│   ├── cors.go             # CORS 中间件
│   ├── ratelimit.go        # 限流中间件
│   ├── tenant.go           # 租户中间件
│   └── ...
├── proxy/                   # 代理转发
├── router/                  # 路由配置
└── server/                  # 服务器配置
```

## 业务逻辑

### 核心功能

| 功能 | 说明 |
|------|------|
| 路由转发 | 按路径前缀转发到对应微服务 |
| 认证 | JWT Token 校验 |
| 限流 | 请求频率限制 |
| CORS | 跨域请求处理 |
| 租户识别 | 从 JWT/Header/域名提取租户信息 |

### 路由规则

开发环境通过路径前缀路由到各服务：

| 前缀 | 目标服务 |
|------|----------|
| `/core/` | Core Service |
| `/storage/` | Storage Service |
| `/message/` | Message Service |
| `/mindcore/` | MindCore Service |

Gateway 会 rewrite 去掉前缀后转发。

---

**更新时间**: 2026-05-17 03:18:00