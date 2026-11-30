## API 设计

### 1. 客户管理 API

#### 1.1 客户接口

**基础路径**: `/v1/customers`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取客户列表 | GET | `/v1/customers` | 支持分页和筛选 |
| 获取客户详情 | GET | `/v1/customers/{id}` | 根据ID获取 |
| 创建客户 | POST | `/v1/customers` | 新增客户 |
| 更新客户 | PUT | `/v1/customers/{id}` | 更新客户信息 |
| 删除客户 | DELETE | `/v1/customers/{id}` | 删除客户 |

**请求参数**:

##### GET /v1/customers - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| name | string | 否 | 客户名称（模糊搜索）；市场专员客户管理页使用 |
| status | string | 否 | 状态；客户跟进页默认传 `enabled` |
| created_at_start | string | 否 | 创建时间起始（ISO 8601）；市场专员客户管理/客户跟进页使用 |
| created_at_end | string | 否 | 创建时间结束（ISO 8601）；市场专员客户管理/客户跟进页使用 |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> 市场专员视角的客户列表默认展示 `name`、`address`、`status`，接口仍返回完整客户对象，前端按角色配置展示列。
> 客户跟进页复用客户列表接口，默认筛选 `status=enabled`，展示 `name`、`address`、`follow_up_count`。

##### POST /v1/customers - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "name": "string (必填)",
  "contact": "string",
  "phone": "string",
  "address": "string",
  "industry": "string",
  "status": "string",
  "remark": "string"
}
```

##### PUT /v1/customers/{id} - 请求体
```json
{
  "name": "string",
  "contact": "string",
  "phone": "string",
  "address": "string",
  "industry": "string",
  "status": "string",
  "remark": "string"
}
```

**响应体**:

##### 客户对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "name": "string",
  "contact": "string",
  "phone": "string",
  "address": "string",
  "industry": "string",
  "status": "string",
  "remark": "string",
  "follow_up_count": "int",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

---

#### 1.2 跟进记录接口

**基础路径**: `/v1/customers/{customer_id}/follow-ups`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取跟进记录列表 | GET | `/v1/customers/{customer_id}/follow-ups` | 支持分页和筛选 |
| 获取跟进记录详情 | GET | `/v1/customers/{customer_id}/follow-ups/{id}` | 根据ID获取 |
| 创建跟进记录 | POST | `/v1/customers/{customer_id}/follow-ups` | 新增跟进记录 |
| 更新跟进记录 | PUT | `/v1/customers/{customer_id}/follow-ups/{id}` | 更新跟进记录 |
| 删除跟进记录 | DELETE | `/v1/customers/{customer_id}/follow-ups/{id}` | 删除跟进记录 |

**请求参数**:

##### GET /v1/customers/{customer_id}/follow-ups - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| time_start | string | 否 | 跟进时间起始（ISO 8601） |
| time_end | string | 否 | 跟进时间结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

##### POST /v1/customers/{customer_id}/follow-ups - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "contact_time": "datetime (ISO 8601, 必填)",
  "contact_name": "string (必填)",
  "contact_phone": "string",
  "content": "string (必填)"
}
```

##### PUT /v1/customers/{customer_id}/follow-ups/{id} - 请求体
```json
{
  "contact_time": "datetime (ISO 8601)",
  "contact_name": "string",
  "contact_phone": "string",
  "content": "string"
}
```

**响应体**:

##### 跟进记录对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "customer_id": "int64",
  "contact_time": "datetime (ISO 8601)",
  "contact_name": "string",
  "contact_phone": "string",
  "content": "string",
  "follow_up_by": "int64",
  "follow_up_by_name": "string",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

---

### 2. 项目管理 API

#### 2.1 项目接口

**基础路径**: `/v1/projects`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取项目列表 | GET | `/v1/projects` | 支持分页和筛选 |
| 获取项目详情 | GET | `/v1/projects/{id}` | 根据ID获取 |
| 创建项目 | POST | `/v1/projects` | 新增项目 |
| 更新项目 | PUT | `/v1/projects/{id}` | 更新项目信息 |
| 删除项目 | DELETE | `/v1/projects/{id}` | 删除项目 |

**请求参数**:

