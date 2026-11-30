## 数据设计

### 数据库设计

#### 1. 客户管理 (Customer)

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 客户名称 | name | string | |
| 联系人 | contact | string | |
| 联系方式 | phone | string | |
| 地址 | address | string | |
| 行业类型 | industry | string | |
| 状态 | status | string/int | |
| 备注 | remark | string | |
| 跟进次数 | follow_up_count | int | 统计字段，按跟进记录数量实时计算或冗余维护 |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `name`, `status`, `created_at`

> **市场专员视角**: 客户管理列表默认使用 `created_at` 时间段和 `name` 作为筛选条件，默认展示 `name`、`address`、`status`。是否按市场专员本人限制数据范围待确认。
> **客户跟进视角**: 默认筛选 `status=enabled` 的客户，列表展示 `name`、`address`、`follow_up_count`。

---

#### 2. 跟进记录 (Follow-up Record)

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 客户ID | customer_id | int | 关联客户表 |
| 联系时间 | contact_time | datetime | 实际联系客户的时间 |
| 联系人 | contact_name | string | 客户方的联系人姓名 |
| 联系电话 | contact_phone | string | 客户方的联系电话 |
| 跟进内容 | content | text | 跟进的具体内容 |
| 跟进人 | follow_up_by | int | 跟进人ID（当前操作人员） |
| 创建时间 | created_at | datetime | 记录创建时间 |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `customer_id`, `contact_time`时间范围, `follow_up_by`, `created_at`

> **说明**: 跟进记录创建时，`follow_up_by` 自动填充为当前登录用户ID。编辑跟进记录时不允许修改 `customer_id` 和 `follow_up_by`。

---

#### 3. 项目管理 (Project)

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目名称 | name | string | |
| 客户ID | customer_id | int | 关联客户表 |
| 合同期 | contract_period | string | 文本输入，不做计算 |
| 合同计划开始时间 | contract_start_time | datetime | 市场专员新增/编辑时不录入；来源待后续项目计划规则补充 |
| 合同计划结束时间 | contract_end_time | datetime | 市场专员新增/编辑时不录入；来源待后续项目计划规则补充 |
| 合同附件 | contract_file | object | `{name: string, url: string}`，pdf格式 |
| 合同金额 | contract_amount | decimal | 自动汇总工作清单金额 |
| 项目经理ID | manager_id | int | 分配经理后写入，必须是角色为项目经理的用户 |
| 项目主管ID | supervisor_id | int | 分配主管后写入，必须是角色为项目主管的用户 |
| 项目启动书 | launch_book | object | `{name: string, url: string}`，pdf格式 |
| 项目完结书 | conclusion_book | object | `{name: string, url: string}`，pdf格式 |
| 状态 | status | string | 合同签订/分配经理/分配主管/启动/项目完结 |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `name`, `status`, `created_at`

> **说明**: 
> - 新增项目时状态自动设置为"合同签订"
> - 分配经理后，状态变为"分配经理"，且不可逆向修改
> - 市场专员项目管理列表按 `created_at` 时间段和 `name` 筛选，默认展示项目名称、客户名称、合同期、合同计划开始/结束时间、合同附件、项目状态
> - 市场专员分配经理列表默认筛选状态为"合同签订"的项目，展示合同金额和不可编辑的项目状态
> - 市场项目查询列表按 `created_at` 时间段、`name`、`status` 筛选，展示项目经理、项目主管、启动书、完结书等只读执行信息
> - 时间进度百分比为计算字段，根据当天日期与合同计划起止时间动态计算

---

#### 4. 分配经理记录 (Manager Assignment)

> **说明**: 市场专员给状态为"合同签订"的项目分配项目经理

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 项目经理ID | manager_id | int | 角色为项目经理的用户 |
| 分配时间 | assigned_at | datetime | |
| 操作人ID | operator_id | int | 执行分配操作的用户 |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `manager_id`

> **业务规则**: 分配项目经理后，项目状态从"合同签订"变为"分配经理"，并记录分配时间、操作人和项目经理。项目经理候选人复用 core 用户/账户表，按项目经理角色筛选。

---

#### 4b. 分配主管记录 (Supervisor Assignment)

> **说明**: 项目经理给状态为"分配经理"的项目分配项目主管

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 项目主管ID | supervisor_id | int | 角色为项目主管的用户 |
| 分配时间 | assigned_at | datetime | |
| 操作人ID | operator_id | int | 执行分配操作的用户（当前项目经理） |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `supervisor_id`

> **业务规则**: 
> - 项目经理只能给分配给自己的项目分配主管
> - 分配主管时需录入: 合同计划开始时间、合同计划结束时间、选择工作人员列表
> - 分配成功后，项目状态从"分配经理"变为"分配主管"
> - 项目主管候选人复用 core 用户/账户表，按项目主管角色筛选

