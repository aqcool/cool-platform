# 系统架构演进规划

> **文档类型**: 架构决策与演进路线  
> **适用范围**: Cool-Platform 整体架构设计  
> **最后更新**: 2026-04-10  
> **状态**: 提议

---

## 一、当前架构现状分析

### 1.1 现有架构概览

Cool-Platform 已具备**企业级微服务架构**的基础能力:

```
┌─────────────────────────────────────────────────────────────┐
│                        前端层 (Web)                          │
│              Vue 3 + Vite + TypeScript                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Nginx 反向代理                            │
└─────────────────────────────────────────────────────────────┘
                              │
          ┌───────────────────┼───────────────────┐
          ▼                   ▼                   ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   Core Service  │  │ Storage Service │  │ Message Service │
│   (HTTP/gRPC)   │  │  (HTTP/gRPC)    │  │   (gRPC)        │
│                 │  │                 │  │                 │
│ • 用户管理       │  │ • 文件上传下载   │  │ • 站内信        │
│ • 角色权限       │  │ • 目录管理       │  │ • 邮件/短信     │
│ • 组织架构       │  │ • 处理任务       │  │ • 即时通讯      │
│ • 租户管理       │  │                 │  │ • 消息模板      │
│ • 认证授权       │  │                 │  │                 │
└────────┬────────┘  └────────┬────────┘  └────────┬────────┘
         │                    │                    │
         └────────────────────┼────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────┐
│              PostgreSQL | Redis | OpenFGA | MinIO            │
└─────────────────────────────────────────────────────────────┘
```

### 1.2 技术栈成熟度

| 组件 | 技术 | 成熟度 | 说明 |
|------|------|--------|------|
| 微服务框架 | Kratos v2.8.0 | ✅ 生产就绪 | gRPC + HTTP 双协议支持 |
| ORM | ENT v0.14.5 | ✅ 生产就绪 | 类型安全、代码生成 |
| 依赖注入 | Google Wire v0.6.0 | ✅ 生产就绪 | 编译期 DI |
| 数据库 | PostgreSQL | ✅ 生产就绪 | 主数据库 |
| 缓存 | Redis | ✅ 生产就绪 | 缓存 + 会话 + 消息队列 |
| 权限引擎 | OpenFGA | ✅ 生产就绪 | 细粒度权限控制 |
| 对象存储 | MinIO/RustFS | ✅ 生产就绪 | 文件存储 |
| 服务发现 | etcd | ✅ 生产就绪 | 服务注册与发现 |
| 异步任务 | Asynq | ✅ 生产就绪 | Redis  기반任务队列 |
| 实时通信 | Centrifugo | ✅ 生产就绪 | WebSocket 推送 |

### 1.3 架构优势

1. **Clean Architecture 分层清晰**: Service → Biz → Data 职责明确
2. **多租户架构完善**: Shared + Dedicated 混合模式,支持不同规模客户
3. **权限系统成熟**: OpenFGA 提供细粒度访问控制
4. **API 设计标准化**: 遵循 Google AIP 规范
5. **文档体系完善**: 完整的开发指南、API 文档、架构文档

### 1.4 当前架构风险与挑战

| 风险项 | 影响 | 优先级 |
|--------|------|--------|
| 服务间同步调用链路过长 | 延迟累积、级联故障 | 🔴 高 |
| 缺少事件驱动机制 | 服务耦合度高、扩展困难 | 🔴 高 |
| 缺少分布式事务管理 | 数据一致性风险 | 🟡 中 |
| 缺少 API 网关统一治理 | 限流、熔断、认证分散 | 🟡 中 |
| 可观测性不完善 | 故障排查困难 | 🟡 中 |
| 缺少服务网格 | 流量管理复杂 | 🟢 低 |

---

## 二、架构演进路线

### 2.1 演进原则

