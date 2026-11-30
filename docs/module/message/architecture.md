# Message 服务

消息服务，负责 IM 即时通讯、邮件发送、短信发送、系统通知。

## 架构

```
app/message/
├── cmd/message/            # 应用入口
├── configs/                 # 配置文件
└── internal/
    ├── service/             # HTTP / Socket.IO 协议适配
    ├── biz/                 # 业务逻辑
    │   ├── im/              # 会话、消息、已读/在线状态及成员权限
    │   ├── delivery/        # 邮件、短信、通知、模板、验证码及发送任务契约
    │   ├── resource/        # 共享列表查询与可选字段转换
    │   └── biz.go           # 领域构造函数的 Wire ProviderSet
    ├── data/                # 数据访问 + ENT
    │   └── ent/schema/
    │       ├── im_conversation.go
    │       ├── im_message.go
    │       ├── im_participant.go
    │       ├── im_presence.go
    │       ├── im_file.go
    │       ├── notification.go
    │       ├── template.go
    │       ├── send_log.go
    │       └── verification_code.go
    ├── infra/socketio/      # 连接身份、到期清理与 Socket.IO 基础设施
    ├── server/hatchet.go    # Hatchet Worker、任务声明与投递
    └── server/              # 服务器配置
```

IM 与消息发送分别拥有仓储和用例，Service、Data、Socket.IO 与 Hatchet 适配器直接引用相应领域包。领域错误随业务归属放置；领域包不依赖根 `biz` 的注入组装。消息发送领域内部保留共享的 `TaskDispatcher` 和发送日志契约。

## 业务逻辑

### IM 即时通讯

| 功能 | 说明 |
|------|------|
| 会话管理 | 单聊、群聊、广播 |
| 消息收发 | 文本、图片、文件、音频、视频、位置、系统消息 |
| 消息操作 | 撤回、编辑、固定 |
| 状态同步 | 已读回执、输入状态、在线状态 |

### 消息通道与服务端口

| 通道 | 默认端口 | 用途 |
|------|----------|------|
| HTTP API | `8500` | 历史消息查询、会话管理、通知/模板/邮件/短信管理与短时 IM Token 签发 |
| Socket.IO（polling → WebSocket） | `8600` | 实时消息收发、在线与输入状态推送 |

HTTP 服务启动时在 `internal/server/http.go` 显式调用 `pkgEncoding.RegisterProtoJSONCodec()` 注册 ProtoJSON 编解码器，确保 Protobuf 枚举、时间戳与字段命名序列化行为一致。

Message 当前没有仓库内 gRPC 消费者，因此**不启动 gRPC Server**，也不监听 `9500` 端口。Notification、Template、Email、SMS 和 IM 对外统一走 HTTP（`8500`）与 Socket.IO（`8600`）；后续出现真实 RPC 调用链时再增加对应服务注册和端口配置。

### 其他消息类型与通道支持

| 类型 | 生产支持通道 | 说明 |
|------|--------------|------|
| Email | SMTP（默认）、SendGrid | 阿里云 DirectMail 因尚未实现请求签名，显式返回 `ErrAliyunProviderNotImplemented`，待实现计划见 [todo.md](./todo.md) |
| SMS | 阿里云官方 SDK（`dysmsapi-20170525/v3`）、华为云 | 阿里云仅支持模板短信（`SendTemplate`）；腾讯云 SMS 因尚未实现 TC3-HMAC-SHA256 签名，显式返回 `ErrTencentProviderNotImplemented`，待实现计划见 [todo.md](./todo.md) |
| Notification | 站内信 | 系统通知存储与已读管理 |
| Template | 消息模板 | 邮件/短信/通知模板管理 |
| Verification | 邮件 / 短信 | 验证码生成、发送与校验 |

邮件、短信、通知推送和定时清理统一由 Hatchet 执行。业务层仅依赖
`TaskDispatcher` 接口，不直接依赖 Hatchet SDK；Hatchet 禁用或不可用时，
发送类接口返回明确错误，不会返回假成功。

### 认证、授权与 IM 隔离机制

Message HTTP 从 Gateway 写入的可信身份恢复 `authn.Claims`。会话、消息、通知和在线状态等仅登录接口明确只允许用户主体；具有权限码的管理接口允许用户通过 Casbin，或允许 API Key/OAuth Client 使用匹配 Scope。Message 不继承 Core 的登录和 OIDC 公共路径。

