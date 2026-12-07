# Cool-Platform 授权模块（`app/license`）表结构设计

> 使用**独立的 PostgreSQL 数据库 `license`** 彻底隔离命名空间，所有表名不带 `license_` 前缀；字段与约束完全遵循 `cool-platform` 的 **Ent + `BIGINT` 主键 + `TenantMixin`** 规范，用户与权限复用 `cool-platform` IAM。

---

## ER 关系总览（独立库 `license`，共 6 张表）

```mermaid
erDiagram
    products ||--o{ plans : "可选发卡/付费方案"
    products ||--o{ licenses : "签发"
    products ||--o{ releases : "发布版本"
    plans ||--o{ licenses : "可选来源方案"
    licenses ||--o{ machines : "绑定设备/心跳"
    licenses ||--o{ audit_logs : "操作审计"

    products {
        bigint id PK
        bigint tenant_id "平台/发行方租户ID"
        varchar name "应用名称"
        varchar slug "应用标识(租户内唯一)"
        varchar signing_alg "ed25519 | rsa_pss_sha256"
        text public_key "公钥(Hex/PEM，可导入旧Keygen公钥)"
        bytea private_key_enc "私钥(MASTER_KEY AES-GCM加密)"
        varchar legacy_account_id "兼容旧Keygen Account UUID"
        varchar legacy_product_id "兼容旧Keygen Product UUID"
        smallint status "1=启用 2=停用"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    plans {
        bigint id PK
        bigint tenant_id "发行方租户ID"
        bigint product_id FK
        varchar name "如: 试用授权/期限授权/按件授权/永久授权"
        varchar kind "trial | subscription | usage | perpetual"
        int duration_days "有效天数(0=永久)"
        int max_machines "最大设备数(0=不限)"
        int max_uses "按件/次数配额(0=不限)"
        jsonb features "功能权益数组,如 ['export','ai']"
        int price_cents "预留:未来自助付费价格(分)"
        smallint status "1=上架 2=下架"
        timestamptz created_at
        timestamptz updated_at
    }

    licenses {
        bigint id PK
        bigint tenant_id "归属客户租户ID(IAM tenant.id)"
        bigint product_id FK
        bigint plan_id FK "可空(允许不套模板直接签发)"
        bigint owner_user_id "归属IAM用户ID(可空)"
        bigint issued_by_user_id "签发人IAM用户ID"
        varchar license_key UK "激活码/证书Key"
        varchar kind "trial | subscription | usage | perpetual"
        varchar name "备注/客户名称"
        varchar customer_email "客户联系邮箱(线下客户兜底)"
        smallint status "1=有效 2=暂停 3=吊销"
        int max_machines "设备数上限(默认1)"
        int max_uses "按件配额(0=不限)"
        jsonb features "最终生效的功能权益列表"
        varchar fingerprint "离线绑定的硬件指纹(可空)"
        varchar cert_alg "ed25519 | aes256gcm_ed25519"
        varchar legacy_license_id "兼容旧Keygen License UUID"
        timestamptz expires_at "过期时间(NULL=永久)"
        jsonb metadata "自定义扩展字段(写入离线证书)"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    audit_logs {
        bigint id PK
        bigint tenant_id
        bigint license_id FK
        bigint actor_user_id "操作人IAM用户ID"
        varchar action "issue | download_lic | renew | revoke | migrate"
        varchar ip
        jsonb detail "变更前后快照/导出指纹等"
        timestamptz created_at
    }

    machines {
        bigint id PK
        bigint tenant_id
        bigint license_id FK
        varchar fingerprint "硬件指纹"
        varchar name "设备名称"
        varchar platform "darwin | linux | windows"
        varchar arch "amd64 | arm64"
        varchar ip "最近上报IP"
        smallint status "1=在线/已激活 2=已解绑"
        timestamptz last_heartbeat_at "最近心跳时间"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    releases {
        bigint id PK
        bigint tenant_id "发行方租户ID"
        bigint product_id FK
        varchar version "SemVer版本号"
        varchar channel "stable | beta | rc"
        varchar platform "darwin | linux | windows"
        varchar arch "amd64 | arm64"
        varchar object_key "复用pkg/storage对象存储路径"
        varchar filename "安装包文件名"
        bigint size_bytes "文件大小"
        varchar sha256 "校验哈希"
        jsonb required_features "升级所需权益"
        text changelog "更新日志"
        smallint status "1=草稿 2=已发布 3=已撤回"
        timestamptz published_at
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
```

---

## 逐表字段与索引说明

### 1. `products`（应用 / 产品表）

管理你要对外授权的各个软件应用，**密钥对挂在应用上**（兼容你目前服务器上的 2 个产品和现有 Ed25519 密钥）。

