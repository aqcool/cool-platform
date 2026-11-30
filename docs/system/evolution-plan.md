# 系统架构演进规划

本文档基于 Cool-Platform 当前真实代码状态，总结已落地的架构能力、现存边界与后续演进方向。

## 一、当前阶段总结

Cool-Platform 已完成核心微服务化与安全基座建设，形成 5 服务协同体系：

| 领域 | 当前落地状态 |
|------|--------------|
| **服务拆分** | 已落地 **Gateway**（统一入口）、**Core**（身份/权限/租户/组织/配置）、**Storage**（S3 对象存储与目录）、**Message**（IM/通知/邮件/短信，内嵌 Socket.IO `8600`）、**MindCore**（AI Agent / Workflow / Knowledge / Plugin） |
| **认证与信任边界** | Gateway 统一执行边缘 JWT（JWKS + Redis 吊销）与 API Key 校验；Gateway → 微服务及服务间调用统一使用短生命周期内部 JWT（`X-Internal-Token`，HS256，60s），下游 `TrustedIdentityMiddleware` 明确拒绝明文 `X-User-*` 头 |
| **权限与多租户** | 统一 `pkg/authz` `EndpointPolicy` 与本地 Casbin Runtime（Redis Watcher 同步），全服务默认 **Fail-Closed**；单账号单租户 + 平台超管通过 `POST /v1/auth/switch-tenant` 换发令牌切换租户；平台级权限与租户级权限严格隔离 |
| **数据与基础设施** | 业务服务当前默认共用 PostgreSQL `cool-platform` 库（各服务独立维护 ENT Schema）；配套 Redis、RustFS/MinIO、etcd、Hatchet（持久化异步任务）、Qdrant（向量检索）、Neo4j（知识图谱） |
| **可观测性** | 已集成 OpenTelemetry（OTLP Trace/Metric）、Loki（结构化日志与审计检索）、Tempo（分布式追踪）及 Docker 完整编排 |

## 二、当前边界与待补齐缺口

1. **业务服务共用数据库**：Core、Storage、Message、MindCore 目前默认共用 `cool-platform` 数据库，虽然各服务独立维护表与 Schema，但物理资源与故障域尚未隔离。
2. **服务间解耦不足**：部分跨服务联动仍依赖同步 HTTP/gRPC 调用，缺少统一的领域事件发布与可靠投递（Outbox）机制。
3. **部分认证与消息闭环待补齐**：WebAuthN / Passkey、自助注册与找回密码已从主干剥离至规划（详见 [Core 服务待办](../module/core/todo.md)）；Message 服务需补齐云厂商原生 HTTP 签名 Email/SMS 通道（详见 [Message 服务待办](../module/message/todo.md)）。
4. **MindCore 生产化打磨**：Agent、Workflow、多模态知识库（Qdrant + Neo4j）及插件生态仍在持续迭代，需进一步完善长时任务恢复、配额计量与多租户隔离测试。
5. **弹性治理能力**：Gateway 已覆盖路由、边缘认证与 API Key 限流，但服务级熔断、自适应限流与更细粒度的 SLO 告警仍有提升空间。

## 三、下一步演进路线

### 短期（当前迭代）

- **MindCore 核心能力稳定化**：补齐 Workflow 编排可靠性、知识库检索与图谱构建稳定性、插件凭据加密与 SSRF/离线模式治理。
- **消息投递与账号自助闭环**：在 Message 中实现云厂商原生 HTTP 签名邮件/短信通道及频控，随后按完整闭环恢复自助注册与找回密码能力。
- **配置与安全加固**：推进生产部署密钥检查（`INTERNAL_JWT_SECRET`、`MINDCORE_ENCRYPTION_SECRET_KEY` 等非默认值校验）与关键路径自动化回归。

### 中期（架构解耦与可运维性）

- **按服务拆分独立数据库**：利用现有各服务独立的 `data.database.source` 配置与 ENT Schema，平滑迁移为 `core` / `storage` / `message` / `mindcore` 独立数据库，消除跨服务库级耦合。
- **轻量事件驱动与可靠投递**：基于现有 PostgreSQL + Hatchet / Redis 能力引入 Outbox 与标准领域事件，将审计、通知、索引同步等非核心链路异步化。
- **网关与可观测性增强**：完善全局/租户级限流熔断策略，建立基于 OTel + Loki + Tempo 的统一监控面板与关键错误率/延迟告警。

### 长期（规模化扩展）

- **多区域与弹性伸缩**：支持无状态微服务水平扩缩容（HPA）、只读副本分流及按需开启租户独立数据库路由。
- **无密码认证与企业身份集成**：按完整风控与设备管理闭环落地 WebAuthN / Passkey，扩展企业级 SAML / SCIM 同步能力。

## 相关文档

- [系统架构总览](./architecture.md)
- [技术栈](./tech-stack.md)
- [Core 服务待办](../module/core/todo.md)
- [Message 服务待办](../module/message/todo.md)

---

**更新时间**: 2026-11-27
