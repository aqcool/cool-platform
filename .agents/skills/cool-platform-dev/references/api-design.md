# API 稳定约定

## 源与生成物

- Proto 源文件：`api/proto/<service>/v1/*.proto`
- 生成代码：`api/gen/<service>/v1/`
- 修改源 Proto 后运行对应服务的 `make api`。

## 普通业务 API

普通 CRUD 优先沿用现有形式：

| 操作 | HTTP | 常见路径 |
|---|---|---|
| List | GET | `/v1/{entity}/list` |
| Get | GET | `/v1/{entity}/detail` |
| Create | POST | `/v1/{entity}/create` |
| Update | POST | `/v1/{entity}/update` |
| Delete | POST | `/v1/{entity}/delete` |

- entity 和 action 使用小写、连字符。
- 字段使用 `snake_case`。
- 普通列表默认使用 `page`、`page_size`，除非现有协议明确采用 token/cursor。
- 自定义方法应表达动作，避免新增下划线 action。

## 例外

以下情况优先遵循协议或现有兼容契约：

- OAuth、OIDC、WebAuthn 等标准端点；
- gateway 前缀和外部回调；
- 明确建模的嵌套子资源；
- 已发布且不能破坏兼容性的遗留路径；
- 流式、上传和运行时接口。

不要为追求路径形式统一而破坏外部协议。发现遗留命名时记录为兼容债务，除非任务明确包含迁移。

## 兼容性

- 不复用已发布字段号。
- 删除字段时使用 `reserved` 或项目当前兼容策略。
- 不改变既有字段类型和语义。
- 新增必填行为前评估旧客户端。
- 同步检查后端注册、前端封装、OpenAPI 和测试。

## 校验

检查：

1. Proto 能生成；
2. HTTP 路由确实注册；
3. 请求 body/query/path 绑定正确；
4. 鉴权和 tenant scope 正确；
5. 前端路径与 gateway rewrite 一致。