##### GET /v1/projects - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| name | string | 否 | 项目名称（模糊搜索）；市场专员项目管理/市场项目查询页使用 |
| status | string | 否 | 项目状态；市场项目查询页可选，分配经理页默认筛选合同签订状态 |
| created_at_start | string | 否 | 创建时间起始（ISO 8601）；市场专员项目管理/市场项目查询页使用 |
| created_at_end | string | 否 | 创建时间结束（ISO 8601）；市场专员项目管理/市场项目查询页使用 |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> 市场专员项目管理页默认展示 `name`、`customer_name`、`contract_period`、`contract_start_time`、`contract_end_time`、`contract_file`、`status`。
> 分配经理页复用项目列表接口，默认筛选 `status=signed_contract`，并展示 `contract_amount`。`contract_amount` 由工作清单金额汇总得出。
> 市场项目查询页复用项目列表接口，支持按创建时间、项目名称、项目状态筛选，展示项目全生命周期只读字段。

##### POST /v1/projects - 请求体（新增项目弹窗）
```json
{
  "tenant_id": "int64 (必填)",
  "name": "string (必填)",
  "customer_id": "int64 (必填)",
  "contract_period": "string",
  "contract_file": {
    "name": "string",
    "url": "string"
  }
}
```
> 新增时状态自动设置为"合同签订"；合同计划开始/结束时间不在市场专员新增项目弹窗录入。

##### PUT /v1/projects/{id} - 请求体（编辑项目弹窗）
```json
{
  "name": "string",
  "customer_id": "int64",
  "contract_period": "string",
  "contract_file": {
    "name": "string",
    "url": "string"
  }
}
```

**响应体**:

##### 项目对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "name": "string",
  "customer_id": "int64",
  "customer_name": "string",
  "contract_period": "string",
  "contract_start_time": "datetime (ISO 8601)",
  "contract_end_time": "datetime (ISO 8601)",
  "contract_file": {
    "name": "string",
    "url": "string"
  },
  "contract_amount": "decimal",
  "time_progress_percent": "decimal",
  "manager_id": "int64",
  "manager_name": "string",
  "supervisor_id": "int64",
  "supervisor_name": "string",
  "launch_book": {
    "name": "string",
    "url": "string"
  },
  "conclusion_book": {
    "name": "string",
    "url": "string"
  },
  "status": "string",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

> `time_progress_percent` 根据当天日期、合同计划开始时间、合同计划结束时间动态计算，查询展示使用，通常不落库。

---

#### 2.2 分配经理接口

**基础路径**: `/v1/projects/{project_id}/manager`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 分配项目经理 | POST | `/v1/projects/{project_id}/manager` | 选择项目经理，改变状态 |
| 获取分配记录 | GET | `/v1/projects/{project_id}/manager/history` | 获取历史分配记录 |

**请求参数**:

##### POST /v1/projects/{project_id}/manager - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "manager_id": "int64 (必填)"
}
```
> 仅允许对状态为 `signed_contract` 的项目分配经理。`manager_id` 必须是角色为项目经理的有效用户。分配成功后，项目 `manager_id` 写入该用户，项目状态自动变为 `assigned_manager`。

##### GET /v1/projects/{project_id}/manager/history - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |

**响应体**:

##### 分配记录对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "manager_id": "int64",
  "manager_name": "string",
  "assigned_at": "datetime (ISO 8601)",
  "operator_id": "int64",
  "operator_name": "string",
  "created_at": "datetime (ISO 8601)"
}
```

**项目经理候选人来源**:
- 复用 core 服务的用户/账户能力，按项目经理角色筛选启用用户。
- 前端分配经理下拉框只展示角色为项目经理且状态可用的用户。

---

#### 2.3 分配主管接口

**基础路径**: `/v1/projects/{project_id}/supervisor`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 分配项目主管 | POST | `/v1/projects/{project_id}/supervisor` | 选择主管、录入时间、选择工作人员 |
| 获取分配记录 | GET | `/v1/projects/{project_id}/supervisor/history` | 获取主管分配历史记录 |

**请求参数**:

