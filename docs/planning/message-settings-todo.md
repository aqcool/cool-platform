# 消息设置开发待办事项

> 来源：UI 截图（消息设置页：邮件模版 / 邮件服务 / 短信服务）
> 状态：未来规划，尚未启动

---

## 需求概述

消息服务设置包括邮件服务配置和短信服务配置。后台可配置邮件/短信服务商的 API 接口地址、账号、密码等信息，并维护各类场景下的邮件模板与短信模板。

截图展示：
- 「邮件模版」Tab：绑定邮箱、修改绑定邮件、忘记密码、修改密码、重置密码、重置密码成功、登录验证等邮件模板，支持变量预览弹窗。
- 「邮件服务」Tab：自定义 SMTP / 阿里云企业邮 / 腾讯云企业邮 / 网易企业邮 配置。
- 「短信服务」Tab：阿里云 / 腾讯云 / 七牛云 短信服务商配置，以及绑定手机号、修改手机号、忘记密码、登录验证、欢迎短信、密码过期提醒等短信模板，支持模板 ID/CODE 录入和单条测试。

---

## 待办任务

### 数据模型

- [ ] `app/core/internal/data/ent/schema`: 新增 `message_settings` / `email_provider` / `sms_provider` / `email_template` / `sms_template` 等表 ENT Schema
  - 租户隔离（`TenantMixin`）
  - `email_provider` 字段：服务商类型、SMTP 地址、端口、安全验证方式（None/SSL/TLS）、账号、密码、发件人地址/名称、启用状态
  - `sms_provider` 字段：服务商类型、AccessKey ID、AccessKey Secret、短信签名、启用状态
  - `email_template` 字段：模板编码、模板名称、主题、HTML/文本内容、可用变量、启用状态
  - `sms_template` 字段：模板编码、场景名称、模板内容、模板 ID/CODE、语言（中文/English）、可用变量、启用状态
  - 预期：可执行 `make generate` 生成 ENT 代码

- [ ] `app/core/internal/data`: 实现对应 Repo 层
  - `MessageSettingsRepo` / `EmailProviderRepo` / `SmsProviderRepo` / `EmailTemplateRepo` / `SmsTemplateRepo`
  - 预期：Repo 层单测通过

- [ ] `app/core/internal/biz`: 实现 Usecase 层
  - 封装默认值、模板变量校验、敏感字段加密存储
  - 预期：Biz 层单测覆盖主要规则

### 后端 API

- [ ] `api/core/v1/message_setting.proto`: 定义消息设置相关消息与接口
  - 实体：`EmailProvider`, `SmsProvider`, `EmailTemplate`, `SmsTemplate`
  - 标准方法：`List`, `Get`, `Create`, `Update`, `Delete`
  - 额外方法：`PreviewTemplate`, `SendTest`
  - 预期：proto 文件通过 lint

- [ ] `app/core/internal/service`: 实现 `MessageSettingService`
  - 调用 usecase，注入权限 action（如 `message_setting:manage`）
  - 预期：service 层编译通过

- [ ] `app/core/internal/server`: 注册消息设置路由
  - 预期：`make api && make generate` 成功，路由可达

### 邮件服务商集成

- [ ] `pkg/message/email`: 抽象邮件发送接口与多厂商实现
  - 内置 SMTP 自定义通道：支持 SMTP 地址、端口、SSL/TLS、账号密码认证
  - 预置厂商通道：阿里云企业邮、腾讯云企业邮、网易企业邮（按截图优先）
  - 预留扩展：SendGrid、阿里云邮件推送、腾讯云 SES 等
  - 预期：新增厂商时无需修改调用方代码

- [ ] `pkg/message/email`: 实现模板渲染引擎
  - 支持文本/HTML 模板、变量替换
  - 预期：模板预览与真实发送内容一致

- [ ] `pkg/message/email`: 接入现有业务触发点
  - 绑定邮箱、修改绑定邮件、忘记密码、修改密码、重置密码、重置密码成功、登录验证
  - 预期：相关业务操作时按模板发送邮件

### 短信服务商集成

- [ ] `pkg/message/sms`: 抽象短信发送接口与多厂商实现
  - 预置厂商通道：阿里云短信、腾讯云短信、七牛云短信（按截图优先）
  - 统一认证字段：AccessKey ID / AccessKey Secret / 短信签名
  - 预留扩展：华为云、AWS SNS 等
  - 预期：新增厂商时无需修改调用方代码