IM 业务层与仓储层实施严格的**租户与会话成员隔离**：
- **会话与历史消息**：`GetConversation`、`GetHistory`、`MarkMessagesAsRead` 等接口均校验会话归属当前租户且当前用户为有效参与者（`MarkMessagesAsRead` 同时校验 `last_message_id` 归属目标会话与同租户）。
- **加入会话限制（`JoinConversation`）**：仅允许同租户用户加入正常状态（`status=1`）的群聊（`type=2`）或广播（`type=3`）会话，**禁止强行加入单聊/私密会话（`type=1`）或禁用/已删除会话**。
- **消息搜索隔离（`SearchMessages`）**：业务层校验指定 `conversation_id` 的同租户有效成员身份，仓储层强制限定仅检索当前租户下当前用户已参与会话的消息。
- **在线状态查询（`GetUserPresence`）**：仅允许查询本人或同租户用户的在线状态，跨租户查询直接拒绝。
- **短时 IM 连接令牌（`POST /v1/im/token` / `GenerateImToken`）**：基于内部 JWT 签发最长 5 分钟（且不超过原 Access Token 有效期）的短时连接令牌，仅允许已登录用户为本人签发，禁止代他人签发。

Socket.IO 使用同源 `/socket.io/`：浏览器先通过 polling 的 Authorization Header 提交现有 Access Token，Gateway 验证后写入可信身份头。Message 的 `infra/socketio` 在命名空间连接时要求完整用户 Claims、有效租户 ID 和未到期时间，不读取或验证原始 JWT，也不接受客户端 `auth` 数据代替可信 Header。

连接身份和有效期绑定初始 Engine.IO 请求。WebSocket 升级沿用该会话，即使后续 polling 或升级携带另一枚 Token，也不会切换或延长旧会话。到期时基础设施发送 `auth:expired` 并关闭连接；事件派发前也检查到期时间。`service/socketio_handler.go` 负责事件解析、ID 转换和带身份、租户及连接期限的 Context；会话成员检查与消息规则继续由 `biz/im` 执行。`server/socketio.go` 只创建端点并注册适配器。

前端复用 HTTP 的 Token 刷新锁，认证失效后创建新 Engine.IO 会话并通过既有 `onConnect` 恢复当前会话订阅。网络错误最多重试 10 次，主动退出、账号切换和销毁时清理连接与待执行重试。JWT 吊销由 Gateway 在后续 HTTP 请求/新握手时检查；已升级的连接目前没有吊销推送，到期强制关闭是其最晚有效边界。

部署时 Message 的 8600 端口只能由可信 Gateway 访问。多实例需保证同一 Engine.IO 会话的 polling 与升级请求落到同一实例；当前组装未注入分布式 Adapter，不代表已完成跨实例广播。

## 数据库设计

| 表名 | 说明 |
|------|------|
| `im_conversation` | 会话表 |
| `im_message` | 消息表 |
| `im_participant` | 参与者表 |
| `im_presence` | 在线状态表 |
| `im_file` | IM 文件表 |
| `notification` | 系统通���表 |
| `template` | 消息模板表 |
| `send_log` | 发送日志表 |
| `verification_code` | 验证码表 |

## API

### IM API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/conversation/list` | GET | 会话列表（含 `last_message_preview` 最近消息摘要） |
| `/v1/conversation/create` | POST | 创建会话 |
| `/v1/conversation/join` | POST | 加入会话（仅限同租户正常状态的群聊/广播） |
| `/v1/message/list` | GET | 历史消息 |
| `/v1/message/search` | GET | 搜索消息（租户 + 已参与会话隔离，`query` 可选，支持按 `message_type` 浏览图片/文件） |
| `/v1/conversation/mark-read` | POST | 标记已读 |
| `/v1/message/recall` | POST | 撤回消息 |
| `/v1/user/presence` | GET | 获取用户在线状态（同租户隔离） |
| `/v1/im/token` | POST | 生成短时 IM 连接令牌（仅限本人） |

### 通知 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/notification/list` | GET | 通知列表 |
| `/v1/notification/read` | POST | 标记已读 |

## WebSocket 频道

| 频道 | 说明 |
|------|------|
| `user:{userId}` | 用户频道（个人消息与 `notification:new` 站内通知实时推送） |
| `conversation:{convId}` | 会话频道（会话消息） |

---

**更新时间**: 2026-11-27
