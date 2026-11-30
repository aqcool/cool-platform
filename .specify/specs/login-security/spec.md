# 登录系统安全对比

## 架构对比

| 维度 | Cool-Platform | Zitadel |
|------|---------------|---------|
| 架构模式 | 传统 CRUD + Redis 缓存 | 事件溯源(CQRS) + Event Store |
| 状态管理 | Redis loginFlowState | Event Store WriteModel |
| 会话模型 | JWT Token (Access+Refresh) | Session + OIDC Session Token |
| 前端框架 | Vue 3 + Pinia + Alova | Next.js 15 + React + ConnectRPC |
| Token 存储 | localStorage | HttpOnly Cookie |
| API 协议 | REST (GET/POST) | gRPC Connect |

## 暴力破解防护对比

| 功能 | Cool-Platform | Zitadel |
|------|---------------|---------|
| 密码尝试次数限制 | ✅ 限流器(15次/15min) | ✅ MaxPasswordAttempts |
| 账户自动锁定 | ❌ 无 | ✅ 达到最大尝试后锁定 |
| 解锁机制 | ❌ 无 | ✅ 管理员手动解锁 |
| Tarpit 延迟 | ❌ 无 | ✅ 随失败次数递增延迟 |
| OTP 尝试限制 | ❌ 无 | ✅ MaxOTPAttempts + 锁定 |

## 验证码安全对比

| 功能 | Cool-Platform | Zitadel |
|------|---------------|---------|
| 发送频率限制 | ❌ 无 | ✅ OTP 生命周期管理 |
| 尝试次数限制 | ❌ 无 | ✅ MaxOTPAttempts |
| 验证码过期 | ✅ 有过期时间 | ✅ codeExpiry 配置 |
| 防竞态条件 | ❌ 无 | ✅ 双重状态检查 |
| 加密存储 | ✅ AES加密 | ✅ CryptoValue 加密 |

## 会话管理对比

| 功能 | Cool-Platform | Zitadel |
|------|---------------|---------|
| 多因子状态追踪 | ✅ Redis loginFlowState | ✅ Event Store |
| 密码检查时间戳 | ❌ 不记录 | ✅ PasswordCheckedAt |
| 各因子检查时间 | ❌ 不记录 | ✅ 独立时间戳 |
| 认证时间计算 | ❌ 不追踪 | ✅ AuthenticationTime() |

## 前端安全对比

| 功能 | Cool-Platform | Zitadel |
|------|---------------|---------|
| Token 存储 | localStorage | HttpOnly Cookie |
| SSR 防护 | 纯 SPA | Server Actions |
| Passkey 支持 | ❌ 无 | ✅ WebAuthn |

## 改进优先级

| 优先级 | 改进项 | 周期 |
|--------|-------|------|
| P0 | 账户锁定机制 | 1-2 周 |
| P0 | OTP 尝试限制 | 1-2 周 |
| P0 | 验证码频率限制 | 1-2 周 |
| P0 | Token 存储迁移(HttpOnly Cookie) | 1-2 周 |
| P1 | Tarpit 延迟机制 | 2-4 周 |
| P1 | 认证时间追踪 | 2-4 周 |
| P1 | WebAuthN/Passkey 支持 | 2-4 周 |
| P2 | SSR 安全增强 | 4-8 周 |

## 参考

- Zitadel 登录系统源码
- OWASP Authentication Cheat Sheet
- NIST Digital Identity Guidelines