##### POST /v1/projects/{project_id}/supervisor - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "supervisor_id": "int64 (必填)",
  "contract_start_time": "datetime (ISO 8601, 必填)",
  "contract_end_time": "datetime (ISO 8601, 必填)",
  "staff_ids": ["int64"]  // 工作人员ID列表
}
```
> 仅允许对状态为 `assigned_manager` 且当前用户是项目经理的项目分配主管。
> `supervisor_id` 必须是角色为项目主管的有效用户。
> 分配成功后，项目 `supervisor_id` 写入该用户，更新合同计划时间，关联工作人员，状态自动变为 `assigned_supervisor`。

##### GET /v1/projects/{project_id}/supervisor/history - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |

**响应体**:

##### 分配主管记录对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "supervisor_id": "int64",
  "supervisor_name": "string",
  "assigned_at": "datetime (ISO 8601)",
  "operator_id": "int64",
  "operator_name": "string",
  "contract_start_time": "datetime (ISO 8601)",
  "contract_end_time": "datetime (ISO 8601)",
  "staff_ids": ["int64"],
  "created_at": "datetime (ISO 8601)"
}
```

**项目主管候选人来源**:
- 复用 core 服务的用户/账户能力，按项目主管角色筛选启用用户。
- 前端分配主管下拉框只展示角色为项目主管且状态可用的用户。

---

### 3. 工作管理 API

#### 3.1 工作清单接口（嵌套在项目行操作中）

**基础路径**: `/v1/projects/{project_id}/works`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取工作清单列表 | GET | `/v1/projects/{project_id}/works` | 获取项目下的工作清单 |
| 创建工作 | POST | `/v1/projects/{project_id}/works` | 弹窗录入 |
| 更新工作 | PUT | `/v1/projects/{project_id}/works/{id}` | 弹窗编辑 |
| 删除工作 | DELETE | `/v1/projects/{project_id}/works/{id}` | 删除工作 |

**请求参数**:

##### GET /v1/projects/{project_id}/works - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |

##### POST /v1/projects/{project_id}/works - 请求体（添加弹窗）
```json
{
  "tenant_id": "int64 (必填)",
  "type": "string (必填)",
  "count": "int (必填)",
  "price": "decimal (必填)"
}
```
> 工作清单由市场专员在项目行操作中维护，金额自动计算：count × price。

##### PUT /v1/projects/{project_id}/works/{id} - 请求体（编辑弹窗）
```json
{
  "type": "string",
  "count": "int",
  "price": "decimal"
}
```
> 金额自动计算：count × price

**响应体**:

##### 工作清单对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "type": "string",
  "count": "int",
  "price": "decimal",
  "amount": "decimal",
  "completed_count": "int",
  "progress_percent": "decimal",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

> 市场项目查询页的工作清单弹窗只读展示 `completed_count` 和 `progress_percent`。`completed_count` 汇总该工作下所有人员已完成数量，`progress_percent = completed_count / count * 100`。

---

#### 2.4 经理项目查询接口

**基础路径**: `/v1/projects/manager-query`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取经理项目列表 | GET | `/v1/projects/manager-query` | 项目经理查询自己负责的项目 |

**请求参数**:

##### GET /v1/projects/manager-query - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| name | string | 否 | 项目名称（模糊搜索） |
| status | string | 否 | 项目状态 |
| created_at_start | string | 否 | 创建时间起始（ISO 8601） |
| created_at_end | string | 否 | 创建时间结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> **业务规则**: 仅返回 `manager_id` 为当前登录用户的项目

**响应体**: 同项目对象（经理查询视角）

---

#### 2.5 主管项目查询接口

**基础路径**: `/v1/projects/supervisor-query`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取主管项目列表 | GET | `/v1/projects/supervisor-query` | 项目主管查询自己负责的项目 |

**请求参数**:

##### GET /v1/projects/supervisor-query - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| name | string | 否 | 项目名称（模糊搜索） |
| status | string | 否 | 项目状态 |
| created_at_start | string | 否 | 创建时间起始（ISO 8601） |
| created_at_end | string | 否 | 创建时间结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> **业务规则**: 仅返回 `supervisor_id` 为当前登录用户的项目

**响应体**: 同项目对象

---

#### 2.7 项目启动接口

**基础路径**: `/v1/projects/{project_id}/launch`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 项目启动 | POST | `/v1/projects/{project_id}/launch` | 项目主管上传启动书，启动项目 |

**请求参数**:

