# Message 服务

消息服务，负责 IM 即时通讯、邮件发送、短信发送、系统通知。

## 架构

```
app/message/
├── cmd/message/            # 应用入口
├── configs/                 # 配置文件
└── internal/
    ├── service/             # HTTP/gRPC 处理
    ├── biz/                 # 业务逻辑
    │   ├── im.go           # IM 核心逻辑
    │   ├── im_enhancement.go # IM 增强（输入状态、已读回执）
    │   ├── im_events.go    # IM 事件发布（Centrifugo）
    │   ├── proxy.go        # Centrifugo Proxy 处理
    │   ├── email.go        # 邮件业务
    │   ├── sms.go          # 短信业务
    │   ├── notification.go # 通知业务
    │   ├── template.go     # 模板管理
    │   ├── verification.go # 验证码业务
    │   └── send_log.go     # 发送日志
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
    ├── task/                # 异步任务（Asynq）
    └── server/              # 服务器配置
```

## 业务逻辑

### IM 即时通讯

| 功能 | 说明 |
|------|------|
| 会话管理 | 单聊、群聊、广播 |
| 消息收发 | 文本、图片、文件、音频、视频、位置、系统消息 |
| 消息操作 | 撤回、编辑、固定 |
| 状态同步 | 已读回执、输入状态、在线状态 |

### 消息通道

| 通道 | 用途 |
|------|------|
| HTTP API | 历史消息查询、会话管理 |
| WebSocket (Centrifugo) | 实时消息收发 |

### 其他消息类型

| 类型 | 说明 |
|------|------|
| Email | 邮件发送（SMTP/SendGrid/阿里云） |
| SMS | 短信发送（阿里云/腾讯云/华为云） |
| Notification | 系统通知 |
| Template | 消息模板管理 |
| Verification | 验证码发送 |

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
| `/v1/im/conversation/list` | GET | 会话列表 |
| `/v1/im/conversation/create` | POST | 创建会话 |
| `/v1/im/history` | GET | 历史消息 |
| `/v1/im/generate-token` | GET | 获取 IM Token（WebSocket 认证） |
| `/v1/im/mark-read` | POST | 标记已读 |
| `/v1/im/recall` | POST | 撤回消息 |

### 通知 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/notification/list` | GET | 通知列表 |
| `/v1/notification/read` | POST | 标记已读 |

## WebSocket 频道

| 频道 | 说明 |
|------|------|
| `user:{userId}` | 用户频道（个人消息） |
| `conversation:{convId}` | 会话频道（会话消息） |

---

**更新时间**: 2026-05-17 03:18:00