- [ ] `pkg/message/sms`: 实现短信模板变量替换
  - 支持 `${verify_code}`、`${expire_time}`、`${username}`、`${password}`、`${expire_days}` 等变量
  - 预期：模板内容与厂商模板 ID/CODE 组合发送

- [ ] `pkg/message/sms`: 接入业务触发点
  - 绑定手机号、绑定手机号成功、修改手机号、忘记密码、修改密码、重置密码、重置密码成功、登录验证、欢迎短信、密码过期提醒
  - 预期：相关业务操作时按对应模板发送短信

### 前端页面

- [ ] `web/src/views/core/message/MessageSettingsView.vue`: 消息设置主页面
  - Tab：邮件模版 / 邮件服务 / 短信服务
  - 预期：三个 tab 可切换

- [ ] `web/src/views/core/message/EmailTemplateTab.vue`: 邮件模板列表
  - 展示模板名称、触发场景、操作按钮（编辑/预览/发送测试）
  - 预期：与截图布局一致

- [ ] `web/src/views/core/message/EmailTemplatePreviewModal.vue`: 模板预览弹窗
  - 使用真实模板 + 示例变量渲染
  - 预期：预览内容支持 `${client_name}`、`${user_email}`、`${verify_code}`、`${time}` 等邮件变量替换

- [ ] `web/src/views/core/message/EmailTemplateEditModal.vue`: 模板编辑弹窗
  - 编辑主题、HTML/文本内容、变量说明
  - 预期：保存后后端校验模板变量

- [ ] `web/src/views/core/message/EmailServiceTab.vue`: 邮件服务配置
  - 顶部启用/禁用总开关
  - 服务提供商选项：自定义 / 阿里云企业邮 / 腾讯云企业邮 / 网易企业邮
  - 自定义模式下表单字段：SMTP 地址、端口号、安全验证（None / SSL / TLS）、用户名称、密码
  - 预期：表单布局与截图一致，支持发送测试邮件

- [ ] `web/src/views/core/message/SmsServiceTab.vue`: 短信服务配置
  - 顶部启用/禁用总开关
  - 服务提供商选项：阿里云 / 腾讯云 / 七牛云
  - 表单字段：AccessKey ID、AccessKey Secret、短信签名
  - 发送场景模板表格：绑定手机号、绑定手机号成功、修改手机号、忘记密码、修改密码、重置密码、重置密码成功、登录验证、欢迎短信、密码过期提醒
  - 每行支持录入模板 ID/CODE、单条测试
  - 支持中文 / English 语言切换
  - 预期：表单布局与截图一致，支持发送测试短信

- [ ] `web/src/views/core/message/SmsTemplateTestModal.vue`: 短信模板测试弹窗
  - 选择测试手机号、填充示例变量、调用单条发送接口
  - 预期：测试发送成功或失败均有明确提示

- [ ] `web/src/api/core/message-setting.ts`: 封装消息设置 API
  - 按服务分目录，使用 alova
  - 预期：接口类型与后端 proto 一致

- [ ] `web/src/router` 与菜单注册
  - 路径建议：`/message/settings`
  - 菜单挂在「系统设置」父菜单下
  - 预期：侧边栏可导航到该页面

### 集成与回归

- [ ] 后端集成测试
  - 邮件/短信服务商配置 CRUD
  - 模板变量渲染
  - 真实发送测试（Mock 厂商接口）
  - 预期：新增集成测试通过

- [ ] 前端联调
  - 三个 tab 数据回显正确
  - 预览弹窗渲染正常
  - 发送测试功能可用
  - 预期：手动联调无阻塞问题

- [ ] 文档更新
  - 更新/新建 `docs/module/core/message-settings.md`
  - 更新 `docs/INDEX.md`
  - 预期：文档与实现一致

---

## 验收标准

1. 管理员可在「系统设置 / 消息设置」中配置邮件服务商、短信服务商。
2. 邮件模板支持按场景维护，并支持变量预览；短信模板支持按场景维护模板 ID/CODE 与多语言内容。
3. 绑定邮箱/手机、忘记密码、登录验证、重置密码成功、欢迎短信、密码过期提醒等场景触发时，按对应模板发送邮件/短信。
4. 服务商密钥、SMTP 密码、AccessKey Secret 等敏感字段加密存储，不在前端明文回显。
5. 所有配置按租户隔离。