##### POST /v1/projects/{project_id}/launch - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "launch_book": {
    "name": "string (必填)",
    "url": "string (必填)"
  }
}
```
> 仅允许项目主管对自己负责且状态为 `assigned_supervisor` 的项目执行启动操作。
> **前置校验**: 该项目下所有工作清单必须已配置关联工序（每个工作至少关联一个工序，且有一个主要工序）。
> 上传启动书后，项目状态自动变为 `started`。

**响应体**: 项目对象

---

#### 2.8 工作工序关联接口

**基础路径**: `/v1/projects/{project_id}/works/{work_id}/process-links`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取工序关联列表 | GET | `/v1/projects/{project_id}/works/{work_id}/process-links` | 获取工作清单的工序关联配置 |
| 保存工序关联 | PUT | `/v1/projects/{project_id}/works/{work_id}/process-links` | 批量保存工序关联配置 |

**请求参数**:

##### GET /v1/projects/{project_id}/works/{work_id}/process-links - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |

**响应**: 工序字典列表 + 当前工作已关联的工序标记

##### PUT /v1/projects/{project_id}/works/{work_id}/process-links - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "items": [
    {
      "process_code": "string (必填)",
      "is_linked": "bool (必填)",
      "is_primary": "bool"
    }
  ]
}
```
> **校验规则**:
> - 同一工作内 `process_code` 不能重复
> - 同一项目内不同工作的 `process_code` 不能重复（全局唯一）
> - 必须有一个且仅一个 `is_primary=true` 的工序
> - 只有 `is_linked=true` 的工序才能设置 `is_primary=true`

**响应体**: 

##### 工序关联对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "work_id": "int64",
  "process_code": "string",
  "process_name": "string",
  "is_linked": "bool",
  "is_primary": "bool",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

---

#### 2.9 项目完结接口

**基础路径**: `/v1/projects/{project_id}/complete`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 项目完结 | POST | `/v1/projects/{project_id}/complete` | 项目主管上传完结书，完成项目 |

**请求参数**:

##### POST /v1/projects/{project_id}/complete - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "conclusion_book": {
    "name": "string (必填)",
    "url": "string (必填)"
  }
}
```
> 仅允许项目主管对自己负责且状态为 `started` 的项目执行完结操作。
> 上传完结书后，项目状态自动变为 `completed`。

**响应体**: 项目对象

---

#### 2.8 完成工序接口

**基础路径**: `/v1/projects/{project_id}/works/{work_id}/completed-processes`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取完成工序列表 | GET | `/v1/projects/{project_id}/works/{work_id}/completed-processes` | 查询某工作下的完成工序记录 |
| 创建完成工序 | POST | `/v1/projects/{project_id}/works/{work_id}/completed-processes` | 录入完成工序 |
| 更新完成工序 | PUT | `/v1/projects/{project_id}/works/{work_id}/completed-processes/{id}` | 修改完成工序 |
| 删除完成工序 | DELETE | `/v1/projects/{project_id}/works/{work_id}/completed-processes/{id}` | 删除完成工序 |

**请求参数**:

##### GET /v1/projects/{project_id}/works/{work_id}/completed-processes - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| completed_at_start | string | 否 | 完成日期起始（ISO 8601） |
| completed_at_end | string | 否 | 完成日期结束（ISO 8601） |
| process_code | string | 否 | 工序代码 |
| staff_id | int64 | 否 | 工作人员ID |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

##### POST /v1/projects/{project_id}/works/{work_id}/completed-processes - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "work_process_link_id": "int64 (必填)",
  "staff_id": "int64 (必填)",
  "completed_count": "int (必填)",
  "completed_at": "datetime (ISO 8601, 必填)"
}
```
> 完成工序金额自动计算：取该工作该工序的当前单价 × 完成数量
> **唯一性校验**: 同一工作下，完成日期 + 工序 + 工作人员 不能重复，如果重复应提示用户编辑已有记录
> **工序来源**: 只能从该工作已关联的工序中选择（通过work_process_link_id关联）

##### PUT /v1/projects/{project_id}/works/{work_id}/completed-processes/{id} - 请求体
```json
{
  "staff_id": "int64",
  "completed_count": "int",
  "completed_at": "datetime (ISO 8601)"
}
```

