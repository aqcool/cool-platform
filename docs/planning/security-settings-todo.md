# 安全设置开发待办事项

> 来源：UI 截图（密码策略页、通用安全-防御策略页）
> 状态：未来规划，尚未启动

---

## 需求概述

### 密码策略
系统全局安全配置。支持设置密码复杂度、锁定解锁策略、历史密码重复策略，并可开启弱密码字典库检查密码安全强度。

### 通用安全 - 防御策略
支持配置连续登录失败的持续时间、次数、自动锁定与自动解锁时间，以及全局内容安全策略（CSP）字符串。

---

## 待办任务

### 数据模型与配置持久化

- [ ] `app/core/internal/data/ent/schema`: 新增 `security_settings` 表 ENT Schema
  - 租户隔离（`TenantMixin`）
  - 字段覆盖：密码长度上下限、密码复杂度枚举、密码有效期、过期提醒天数、连续相同字符限制、各开关布尔值、登录失败参数、CSP 文本
  - 预期：可执行 `make generate` 生成 ENT 代码

- [ ] `app/core/internal/data`: 实现 `SecuritySettingsRepo` 读写方法
  - 包含 `GetByTenant`, `Create`, `Update`（按租户单条记录）
  - 预期：Repo 层单测通过

- [ ] `app/core/internal/biz`: 实现 `SecuritySettingsUsecase`
  - 封装默认值逻辑、参数校验、业务规则（如 min_length ≤ max_length）
  - 预期：Biz 层单测覆盖主要校验规则

### 后端 API

- [ ] `api/core/v1/security_setting.proto`: 定义 SecuritySetting 资源消息与 CRUD 接口
  - 消息字段与 UI 表单一一对应，使用 snake_case
  - 接口：`List`, `Get`, `Create`, `Update`
  - 预期：proto 文件通过 lint

- [ ] `app/core/internal/service`: 实现 `SecuritySettingService`
  - 调用 usecase，注入权限 action（如 `security_setting:manage`）
  - 预期：service 层编译通过

- [ ] `app/core/internal/server`: 注册 SecuritySetting HTTP/gRPC 路由
  - 预期：`make api && make generate` 成功，路由可达

### 密码策略校验服务

- [ ] `pkg/authn/password` 或 `pkg/security/passwordpolicy`: 新建密码策略校验包
  - 实现复杂度规则（6 种枚举）
  - 实现长度、连续相同字符、用户信息（用户名/手机号/邮箱前缀/姓名拼音）、历史密码、非法字符序列、弱密码字典校验
  - 预期：独立包单测覆盖所有规则分支

- [ ] `pkg/authn/password`: 接入密码修改/重置/创建用户流程
  - 在设置/修改密码时调用策略校验
  - 预期：调用密码修改接口时，弱密码/不合规密码被拒绝

- [ ] `pkg/authn/password`: 实现弱密码字典加载机制
  - 支持内置默认字典 + 可扩展外部字典文件
  - 预期：弱密码检查开关开启后生效

### 登录锁定与防御策略

- [ ] `pkg/authn/lockout` 或 `app/core/internal/biz`: 实现登录失败计数与账户锁定
  - 基于 Redis 计数，key 包含用户标识与租户
  - 连续失败 N 次/持续 M 分钟触发锁定，锁定后自动解锁时间为 P 分钟
  - 预期：超过阈值后登录被明确拒绝并提示锁定剩余时间

- [ ] `app/core/internal/service`: 在登录接口中接入锁定检查与计数
  - 登录成功后清空失败计数
  - 预期：登录失败锁定符合防御策略配置

- [ ] 配置变更热生效
  - 读取 SecuritySettings 缓存或每次请求读取（权衡性能后决策）
  - 预期：管理员修改策略后无需重启服务即生效

### 前端页面

- [ ] `web/src/views/core/security/PasswordPolicyView.vue`: 密码策略表单页
  - 字段：密码长度、复杂度单选、有效期与提醒天数、连续相同字符、用户信息检查、历史密码检查、非法字符序列、弱密码检查
  - 表单校验与错误提示
  - 预期：页面渲染与截图一致，保存调用后端 API

- [ ] `web/src/views/core/security/GeneralSecurityView.vue`: 通用安全页
  - Tab「基础设置」占位
  - Tab「防御策略」：连续登录失败持续时间/次数、自动解锁时间、CSP 文本域
  - 预期：两个 tab 可切换，防御策略表单可保存

- [ ] `web/src/api/core/security-setting.ts`: 封装 SecuritySetting API
  - 按服务分目录，使用 alova
  - 预期：接口类型与后端 proto 一致

- [ ] `web/src/router` 与菜单注册
  - 路径建议：`/security/password-policy`、`/security/general`
  - 菜单挂在「系统设置」或「安全设置」父菜单下
  - 预期：侧边栏可导航到两个页面

### CSP 下发

- [ ] 后端或网关层读取 CSP 配置并注入响应头
  - 位置：`app/gateway` 或前端 Nginx / 后端 HTTP 中间件
  - 预期：响应头 `Content-Security-Policy` 与配置一致

- [ ] 前端加载前回退或校验 CSP 是否为空
  - 预期：未配置时不破坏现有资源加载

### 集成与回归

- [ ] 后端集成测试
  - SecuritySettings CRUD 接口
  - 密码策略校验端到端
  - 登录锁定端到端
  - 预期：新增集成测试通过

- [ ] 前端联调
  - 两个表单页面保存后刷新数据回显正确
  - 密码修改页面触发新策略校验
  - 预期：手动联调无阻塞问题

- [ ] 文档更新
  - 更新/新建 `docs/module/core/security-settings.md`
  - 更新 `docs/INDEX.md`
  - 预期：文档与实现一致

---

## 验收标准

1. 管理员可在「安全设置 / 密码策略」中配置并保存截图所示全部字段。
2. 密码复杂度、长度、连续字符、用户信息、历史密码、弱密码检查在设置/修改密码时生效。
3. 登录失败次数与持续时间达到阈值后账户自动锁定，达到自动解锁时间后恢复。
4. 配置的 CSP 策略在 HTTP 响应头中生效。
5. 所有配置按租户隔离，默认租户具备初始默认值。
