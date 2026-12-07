# 用户组与组织管理 API

提供统一可嵌套 IAM 用户组（支持 `org` 组织节点与 `group` 虚拟用户组）的增删改查、层级树、负责人（`leader_id`）、多对多成员与主归属管理（`is_primary`）及角色继承绑定；组内（及子孙组）成员通过 OpenFGA `group#member_or_sub` 自动继承用户组绑定角色权限，并在包含 `groups` scope 的 OIDC ID Token / UserInfo 中输出所属组编码。

## 接口列表

| 接口 | 方法 | 权限码 | 说明 |
|------|------|--------|------|
| `/v1/group/list` | GET | `core.group.list_groups` | 查询用户组列表（含 `parent_id`、`type`、`leader_id`、`leader_name` 与成员数量） |
| `/v1/group/detail` | GET | `core.group.get_group` | 获取用户组详情 |
| `/v1/group/create` | POST | `core.group.create_group` | 创建用户组/组织节点（校验父节点无环、负责人存在并同步 OpenFGA `tenant -> group` 及 `child`） |
| `/v1/group/update` | POST | `core.group.update_group` | 更新用户组基本信息、父节点、负责人与状态；状态或父节点变更会实时同步 OpenFGA 层级与成员授权边 |
| `/v1/group/delete` | POST | `core.group.delete_group` | 删除用户组（若存在子组返回 `GROUP_HAS_CHILDREN` 拒绝删除；清理成员关系与 OpenFGA 边） |
| `/v1/group/members` | GET | `core.group.list_group_members` | 分页查询用户组成员（含 `is_primary` 主归属标记） |
| `/v1/group/members/add` | POST | `core.group.add_group_members` | 批量添加成员到用户组 |
| `/v1/group/members/remove` | POST | `core.group.remove_group_members` | 批量从用户组移出成员 |
| `/v1/group/members/primary` | POST | `core.group.set_group_member_primary` | 将指定用户组设为成员的主归属组织/组 |
| `/v1/group/roles` | GET | `core.group.get_group_roles` | 获取用户组直属角色列表；`include_inherited=true` 时同步返回从上级组继承的角色清单 |
| `/v1/group/roles` | POST | `core.group.set_group_roles` | 覆盖设置用户组绑定的直接角色（差量同步 OpenFGA） |

## 授权与应用门禁联动

- **层级递归继承**：OpenFGA 中通过 `(group:child, child, group:parent)` 构成树形继承，`member_or_sub` 自动覆盖当前组及所有子孙组的启用成员。
- **状态隔离**：当用户组设为禁用（`status = 2`）时，保留数据库中的组成员与角色绑定记录，同时移除 OpenFGA 的成员与父子边（并在启动全量同步 `BootstrapAndSync` 中跳过禁用组），成员立即停止通过该组继承角色、应用访问门禁及 OIDC `groups` 声明；重新启用后自动恢复。
- **应用访问控制**：OAuth 客户端 `access_policy` 在 `restricted` 模式下通过 `group_ids` 授权用户组，同步写入 OpenFGA `group:t{tenant}_{group}#member_or_sub -> allowed_subject`。
- **默认注册组**：租户配置 `login.group_ids` 可声明新用户的默认用户组，通过公开登录配置接口下发。