```
┌─────────────────────────────────────────────────────────────┐
│                    架构演进核心原则                           │
│                                                             │
│  1. 渐进式演进,非颠覆式重写                                    │
│  2. 领域驱动设计,明确限界上下文                                 │
│  3. 事件驱动优先,降低服务耦合                                  │
│  4. 可观测性内置,非事后补充                                    │
│  5. 安全左移,默认安全设计                                      │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 三阶段演进路线

```
Phase 1 (1-3月)          Phase 2 (3-6月)          Phase 3 (6-12月)
─────────────────        ─────────────────        ─────────────────
✅ 现有基础               🔄 服务治理增强            🚀 云原生进阶
• 微服务拆分              • 事件驱动架构            • 服务网格 (Istio)
• Clean Architecture     • API 网关                • 混沌工程
• 多租户架构              • 分布式事务              • 多区域部署
• 权限系统                • 可观测性完善            • 自动扩缩容
```

---

## 三、Phase 1: 领域建模与限界上下文 (1-3月)

### 3.1 领域驱动设计 - 限界上下文映射

```
┌──────────────────────────────────────────────────────────────────────┐
│                        限界上下文映射图                               │
│                                                                      │
│  ┌─────────────────┐         ┌─────────────────┐                    │
│  │   身份上下文     │◄───────►│   权限上下文      │                    │
│  │  (Identity)     │  gRPC   │  (Authorization) │                    │
│  └────────┬────────┘         └────────┬────────┘                    │
│           │                           │                              │
│           ▼                           ▼                              │
│  ┌─────────────────┐         ┌─────────────────┐                    │
│  │   租户上下文     │         │   组织上下文      │                    │
│  │  (Tenant)       │         │ (Organization)   │                    │
│  └────────┬────────┘         └─────────────────┘                    │
│           │                                                          │
│           ▼                                                          │
│  ┌─────────────────┐         ┌─────────────────┐                    │
│  │   存储上下文     │◄───────►│   消息上下文      │                    │
│  │  (Storage)      │  Event  │  (Messaging)     │                    │
│  └─────────────────┘         └─────────────────┘                    │
│                                                                      │
│  ┌─────────────────┐                                                 │
│  │   AI 上下文      │ (MindCore - 开发中)                             │
│  │  (AI/ML)        │                                                 │
│  └─────────────────┘                                                 │
└──────────────────────────────────────────────────────────────────────┘

上下文关系说明:
- 身份上下文 ← 遵从者 → 权限上下文 (ACL)
- 租户上下文 ← 上游 → 所有其他上下文 (共享内核)
- 存储上下文 ← 事件驱动 → 消息上下文 (Event)
```

### 3.2 核心领域模型

#### 3.2.1 身份上下文 (Identity Context)

**聚合根**: Account  
**领域事件**:
- `AccountCreated` - 账号创建
- `AccountUpdated` - 账号更新
- `AccountDisabled` - 账号禁用
- `PasswordChanged` - 密码修改
- `LoginSucceeded` / `LoginFailed` - 登录事件

**不变量**:
- 用户名在租户内唯一
- 邮箱/手机号全局唯一
- 密码必须符合安全策略

#### 3.2.2 权限上下文 (Authorization Context)

**聚合根**: Role, Permission  
**领域事件**:
- `RoleCreated` / `RoleUpdated` / `RoleDeleted`
- `PermissionAssigned` / `PermissionRevoked`
- `PolicyUpdated` (OpenFGA 策略变更)

**不变量**:
- 角色在租户内唯一
- 权限变更必须记录审计日志

#### 3.2.3 存储上下文 (Storage Context)

**聚合根**: File, Directory  
**领域事件**:
- `FileUploaded` - 文件上传完成
- `FileDeleted` - 文件删除
- `DirectoryCreated` / `DirectoryMoved`
- `FileProcessingCompleted` - 文件处理完成

**不变量**:
- 文件名在目录内唯一
- 目录路径在租户内唯一
- 文件大小不超过租户配额

### 3.3 上下文映射模式

| 上下文对 | 关系模式 | 实现方式 |
|---------|---------|---------|
| Identity → Authorization | 遵从者 (Conformist) | gRPC 同步调用 |
| Tenant → All | 共享内核 (Shared Kernel) | 租户中间件 + Context |
| Storage → Messaging | 发布/订阅 (Pub/Sub) | Redis Stream / Kafka |
| All → Tenant | 防腐层 (ACL) | TenantInterceptor |

---

## 四、Phase 2: 事件驱动架构 (3-6月)

### 4.1 事件总线设计

```
┌─────────────────────────────────────────────────────────────┐
│                      事件总线架构                             │
│                                                             │
│  Producer              Event Bus              Consumer      │
│  ┌─────────┐          ┌─────────┐          ┌─────────┐     │
│  │ Core    │──Event──►│ Redis   │──Event──►│ Message │     │
│  │ Service │          │ Stream  │          │ Service │     │
│  └─────────┘          └─────────┘          └─────────┘     │
│       │                    │                    │           │
│       │                    │                    ▼           │
│       │                    │              ┌─────────┐       │
│       │                    │              │ Email   │       │
│       │                    │              │ SMS     │       │
│       ▼                    ▼              └─────────┘       │
│  ┌─────────┐          ┌─────────┐                           │
│  │Storage  │──Event──►│ Kafka   │                           │
│  │ Service │          │(未来)   │                           │
│  └─────────┘          └─────────┘                           │
└─────────────────────────────────────────────────────────────┘
```

### 4.2 事件定义规范

```protobuf
// events/v1/identity_events.proto
message AccountCreatedEvent {
  string event_id = 1;
  string aggregate_id = 2;
  int64 tenant_id = 3;
  int64 timestamp = 4;
  AccountCreatedData data = 5;
}