| 字段 | 类型 | 约束 / 默认 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT` | PK | 自增或雪花 ID（对齐 `cool-platform`） |
| `tenant_id` | `BIGINT` | NOT NULL, INDEX | 发行方租户 ID（通常为平台主租户） |
| `name` | `VARCHAR(128)` | NOT NULL | 应用名称 |
| `slug` | `VARCHAR(64)` | NOT NULL | 唯一标识，复合唯一索引 `(tenant_id, slug)` |
| `signing_alg` | `VARCHAR(32)` | NOT NULL, `'ed25519'` | 签名算法（默认 `ed25519`） |
| `public_key` | `TEXT` | NOT NULL | 公钥（Hex/PEM），支持直接导入现有 `4fe3a252...` |
| `private_key_enc` | `BYTEA` | NOT NULL | 私钥密文（用环境变量 `MASTER_KEY` AES-256-GCM 加密） |
| `legacy_account_id` | `VARCHAR(64)` | NULL | 原 Keygen Account UUID（迁移追溯用） |
| `legacy_product_id` | `VARCHAR(64)` | NULL | 原 Keygen Product UUID（迁移追溯用） |
| `status` | `SMALLINT` | NOT NULL, `1` | `1` 启用 / `2` 停用 |
| `created_at` / `updated_at` / `deleted_at` | `TIMESTAMPTZ` | - | 标准时间戳与软删除 |

---

### 2. `plans`（发卡预设 / 未来付费套餐表，可选）

把你服务器上现有的 **试用授权（7天）、期限授权（1年）、按件授权、永久授权** 抽象成轻量套餐表：
- **现在**：发卡时点选一下自动填表（也可以不选，直接手填）。
- **未来**：开放用户自助购买时，这张表直接就是商品 SKU（含 `price_cents`）。

| 字段 | 类型 | 约束 / 默认 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT` | PK | 主键 |
| `tenant_id` | `BIGINT` | NOT NULL, INDEX | 发行方租户 ID |
| `product_id` | `BIGINT` | NOT NULL, FK | 所属应用 |
| `name` | `VARCHAR(64)` | NOT NULL | 方案名（如「年卡」「按件版」「永久版」） |
| `kind` | `VARCHAR(32)` | NOT NULL | `trial` / `subscription` / `usage` / `perpetual` |
| `duration_days` | `INT` | NOT NULL, `0` | 有效天数，`0` 表示永久 |
| `max_machines` | `INT` | NOT NULL, `1` | 默认最大设备数，`0` 表示不限 |
| `max_uses` | `INT` | NOT NULL, `0` | 按件/次数配额，`0` 表示不限 |
| `features` | `JSONB` | NOT NULL, `'[]'` | 默认功能权益数组 |
| `price_cents` | `INT` | NOT NULL, `0` | 预留：未来自助付费价格（单位：分） |
| `status` | `SMALLINT` | NOT NULL, `1` | `1` 上架 / `2` 下架 |

---

### 3. `licenses`（核心许可证表）

**整个模块的核心台账**。既能按 `tenant_id` / `owner_user_id` 一眼统计“某个客户/用户名下发了多少张证”，又能直接生成兼容老客户端的离线 `.lic` 证书。