**响应体**:

##### 完成工序对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "work_id": "int64",
  "work_process_link_id": "int64",
  "process_code": "string",
  "process_name": "string",
  "staff_id": "int64",
  "staff_name": "string",
  "price": "decimal",
  "completed_count": "int",
  "amount": "decimal",
  "completed_at": "datetime (ISO 8601)",
  "created_at": "datetime (ISO 8601)",
  "updated_at": "datetime (ISO 8601)"
}
```

> **权限说明**: 仅项目主管可操作自己负责项目的完成工序录入

---

#### 3.2 工序接口（后续批次实现）

> **说明**: 工序管理在第二批次暂不实现，属于工作管理的后续功能

**基础路径**: `/v1/works/{work_id}/processes`

---

### 4. 财务管理 API

#### 4.1 工序价格维护接口

**基础路径**: `/v1/projects/{project_id}/works/{work_id}/process-prices`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取工序价格列表 | GET | `/v1/projects/{project_id}/works/{work_id}/process-prices` | 列出工作类型关联的工序及单价 |
| 批量保存工序价格 | PUT | `/v1/projects/{project_id}/works/{work_id}/process-prices` | 保存工序单价 |

**请求参数**:

##### GET /v1/projects/{project_id}/works/{work_id}/process-prices - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |

##### PUT /v1/projects/{project_id}/works/{work_id}/process-prices - 请求体
```json
{
  "tenant_id": "int64 (必填)",
  "items": [
    {
      "process_code": "string (必填)",
      "price": "decimal (必填，允许为0)",
      "pricing_unit": "string"
    }
  ]
}
```

> `pricing_unit` 可取 `piece` 或 `day`。计件工序维护计件单价；按天登记的工序维护单日单价。

**响应体**:

##### 工序价格对象
```json
{
  "id": "int64",
  "tenant_id": "int64",
  "project_id": "int64",
  "work_id": "int64",
  "process_code": "string",
  "process_name": "string",
  "price": "decimal",
  "pricing_unit": "string",
  "updated_by": "int64",
  "updated_at": "datetime (ISO 8601)"
}
```

---

#### 4.2 人员费用统计接口

**基础路径**: `/v1/finance/personnel-expenses`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取人员费用统计 | GET | `/v1/finance/personnel-expenses` | 按工作时间统计人员工序费用 |

**请求参数**:

##### GET /v1/finance/personnel-expenses - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| completed_at_start | string | 否 | 工作完成时间起始（ISO 8601） |
| completed_at_end | string | 否 | 工作完成时间结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

**响应体**:
```json
{
  "data": [
    {
      "staff_id": "int64",
      "staff_name": "string",
      "process_code": "string",
      "process_name": "string",
      "amount": "decimal"
    }
  ],
  "page": "int",
  "page_size": "int",
  "total": "int"
}
```

> 金额按筛选时间段内同一人员、同一工序的完成记录汇总，单条完成记录金额 = 工序单价 × 完成量。

---

#### 4.3 完成工序查询接口

**基础路径**: `/v1/projects/{project_id}/works/{work_id}/completed-processes`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取完成工序列表 | GET | `/v1/projects/{project_id}/works/{work_id}/completed-processes` | 财务项目查询中的完成工序明细 |

**请求参数**:

##### GET /v1/projects/{project_id}/works/{work_id}/completed-processes - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| completed_at_start | string | 否 | 完成日期起始（ISO 8601） |
| completed_at_end | string | 否 | 完成日期结束（ISO 8601） |
| process_code | string | 否 | 工序代码 |
| staff_id | int64 | 否 | 工作人员ID |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

**响应体**:
```json
{
  "data": [
    {
      "id": "int64",
      "project_id": "int64",
      "work_id": "int64",
      "completed_at": "datetime (ISO 8601)",
      "process_code": "string",
      "process_name": "string",
      "staff_id": "int64",
      "staff_name": "string",
      "price": "decimal",
      "completed_count": "int",
      "amount": "decimal"
    }
  ],
  "page": "int",
  "page_size": "int",
  "total": "int"
}
```

---

### 5. 统计 API

#### 5.1 项目工序人员统计接口

**说明**: 按项目和工序统计各人员的工作量完成情况

**基础路径**: `/v1/statistics/project-process-personnel`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取项目工序人员统计 | GET | `/v1/statistics/project-process-personnel` | 统计指定项目某工序下各人员工作量 |

**请求参数**:

##### GET /v1/statistics/project-process-personnel - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| project_id | int64 | 是 | 项目ID |
| process_code | string | 是 | 工序代码 |
| completed_at_start | string | 否 | 完成日期起始（ISO 8601） |
| completed_at_end | string | 否 | 完成日期结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> **统计逻辑**: 
> - 筛选条件：项目ID + 工序代码（必传）
> - 统计维度：按人员分组
> - 统计指标：完成数量、完成金额

**响应体**:

```json
{
  "project_id": "int64",
  "project_name": "string",
  "process_code": "string",
  "process_name": "string",
  "total_completed_count": "int",
  "total_amount": "decimal",
  "personnel_statistics": [
    {
      "staff_id": "int64",
      "staff_name": "string",
      "completed_count": "int",
      "amount": "decimal"
    }
  ],
  "page": "int",
  "page_size": "int",
  "total": "int"
}
```

---

#### 5.2 项目人员工序统计接口

**说明**: 按项目和人员统计该人员各工序的工作量完成情况

**基础路径**: `/v1/statistics/project-personnel-process`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取项目人员工序统计 | GET | `/v1/statistics/project-personnel-process` | 统计指定项目某人员各工序工作量 |

**请求参数**:

##### GET /v1/statistics/project-personnel-process - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tenant_id | int64 | 是 | 租户ID |
| project_id | int64 | 是 | 项目ID |
| staff_id | int64 | 是 | 人员ID |
| completed_at_start | string | 否 | 完成日期起始（ISO 8601） |
| completed_at_end | string | 否 | 完成日期结束（ISO 8601） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

> **统计逻辑**: 
> - 筛选条件：项目ID + 人员ID（必传）
> - 统计维度：按工序分组
> - 统计指标：完成数量、完成金额

**响应体**:

```json
{
  "project_id": "int64",
  "project_name": "string",
  "staff_id": "int64",
  "staff_name": "string",
  "total_completed_count": "int",
  "total_amount": "decimal",
  "process_statistics": [
    {
      "process_code": "string",
      "process_name": "string",
      "completed_count": "int",
      "amount": "decimal"
    }
  ],
  "page": "int",
  "page_size": "int",
  "total": "int"
}
```

---

### 6. 字典管理 API（复用 Core 服务）

以下字典相关接口由 **core 服务** 提供，Atlas 服务直接调用：

| 字典类型 | Core 服务接口 | 使用场景 |
|---------|--------------|----------|
| 工序字典 | `GET /core/v1/dictionaries/processes` | 工序关联配置、完成工序录入 |
| 工作类型 | `GET /core/v1/dictionaries/work-types` | 工作清单创建 |
| 项目状态 | 代码常量 | 状态流转判断 |
| 客户状态 | `GET /core/v1/dictionaries/customer-status` | 客户管理筛选 |
| 人员状态 | `GET /core/v1/dictionaries/account-status` | 工作人员筛选 |

> **说明**: Atlas 服务不负责字典的增删改，只调用 core 服务的字典查询接口获取数据用于下拉选择、筛选条件等。

---

### 7. 个人工作量统计 API

#### 5.1 个人工作量统计接口

**基础路径**: `/v1/statistics/workload`

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 获取个人工作量统计 | GET | `/v1/statistics/workload/personal` | 统计指定人员的工作量 |
| 获取团队工作量统计 | GET | `/v1/statistics/workload/team` | 统计团队工作量 |
| 获取项目工作量统计 | GET | `/v1/statistics/workload/project/{project_id}` | 统计指定项目的工作量 |

**请求参数**:

##### GET /v1/statistics/workload/personal - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| staff_id | int64 | 是 | 人员ID |
| start_date | string | 否 | 统计开始日期（YYYY-MM-DD） |
| end_date | string | 否 | 统计结束日期（YYYY-MM-DD） |
| project_id | int64 | 否 | 项目ID（筛选特定项目） |

**响应体**:

##### 个人工作量统计对象
```json
{
  "staff_id": "int64",
  "staff_name": "string",
  "total_work_count": "int",
  "total_completed_count": "int",
  "total_amount": "decimal",
  "work_items": [
    {
      "work_id": "int64",
      "work_type": "string",
      "process_count": "int",
      "completed_count": "int",
      "amount": "decimal"
    }
  ],
  "project_distribution": [
    {
      "project_id": "int64",
      "project_name": "string",
      "process_count": "int",
      "completed_count": "int",
      "amount": "decimal"
    }
  ],
  "daily_statistics": [
    {
      "date": "string (YYYY-MM-DD)",
      "process_count": "int",
      "completed_count": "int",
      "amount": "decimal"
    }
  ]
}
```

##### GET /v1/statistics/workload/team - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| start_date | string | 否 | 统计开始日期（YYYY-MM-DD） |
| end_date | string | 否 | 统计结束日期（YYYY-MM-DD） |
| project_id | int64 | 否 | 项目ID（筛选特定项目） |
| page | int | 否 | 页码，默认 1 |
| page_size | int | 否 | 每页数量，默认 20 |

**响应体**:

##### 团队工作量统计对象
```json
{
  "total_staff_count": "int",
  "total_work_count": "int",
  "total_completed_count": "int",
  "total_amount": "decimal",
  "staff_statistics": [
    {
      "staff_id": "int64",
      "staff_name": "string",
      "work_count": "int",
      "completed_count": "int",
      "amount": "decimal",
      "project_count": "int"
    }
  ],
  "page": "int",
  "page_size": "int",
  "total": "int"
}
```

##### GET /v1/statistics/workload/project/{project_id} - 查询参数
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| start_date | string | 否 | 统计开始日期（YYYY-MM-DD） |
| end_date | string | 否 | 统计结束日期（YYYY-MM-DD） |

**响应体**:

##### 项目工作量统计对象
```json
{
  "project_id": "int64",
  "project_name": "string",
  "total_work_count": "int",
  "total_completed_count": "int",
  "total_amount": "decimal",
  "work_statistics": [
    {
      "work_id": "int64",
      "work_type": "string",
      "count": "int",
      "completed_count": "int",
      "amount": "decimal",
      "staff_count": "int"
    }
  ],
  "staff_statistics": [
    {
      "staff_id": "int64",
      "staff_name": "string",
      "process_count": "int",
      "completed_count": "int",
      "amount": "decimal"
    }
  ]
}
```

---

#### 5.2 工作量导出接口

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 导出个人工作量 | GET | `/v1/statistics/workload/personal/export` | 导出个人工作量统计为 Excel |
| 导出团队工作量 | GET | `/v1/statistics/workload/team/export` | 导出团队工作量统计为 Excel |

**请求参数**: 同对应统计接口的查询参数

**响应**: Excel 文件流

---

### 6. 通用接口

#### 6.1 文件上传接口

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 上传文件 | POST | `/v1/files/upload` | 上传文件并返回文件信息 |

**请求参数**:

##### POST /v1/files/upload - multipart/form-data
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| file | file | 是 | 文件 |

**响应体**:
```json
{
  "name": "string",
  "url": "string",
  "size": "int64",
  "mime_type": "string"
}
```

---

#### 6.2 数据导出接口

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 导出客户列表 | GET | `/v1/customers/export` | 导出客户数据为 Excel |
| 导出项目列表 | GET | `/v1/projects/export` | 导出项目数据为 Excel |
| 导出工作列表 | GET | `/v1/works/export` | 导出工作数据为 Excel |

**请求参数**: 同对应列表接口的查询参数

**响应**: Excel 文件流

---

### 7. 错误响应格式

```json
{
  "code": "string",
  "message": "string",
  "details": [
    {
      "field": "string",
      "message": "string"
    }
  ]
}
```

**常见错误码**:
- `NOT_FOUND`: 资源不存在
- `INVALID_ARGUMENT`: 请求参数错误
- `ALREADY_EXISTS`: 资源已存在
- `PERMISSION_DENIED`: 权限不足
- `INTERNAL`: 内部错误

---

### 8. 分页响应格式

```json
{
  "data": [...],
  "page": 1,
  "page_size": 20,
  "total": 100
}
```

---

**更新时间**: 2026-05-17 03:32:31