message AccountCreatedData {
  string username = 1;
  string email = 2;
  string phone = 3;
  int64 created_by = 4;
}
```

### 4.3 事件处理模式

| 模式 | 场景 | 实现 |
|------|------|------|
| 事件通知 | 账号创建后发送欢迎邮件 | 异步处理,不保证顺序 |
| 事件溯源 | 权限变更审计 | 事件存储 + 状态重建 |
| CQRS | 复杂查询场景 | 读写分离,物化视图 |

### 4.4 事件可靠性保证

```go
// 事件发布 - Outbox 模式
func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*Account, error) {
    return uc.data.WithTransaction(ctx, func(tx *data.Transaction) (*Account, error) {
        // 1. 创建账号
        account, err := uc.accountRepo.Create(ctx, req, tx)
        if err != nil {
            return nil, err
        }
        
        // 2. 写入 Outbox 表 (同一事务)
        event := &OutboxEvent{
            AggregateType: "Account",
            AggregateID:   account.ID,
            EventType:     "AccountCreated",
            Payload:       marshalEvent(account),
            Status:        "pending",
        }
        uc.outboxRepo.Create(ctx, event, tx)
        
        return account, nil
    })
}

// Outbox 事件投递 - Asynq 定时任务
func (h *OutboxHandler) ProcessOutbox(ctx context.Context) error {
    events, err := h.outboxRepo.GetPending(ctx, 100)
    for _, event := range events {
        if err := h.eventBus.Publish(ctx, event); err != nil {
            h.outboxRepo.MarkFailed(ctx, event.ID, err)
            continue
        }
        h.outboxRepo.MarkDelivered(ctx, event.ID)
    }
    return nil
}
```

---

## 五、Phase 2: API 网关与服务治理 (3-6月)

### 5.1 API 网关架构

```
┌─────────────────────────────────────────────────────────────┐
│                      API 网关架构                            │
│                                                             │
│  Client ──► ┌──────────────────────────────────────┐        │
│             │         API Gateway (Kratos)          │        │
│             │                                       │        │
│             │  ┌─────────┐  ┌─────────┐            │        │
│             │  │ 认证    │  │ 限流    │            │        │
│             │  │ Auth    │  │ Rate    │            │        │
│             │  │ JWT     │  │ Limit   │            │        │
│             │  └─────────┘  └─────────┘            │        │
│             │  ┌─────────┐  ┌─────────┐            │        │
│             │  │ 租户    │  │ 日志    │            │        │
│             │  │ Tenant  │  │ Logging │            │        │
│             │  └─────────┘  └─────────┘            │        │
│             └───────────┬───────────────────────────┘        │
│                         │                                     │
│              ┌──────────┼──────────┐                         │
│              ▼          ▼          ▼                         │
│         ┌────────┐ ┌────────┐ ┌────────┐                    │
│         │ Core   │ │Storage │ │Message │                    │
│         │ :8000  │ │ :8001  │ │ :8002  │                    │
│         └────────┘ └────────┘ └────────┘                    │
└─────────────────────────────────────────────────────────────┘
```

### 5.2 网关中间件链

```go
// 中间件执行顺序
func (g *Gateway) buildMiddlewareChain() []middleware.Middleware {
    return []middleware.Middleware{
        Recovery(),           // 1. 异常恢复
        Logging(),            // 2. 请求日志
        Metrics(),            // 3. 指标采集
        CORS(),               // 4. 跨域处理
        RateLimiter(),        // 5. 限流
        JWTAuth(),            // 6. JWT 认证
        TenantResolver(),     // 7. 租户识别
        PermissionChecker(),  // 8. 权限校验
        RequestValidator(),   // 9. 请求验证
    }
}
```

### 5.3 服务治理策略

| 治理项 | 策略 | 实现 |
|--------|------|------|
| 服务发现 | etcd 注册中心 | Kratos 内置 |
| 负载均衡 | 轮询 + 权重 | gRPC Balancer |
| 熔断降级 | 失败率 > 50% 触发 | Kratos Aegis |
| 重试策略 | 最多 3 次,指数退避 | gRPC Retry |
| 超时控制 | 默认 5s,可配置 | Context Timeout |
| 限流 | 令牌桶算法 | Redis + Lua |

---

## 六、Phase 2: 分布式事务 (3-6月)

### 6.1 事务场景识别

| 场景 | 涉及服务 | 一致性要求 | 方案 |
|------|---------|-----------|------|
| 创建租户 + 初始化数据 | Core | 强一致 | 本地事务 |
| 删除账号 + 清理文件 | Core → Storage | 最终一致 | Saga + Outbox |
| 文件上传 + 发送通知 | Storage → Message | 最终一致 | 事件驱动 |
| 权限变更 + 审计日志 | Core → OpenFGA | 最终一致 | Outbox |

### 6.2 Saga 编排模式

```go
// Saga 编排器
type FileDeletionSaga struct {
    storageClient  StorageClient
    messageClient  MessageClient
    compensations  []Compensation
}