---

#### 5. 工作清单 (Work List)

> 项目中需要完成的工作，嵌套在项目管理行操作中

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 工作类型 | type | string | 数据整理/数据电子化等 |
| 数量 | count | int | |
| 单价 | price | decimal | 合同中的单价 |
| 金额 | amount | decimal | 自动计算：数量 × 单价 |
| 完成数量 | completed_count | int | 统计字段，汇总该工作下所有人员已完成数量 |
| 进度百分比 | progress_percent | decimal | 计算字段：完成数量 / 数量 × 100 |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`

> **说明**: 金额字段自动计算，无需手动输入。工作清单作为项目行操作维护，属于合同工作明细。市场项目查询页只读展示完成数量和进度百分比。

---

#### 5b. 项目工作人员 (Project Staff)

> **说明**: 项目经理分配主管时指定的该项目工作人员

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 工作人员ID | staff_id | int | 关联 core 用户/账户表 |
| 工作人员姓名 | staff_name | string | 冗余存储姓名 |
| 状态 | status | string | enabled/disabled |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `staff_id`

> **业务规则**: 
> - 项目经理在分配主管时勾选工作人员列表
> - 工作人员来自 core 用户/账户表
> - 一个项目可关联多个工作人员
> - 分配后该人员可参与该项目的工序工作

---

#### 6. 工作工序关联 (Work Process Link)

> **说明**: 工作清单关联的工序配置，项目启动前必须配置

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表（用于全局校验） |
| 工作ID | work_id | int | 关联工作清单表 |
| 工序代码 | process_code | string | 关联工序字典 |
| 工序名称 | process_name | string | 冗余存储名称 |
| 是否关联 | is_linked | bool | 是否启用该工序 |
| 是否主要 | is_primary | bool | 是否为主要工序（必须有一个） |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `work_id`, `process_code`

**唯一性约束**:
- 同一工作下：`process_code` 不能重复
- 同一项目下：不同工作的 `process_code` 不能重复（工序全局唯一）
- 同一工作下：必须有且仅有一个 `is_primary=true` 的记录

> **业务规则**:
> - 项目主管在项目启动前需要为每个工作清单配置关联工序
> - 从工序字典中选择要关联的工序
> - 每个工作必须指定一个主要工序
> - 同一项目内，不同工作不能关联相同的工序（工序全局唯一）
> - 配置完成后才能执行项目启动
> - 关联工序用于后续的完成工序录入选择

---

#### 6b. 工作工序 (Work Process) - 后续批次实现

> **说明**: 工作工序的执行记录在第二批次暂不实现，属于工作管理的后续功能

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 工作ID | work_id | int | 关联工作清单表 |
| 工序名称 | name | string | |
| 单价 | price | decimal | 取工序价格维护中的单价 |
| 金额 | amount | decimal | 单价 × 完成数量 |
| 工作人员 | staff_id | int | |
| 完成数量 | completed_count | int | |
| 完成时间 | completed_at | datetime | |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `work_id`, `staff_id`, `status`, `completed_at`, `created_at`

---

#### 7. 工序价格 (Work Process Price)

> **说明**: 财务专员维护项目工作清单下各工序的单价。工序价格用于完成人员费用和完成工序金额计算。

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 工作ID | work_id | int | 关联工作清单 |
| 工序代码 | process_code | string | 关联工序字典 |
| 工序名称 | process_name | string | 冗余展示名称 |
| 计价单位 | pricing_unit | string | `piece` 计件 / `day` 按天 |
| 单价 | price | decimal | 可为 0 |
| 更新人ID | updated_by | int | 最后维护价格的用户 |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `work_id`, `process_code`

> **业务规则**:
> - 工序价格列表来自工作类型关联的工序。
> - 计件工序维护计件单价；按天登记的工序维护单日单价。
> - 保存价格允许为 0，用于尚未定价或不计费的工序。

---

#### 8. 完成工序记录 (Completed Process)

> **说明**: 工作人员完成工序后的明细记录，财务用于查询完成量和核算人员费用。

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 租户ID | tenant_id | int | 租户标识 |
| 项目ID | project_id | int | 关联项目表 |
| 工作ID | work_id | int | 关联工作清单 |
| 工序关联ID | work_process_link_id | int | 关联工作工序关联表 |
| 工序代码 | process_code | string | 关联工序字典 |
| 工序名称 | process_name | string | 冗余展示名称 |
| 工作人员ID | staff_id | int | 对应 core 用户/账户 |
| 单价 | price | decimal | 完成时取工序价格，可快照保存 |
| 完成量 | completed_count | int | 计件为件数，按天为天数 |
| 金额 | amount | decimal | 单价 × 完成量 |
| 完成日期 | completed_at | datetime | |
| 创建时间 | created_at | datetime | |
| 更新时间 | updated_at | datetime | |

**筛选字段**: `tenant_id`, `project_id`, `work_id`, `process_code`, `staff_id`, `completed_at`

**唯一性约束**: 同一工作下，`completed_at` + `process_code` + `staff_id` 不能重复

> **统计规则**:
> - 人员费用统计按 `completed_at` 时间段聚合完成工序记录。
> - 人员费用金额 = `SUM(price * completed_count)`。
> - 财务项目查询的完成工序列表展示完成日期、工序名称、工作人员、单价、完成量、金额。
> - 项目主管在工作清单中录入完成工序，系统自动计算金额并更新工作清单进度。
> - **校验规则**: 同一工作清单下，完成日期 + 工序 + 工作人员 不能完全一样（防止重复录入）。
> - 如需修改完成量，应编辑已有记录而非新增。

---

#### 9. 工作人员管理 (Staff)

> **说明**: 工作人员管理直接使用 core 服务中的账户/用户表，无需额外设计新表。

| 字段名称 | 字段代码 | 类型 | 说明 |
|---------|---------|------|------|
| 姓名 | name | string | 对应用户显示名称 |
| 性别 | gender | string/int | 男/女/其他 |
| 工号 | employee_no | string | 可使用用户名或工号字段存储 |
| 状态 | status | string/int | 在职/离职/休假等 |

**数据来源**: core 服务的账户/用户表

---

### 数据关系图

```
客户 (Customer)
  ├── 跟进记录 (Follow-up) [customer_id]
  └── 项目 (Project) [customer_id]
       ├── 分配经理记录 (Manager Assignment) [project_id]
       ├── 分配主管记录 (Supervisor Assignment) [project_id]
       ├── 项目工作人员 (Project Staff) [project_id]
       └── 工作清单 (Work List) [project_id]
            ├── 工作工序关联 (Work Process Link) [work_id] → 项目启动前配置
            ├── 工序价格 (Work Process Price) [work_id]
            └── 完成工序记录 (Completed Process) [work_id]