| 字段 | 类型 | 约束 / 默认 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT` | PK | 主键 |
| `tenant_id` | `BIGINT` | NOT NULL, INDEX | **归属客户租户 ID**（对应 IAM `tenant.id`，支持个人/企业租户；老客户可先挂默认租户或 `0`） |
| `product_id` | `BIGINT` | NOT NULL, FK, INDEX | 所属应用 |
| `plan_id` | `BIGINT` | NULL, FK | 来源套餐（可空，支持完全自定义 1 步直发） |
| `owner_user_id` | `BIGINT` | NULL, INDEX | 归属的 IAM 用户 ID（便于按用户维度统计发证数） |
| `issued_by_user_id` | `BIGINT` | NULL | 签发操作人 IAM 用户 ID（自助付费时可为 `0`） |
| `license_key` | `VARCHAR(128)` | NOT NULL, UNIQUE | 激活码 / 证书编号（迁移老证时原样保留） |
| `kind` | `VARCHAR(32)` | NOT NULL | `trial` / `subscription` / `usage` / `perpetual` |
| `name` | `VARCHAR(128)` | NOT NULL, `''` | 备注/客户名称 |
| `customer_email` | `VARCHAR(128)` | NOT NULL, `''` | 线下老客户邮箱兜底 |
| `status` | `SMALLINT` | NOT NULL, `1` | `1` 有效 / `2` 暂停 / `3` 吊销（是否过期由 `expires_at` 实时判断，不依赖定时任务改状态） |
| `max_machines` | `INT` | NOT NULL, `1` | 设备上限（写入离线证书 Payload） |
| `max_uses` | `INT` | NOT NULL, `0` | 按件/次数配额（对应你的「按件授权」） |
| `features` | `JSONB` | NOT NULL, `'[]'` | 功能权益列表（直接写入离线证书） |
| `fingerprint` | `VARCHAR(255)` | NOT NULL, `''` | 离线证书绑定的机器指纹（不绑机器时为空） |
| `cert_alg` | `VARCHAR(32)` | NOT NULL, `'ed25519'` | 离线证书封装算法（对齐老版本 `ED25519_SIGN`） |
| `legacy_license_id` | `VARCHAR(64)` | NULL, INDEX | 原 Keygen License UUID（老证迁移对照用） |
| `expires_at` | `TIMESTAMPTZ` | NULL, INDEX | 到期时间，`NULL` 表示永久有效 |
| `metadata` | `JSONB` | NOT NULL, `'{}'` | 业务扩展字段（如订单号、按件数、客户自定义参数） |
| `created_at` / `updated_at` / `deleted_at` | `TIMESTAMPTZ` | - | 标准时间戳与软删除 |

**推荐索引**：
- `UNIQUE (license_key)`
- `INDEX (tenant_id, product_id, status)`（按客户组织查名下许可证）
- `INDEX (owner_user_id, created_at DESC)`（按用户查名下发了多少张证）
- `INDEX (expires_at)`（查即将到期许可证）

---

### 4. `audit_logs`（签发与导出审计表）

记录谁在什么时候给谁发了证、导出了离线 `.lic`、改了到期时间或吊销，排查售后问题非常有用。

| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | `BIGINT` | PK |
| `tenant_id` | `BIGINT` | 租户 ID |
| `license_id` | `BIGINT` | FK → `licenses.id` |
| `actor_user_id` | `BIGINT` | 操作人 IAM 用户 ID |
| `action` | `VARCHAR(32)` | `issue` / `download_lic` / `renew` / `revoke` / `migrate` |
| `ip` | `VARCHAR(64)` | 操作 IP |
| `detail` | `JSONB` | 变更详情（如旧/新到期时间、签出指纹等） |
| `created_at` | `TIMESTAMPTZ` | 操作时间 |

---

### 5. `machines`（设备绑定与心跳表）

用于 Phase 2 在线激活、设备数上限控制以及浮动心跳续期/超时回收。

| 字段 | 类型 | 约束 / 默认 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT` | PK | 主键 |
| `tenant_id` | `BIGINT` | NOT NULL, INDEX | 归属客户租户 ID |
| `license_id` | `BIGINT` | NOT NULL, FK | 关联许可证 `licenses.id` |
| `fingerprint` | `VARCHAR(255)` | NOT NULL | 客户端硬件指纹，复合唯一索引 `(license_id, fingerprint)` |
| `name` | `VARCHAR(128)` | NOT NULL, `''` | 设备名 / 主机名 |
| `platform` | `VARCHAR(32)` | NOT NULL, `''` | 操作系统（`darwin` / `linux` / `windows`） |
| `arch` | `VARCHAR(32)` | NOT NULL, `''` | CPU 架构（`amd64` / `arm64`） |
| `ip` | `VARCHAR(64)` | NOT NULL, `''` | 最近上报 IP |
| `status` | `SMALLINT` | NOT NULL, `1` | `1` 已激活 / `2` 已解绑 |
| `last_heartbeat_at` | `TIMESTAMPTZ` | NULL, INDEX | 最近心跳时间（用于浮动超时自动回收） |
| `created_at` / `updated_at` / `deleted_at` | `TIMESTAMPTZ` | - | 标准时间戳与软删除 |

---

### 6. `releases`（软件版本与产物分发表）

用于版本发布、客户端更新检查与签名下载，安装包文件本身直接复用 `pkg/storage`。

| 字段 | 类型 | 约束 / 默认 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT` | PK | 主键 |
| `tenant_id` | `BIGINT` | NOT NULL, INDEX | 发行方租户 ID |
| `product_id` | `BIGINT` | NOT NULL, FK | 所属应用 |
| `version` | `VARCHAR(64)` | NOT NULL | SemVer 版本号，复合唯一索引 `(product_id, version, platform, arch)` |
| `channel` | `VARCHAR(32)` | NOT NULL, `'stable'` | 发布通道（`stable` / `beta` / `rc`） |
| `platform` | `VARCHAR(32)` | NOT NULL | 目标平台 |
| `arch` | `VARCHAR(32)` | NOT NULL | 目标架构 |
| `object_key` | `VARCHAR(512)` | NOT NULL | 关联 `pkg/storage` 的对象存储 Key |
| `filename` | `VARCHAR(255)` | NOT NULL | 文件名 |
| `size_bytes` | `BIGINT` | NOT NULL, `0` | 文件大小（字节） |
| `sha256` | `VARCHAR(64)` | NOT NULL | SHA-256 校验值 |
| `required_features` | `JSONB` | NOT NULL, `'[]'` | 下载/升级所需功能权益 |
| `changelog` | `TEXT` | NOT NULL, `''` | 更新说明（Markdown） |
| `status` | `SMALLINT` | NOT NULL, `1` | `1` 草稿 / `2` 已发布 / `3` 已撤回 |
| `published_at` | `TIMESTAMPTZ` | NULL | 发布时间 |
| `created_at` / `updated_at` / `deleted_at` | `TIMESTAMPTZ` | - | 标准时间戳与软删除 |