func (s *FileDeletionSaga) Execute(ctx context.Context, fileID string) error {
    // Step 1: 删除文件
    if err := s.storageClient.DeleteFile(ctx, fileID); err != nil {
        return err
    }
    s.compensations = append(s.compensations, func() {
        s.storageClient.RestoreFile(ctx, fileID)
    })
    
    // Step 2: 发送删除通知
    if err := s.messageClient.SendNotification(ctx, Notification{
        Type:    "FileDeleted",
        FileID:  fileID,
    }); err != nil {
        // 执行补偿
        for i := len(s.compensations) - 1; i >= 0; i-- {
            s.compensations[i]()
        }
        return err
    }
    
    return nil
}
```

---

## 七、Phase 2: 可观测性完善 (3-6月)

### 7.1 三大支柱

```
┌─────────────────────────────────────────────────────────────┐
│                    可观测性架构                              │
│                                                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                  │
│  │ Metrics  │  │ Tracing  │  │ Logging  │                  │
│  │          │  │          │  │          │                  │
│  │Prometheus│  │OpenTelem │  │  Loki    │                  │
│  │          │  │          │  │          │                  │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                  │
│       │             │             │                         │
│       └─────────────┼─────────────┘                         │
│                     ▼                                       │
│            ┌─────────────────┐                              │
│            │    Grafana      │                              │
│            │  Dashboard      │                              │
│            └─────────────────┘                              │
└─────────────────────────────────────────────────────────────┘
```

### 7.2 指标体系

| 指标类型 | 指标名称 | 说明 |
|---------|---------|------|
| RED 方法 | `grpc_requests_total` | 请求速率 |
| RED 方法 | `grpc_request_duration_seconds` | 请求延迟 |
| RED 方法 | `grpc_requests_errors_total` | 错误率 |
| 业务指标 | `accounts_created_total` | 账号创建数 |
| 业务指标 | `files_uploaded_bytes_total` | 文件上传量 |
| 业务指标 | `tenant_active_users` | 租户活跃用户 |

### 7.3 链路追踪

```go
// OpenTelemetry 初始化
func InitTracer(serviceName string) (*sdktrace.TracerProvider, error) {
    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint("jaeger:4317"),
        otlptracegrpc.WithInsecure(),
    )
    
    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String(serviceName),
        )),
        sdktrace.WithSampler(sdktrace.ParentBased(
            sdktrace.TraceIDRatioBased(0.1), // 10% 采样
        )),
    )
    
    otel.SetTracerProvider(tp)
    return tp, nil
}
```

### 7.4 日志规范

```go
// 结构化日志
log.WithContext(ctx).Infof(
    "account.login",
    log.KV{"tenant_id": tenantID},
    log.KV{"account_id": accountID},
    log.KV{"ip": clientIP},
    log.KV{"result": "success"},
)
```

---

## 八、Phase 3: 云原生进阶 (6-12月)

### 8.1 服务网格 (Istio)

```
┌─────────────────────────────────────────────────────────────┐
│                    Istio 服务网格                            │
│                                                             │
│  ┌───────────────────────────────────────────────┐          │
│  │              Control Plane                     │          │
│  │              (Istiod)                          │          │
│  └───────────────────┬───────────────────────────┘          │
│                      │                                       │
│  ┌───────────────────┼───────────────────────────┐          │
│  │              Data Plane                        │          │
│  │                                               │          │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐       │          │
│  │  │ Envoy   │  │ Envoy   │  │ Envoy   │       │          │
│  │  │ Sidecar │  │ Sidecar │  │ Sidecar │       │          │
│  │  └────┬────┘  └────┬────┘  └────┬────┘       │          │
│  │       │            │            │             │          │
│  │  ┌────┴────┐  ┌───┴────┐  ┌───┴────┐        │          │
│  │  │ Core    │  │Storage │  │Message │        │          │
│  │  │ Service │  │Service │  │Service │        │          │
│  │  └─────────┘  └────────┘  └────────┘        │          │
│  └───────────────────────────────────────────────┘          │
│                                                             │
│  能力: 流量管理 | 安全 (mTLS) | 可观测性 | 策略执行            │
└─────────────────────────────────────────────────────────────┘
```

### 8.2 自动扩缩容 (HPA)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: core-service-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: core-service
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Pods
    pods:
      metric:
        name: http_requests_per_second
      target:
        type: AverageValue
        averageValue: "1000"
```