```

> **第二批次范围**: 客户管理、客户跟进、项目管理（含工作清单）、分配主管、项目经理查询、项目启动、项目进度维护
> **后续批次**: 工序价格维护、财务统计等

---

## 系统管理（复用 Core 服务）

Atlas 服务不独立实现以下功能，直接复用 `core` 服务的现有能力：

### 1. 用户与权限管理

| 功能模块 | 说明 | Core 服务对应功能 |
|---------|------|------------------|
| 用户管理 | 系统用户的增删改查 | core 用户/账户管理 |
| 角色管理 | 角色定义和权限配置 | core 角色管理 |
| 菜单管理 | 系统菜单配置 | core 菜单管理 |
| 工作人员管理 | 可参与项目的人员管理 | core 用户管理（按角色筛选） |

### 2. 字典管理

以下字典数据均在 **core 服务** 中维护，Atlas 只进行引用：

| 字典类型 | 说明 | 使用场景 |
|---------|------|----------|
| **工序字典** | 12个标准工序（借档案、前处理、拆档案、编页码、盖章、编目录、数字化及4个子工序、装档案、上架） | 项目启动时配置工序关联、完成工序录入 |
| **工作类型字典** | 数据整理、数据电子化 | 工作清单创建工作类型选择 |
| **项目状态** | 签订合同、分配经理、分配主管、已启动、项目完结 | 项目状态流转 |
| **客户状态** | 启用、停用 | 客户管理 |
| **人员状态** | 启用、停用 | 工作人员管理 |

> **Atlas 引用方式**: 通过调用 core 服务的字典 API 获取字典数据，用于下拉选择、筛选条件等场景。

### 3. 工序字典数据结构

> 存储于 core 服务，Atlas 引用

| 字段 | 说明 |
|------|------|
| code | 工序代码 |
| name | 工序名称 |
| parent_id | 父工序ID（0表示顶级） |
| is_enabled | 是否启用 |

**层级结构**:
```
工序
├── 借档案
├── 前处理（档案分类）
├── 拆档案
├── 编页码
├── 盖章（归档章）
├── 编目录（纸质）
├── 数字化
│   ├── 扫描
│   ├── 修图
│   ├── 格式转换
│   └── 录入
├── 装档案
└── 上架
```

### 4. 工作类型字典数据结构

> 存储于 core 服务，Atlas 引用

| 字段 | 说明 |
|------|------|
| code | 类型代码 |
| name | 类型名称 |
| is_enabled | 是否启用 |

**数据项**: 数据整理、数据电子化

---

**更新时间**: 2026-05-17 03:32:31
