# License 授权服务架构设计方案

## 1. 改造背景与核心目标

当前自托管的 Keygen（Ruby on Rails + Redis + Sidekiq + 独立 React Portal）存在以下痛点：
- **签发手续繁琐**：需前置创建 Product、Policy（数十个选项）、Entitlement、User 再建 License，日常发证操作成本高。
- **架构偏重**：需维护 5 个容器（Rails web + Sidekiq + Nginx + Redis + PostgreSQL），且用户/权限与 `cool-platform` 割裂。

本次改造目标是在 **`cool-platform`** 体系内新建独立生态应用 **Cool License**（后端 `app/license` + 前端按 `cool-platform/web` 规范作为独立应用接入 9 点应用切换器），实现：
1. **复用 `cool-platform` IAM 与多租户**：彻底砍掉自建用户、角色、权限、2FA 逻辑；用 `tenant`（企业/个人）天然承接现在的客户管理与未来的自助申请/订阅付费。
2. **以应用为核心的 1 步发证**：进入具体应用后通过页内 Tab 集中管理许可证、发卡套餐、签名密钥、版本分发，无跨页无效跳转。
3. **老版本离线证书零改动兼容**：当前线上老客户（`license.anqiang.cool` 现有 2 个应用、8 条 `ED25519_SIGN` 策略、5 张许可证）全部为离线模式且使用 Go SDK 验签。新服务直接导入原 Ed25519 密钥对（公钥前缀 `4fe3a2523fb7638e1e29...`）并沿用同一套 `.lic` 封装与 JSON 字段结构，**老客户端零升级、新旧证书零双轨兼容代码**。

---

## 2. 技术栈与模块定位

- **后端服务**：`app/license`（Go + Ent + PostgreSQL），使用**独立数据库 `license`** 避免表名冲突（表名不加 `license_` 前缀，详见 [database.md](./database.md)）。
- **鉴权与租户隔离**：直接复用 `cool-platform` 底座：
  - Gateway 边缘验签外部 JWT / API Key → 透传内部短生命周期 `X-Internal-Token`
  - 下游挂载 `pkg/middleware.TrustedIdentityMiddleware()` + `TenantMiddleware` + `pkg/authz`（OpenFGA 租户隔离）
  - 许可证归属记录客户 `tenant_id` 与 `owner_user_id`（线下未注册老客户可暂挂默认租户或 `0`，后续自助认领绑定）
- **前端应用**：复用 `cool-platform/web` 标准技术栈（Vue 3 + `@cool/ui` Reka UI / shadcn-vue + Tailwind CSS v4 + Alova + Pinia），作为独立生态应用 **Cool License** 注册到顶栏 9 点应用切换器，拥有独立仪表盘。

---

## 3. 前端信息架构与菜单规范

交互原型详见 [prototype.html](./prototype.html)（视觉严格遵循 `cool-platform` 暖米白画布 `#F6F5F1`、纯白 16px 圆角卡片、焦糖棕 `#9A4D10` / `#EFE4D3` 高亮）。

侧边栏收敛为 **3 组 5 个一级菜单**，每个页面职责内聚、不做无意义跳转：

- **概览**
  - **仪表盘**：许可证总数/有效数、已管理应用、客户租户、30 天签发趋势与到期统计、应用列表直达。
- **授权中心**
  - **应用管理**（核心中枢）：应用卡片列表 → 点进具体应用后，页内 4 个 Tab 闭环管理：
    - `许可证`（该应用下全部许可证、直接为该应用 1 步签发、导出 `.lic`、吊销）
    - `发卡套餐`（试用/期限/按件/永久 4 类预设，兼未来自助付费 SKU）
    - `签名密钥`（查看/复制 Ed25519 公钥、导入已有 Keygen 私钥）
    - `版本分发`（该应用的安装包版本发布，复用 `pkg/storage`）
  - **许可管理**：跨应用全局台账，按激活码/备注/租户/应用/类型快速检索，支持 1 步单张或批量签发、导出 `.lic`、续期与吊销。
  - **客户租户**：按 IAM 租户（企业/个人）维度汇总每个客户名下总许可数与有效数。
- **系统**
  - **审计日志**：全站签发、导出 `.lic`、续期、吊销与迁移流水。

---

## 4. 老版本离线 `.lic` 与 Go SDK 兼容方案

1. **密钥原样迁移**：从原 Keygen PostgreSQL 解密导出账户 `15406f16-36ec-4dd6-a244-9e24e6946908` 的 Ed25519 公私钥，经 `MASTER_KEY`（AES-256-GCM）加密存入 `license.products`。
2. **证书格式字节级对齐**：
   - 离线 `.lic` 使用 `-----BEGIN LICENSE FILE-----` 封装，内层 JSON 为 `{ enc, sig, alg }`（对齐 `base64+ed25519` / `aes-256-gcm+ed25519`）。
   - Payload JSON 字段对齐 `keygen-go` 离线验签结构（`meta.issued`、`meta.expiry`、`data.id`、`data.type="licenses"`、`data.attributes.{key, name, expiry, maxMachines, maxUses, metadata}`）。
3. **客户端平滑过渡**：
   - 老客户端继续使用 `keygen-go` 包、零改动即可验签新服务签出的 `.lic`。
   - 后续客户端升级时，可随时用一个 ~50 行标准库 Ed25519 验签内部包替换 `keygen-go`，同时兼容新老证书。

---

## 5. 分阶段实施路线

- **Phase 1（核心离线闭环）**：创建独立库 `license` 与 6 张表 Ent Schema → 实现 `app/license` 基础 CRUD + IAM 鉴权 + 旧 Ed25519 密钥导入与离线 `.lic` 签发器 → 迁移现有 2 产品 / 5 许可证 → 落地 `Cool License` Vue 前端页面。
- **Phase 2（在线与分发扩展）**：启用 `machines` 在线校验与浮动心跳、启用 `releases` 对接 `pkg/storage` 做版本分发。
- **Phase 3（商业化自助闭环）**：开放租户自助注册/下单付费（基于 `plans.price_cents`），支付回调自动签发许可证并通过 `pkg/message` 发送通知。