### 8.3 混沌工程

| 实验类型 | 工具 | 目标 |
|---------|------|------|
| Pod 故障注入 | Chaos Mesh | 验证服务自愈 |
| 网络延迟注入 | Chaos Mesh | 验证超时/重试 |
| 数据库故障 | Litmus | 验证故障转移 |
| 依赖服务降级 | 自定义 | 验证降级策略 |

---

## 九、架构决策记录 (ADR)

### ADR-001: 采用事件驱动架构降低服务耦合

**状态**: 提议

**上下文**: 
当前服务间通过 gRPC 同步调用,导致:
- 调用链路过长,延迟累积
- 级联故障风险
- 服务部署强耦合

**决策**:
引入事件驱动架构,使用 Redis Stream 作为事件总线,Outbox 模式保证事件可靠性。

**后果**:
- ✅ 服务解耦,独立部署
- ✅ 异步处理,提升响应速度
- ❌ 最终一致性,调试复杂
- ❌ 需要监控事件投递

---

### ADR-002: 采用 API 网关统一治理

**状态**: 提议

**上下文**:
当前各服务独立实现认证、限流、日志等横切关注点,导致:
- 代码重复
- 策略不一致
- 运维复杂

**决策**:
基于 Kratos 构建 API 网关,统一处理认证、限流、租户识别等。

**后果**:
- ✅ 横切关注点集中管理
- ✅ 策略一致性
- ❌ 网关成为单点 (需高可用部署)
- ❌ 增加一跳延迟

---

### ADR-003: 采用 Outbox 模式保证事件可靠性

**状态**: 提议

**上下文**:
事件发布与数据库更新不在同一事务,可能导致:
- 数据已提交,事件未发布
- 事件已发布,数据回滚

**决策**:
采用 Outbox 模式,事件与业务数据在同一事务写入,由后台任务异步投递。

**后果**:
- ✅ 事件可靠性保证
- ✅ 不依赖分布式事务
- ❌ 需要 Outbox 表维护
- ❌ 事件投递延迟增加

---

## 十、技术债务与改进建议

### 10.1 当前技术债务

| 债务项 | 影响 | 优先级 | 改进方案 |
|--------|------|--------|---------|
| 递归删除性能问题 | 大目录删除慢 | 🔴 高 | 改为异步任务 |
| 缺少批量操作 | 用户体验差 | 🟡 中 | 添加批量 API |
| 分页使用 offset | 深分页慢 | 🟡 中 | 改为游标分页 |
| 错误码不统一 | 前端处理复杂 | 🟡 中 | 统一错误码规范 |

### 10.2 代码质量改进

