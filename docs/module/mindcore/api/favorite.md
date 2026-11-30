# Favorite API

收藏是当前租户、当前登录用户的资源关系。请求不能指定 tenant_id 或 user_id；Biz 从 authn Claims 获取身份，仅接受 user subject。收藏不授予额外权限，详情和运行仍走原资源接口。

| Method | Path | Purpose |
|---|---|---|
| POST | `/v1/favorite/set` | 幂等设置收藏状态 |
| GET | `/v1/favorite/detail` | 查询当前用户的收藏状态 |
| GET | `/v1/favorite/list` | 分页查询当前用户收藏 |

## 设置与状态

`resource_type`：`agent`、`prompt_template`、`skill`、`knowledge`；`resource_id` 为正整数（JSON 中以字符串传递 int64）。Set 请求另含 `favorited` 布尔值，表示期望状态，并非 toggle。

```json
{"resource_type":"knowledge","resource_id":"123","favorited":true}
```

只有当前租户的启用资源可新增收藏，Agent 还需已发布。资源删除、停用或 Agent 下架后，仍允许取消已有收藏。重复设置同一状态成功；唯一关系由数据库索引保证。

状态接口参数为 `resource_type` 和 `resource_id`，返回 `favorited`。

## 列表

参数：`page`（默认 1）、`page_size`（默认 20、上限 200）、可选 `keyword`（当前资源名称搜索）和 `resource_type`。

响应为 `items`、`total`。每项包含资源 ID、类型、当前名称和描述、`available`、收藏时间。名称和状态批量读取当前资源；删除资源保留关系，返回“已失效的资源”且 `available=false`，前端禁止打开但允许取消。默认按收藏时间、ID 倒序。

个人关系查询始终限定 tenant_id + user_id，管理员也不能借请求参数读取他人的收藏。资源不存在或不可用时新增返回 404 `FAVORITE_RESOURCE`；非法类型/ID 返回 400 `FAVORITE_INVALID`。

HTTP 经网关使用 `/mindcore` 服务前缀。响应遵循 protobuf JSON：默认 false、0 和空数组可能省略，客户端按协议默认值解释。

**更新时间**：2026-10-06