| 改进项 | 说明 | 工具 |
|--------|------|------|
| 单元测试覆盖率 | 目标 > 80% | go test + cover |
| 集成测试 | 服务间调用测试 | testcontainers |
| 代码静态分析 | 代码质量检查 | golangci-lint |
| 依赖安全扫描 | 漏洞检测 | govulncheck |

---

## 十一、团队与组织建议

### 11.1 团队结构

```
┌─────────────────────────────────────────────────────────────┐
│                    团队组织结构                              │
│                                                             │
│  ┌─────────────────────────────────────────────┐            │
│  │           Platform Team (平台团队)           │            │
│  │  职责: 基础设施、CI/CD、可观测性              │            │
│  └─────────────────────────────────────────────┘            │
│                                                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                  │
│  │ Identity │  │ Storage  │  │ Messaging│                  │
│  │ Team     │  │ Team     │  │ Team     │                  │
│  │          │  │          │  │          │                  │
│  │ 2-3人    │  │ 2-3人    │  │ 2-3人    │                  │
│  └──────────┘  └──────────┘  └──────────┘                  │
│                                                             │
│  每个团队负责: 开发 + 测试 + 运维 (You Build It, You Run It) │
└─────────────────────────────────────────────────────────────┘
```

### 11.2 开发流程

```
需求 → 设计评审 → 架构评审 → 开发 → 测试 → 代码审查 → 部署
  │                                              │
  └──────────── 文档更新 ←────────────────────────┘
```

---

## 十二、风险与缓解策略

| 风险 | 影响 | 概率 | 缓解策略 |
|------|------|------|---------|
| 事件丢失 | 数据不一致 | 中 | Outbox + 重试 + 监控 |
| 网关单点 | 全服务不可用 | 低 | 多副本 + 健康检查 |
| 数据库连接池耗尽 | 服务不可用 | 中 | 连接池监控 + 限流 |
| 缓存穿透 | 数据库压力大 | 中 | 布隆过滤器 + 空值缓存 |
| 分布式锁死锁 | 服务阻塞 | 低 | 锁超时 + 监控 |

---

## 十三、总结与下一步行动

### 13.1 架构演进总结

```
当前状态                    目标状态
─────────                  ─────────
• 微服务基础                • 事件驱动
• Clean Architecture       • API 网关
• 多租户架构                • 可观测性完善
• 权限系统                  • 服务网格
                            • 混沌工程
```

### 13.2 立即行动项

- [ ] **Week 1-2**: 完成领域事件定义,识别核心聚合
- [ ] **Week 3-4**: 实现 Outbox 模式,引入事件总线
- [ ] **Month 2**: 设计 API 网关架构,实现核心中间件
- [ ] **Month 3**: 完善可观测性,接入 Prometheus + Grafana
- [ ] **Month 4-6**: 逐步迁移服务间调用为事件驱动

### 13.3 成功指标

| 指标 | 当前 | 目标 | 测量方式 |
|------|------|------|---------|
| 服务可用性 | 99% | 99.9% | Prometheus SLI |
| P99 延迟 | 500ms | 200ms | Jaeger Tracing |
| 部署频率 | 每周 | 每天 | CI/CD 统计 |
| 故障恢复时间 | 30min | 5min | 事故报告 |

---

## 附录

### A. 参考资料

- [Kratos 微服务框架](https://go-kratos.dev/)
- [Google API 改进提案 (AIP)](https://google.aip.dev/)
- [OpenFGA 文档](https://openfga.dev/)
- [ENT ORM](https://entgo.io/)
- [事件驱动架构模式](https://www.enterpriseintegrationpatterns.com/)

### B. 术语表

| 术语 | 说明 |
|------|------|
| 限界上下文 (Bounded Context) | DDD 中明确的领域边界 |
| 聚合根 (Aggregate Root) | 聚合的唯一访问点 |
| Outbox 模式 | 保证事件可靠性的模式 |
| Saga 模式 | 分布式事务编排模式 |
| CQRS | 命令查询职责分离 |
| 服务网格 (Service Mesh) | 基础设施层,处理服务间通信 |

---

**文档维护**: 本文档应随架构演进而持续更新,每次重大架构变更后更新对应章节。

**审查周期**: 每季度审查一次架构决策,确保与业务目标一致。

---

**更新时间**: 2026-05-17 03:18:00
