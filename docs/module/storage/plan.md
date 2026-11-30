# Storage 与 FileChooser 收敛计划

## 背景

当前 Storage 服务已经具备多租户隔离、文件/文件夹管理、预签名上传、临时下载 URL、`visibility` 权限语义等基础能力。

但前端 FileChooser 和文件管理页的实现存在职责边界混乱：

- FileChooser 既承担文件选择，又复制了文件管理页的上传、新建文件夹、分页、列表、网格等页面级能力。
- 文件选择链路曾混用 `file_id`、`bucket/object_key`、`s3://...`、`download_url`、父组件 `fileList` 等多种状态。
- 配置类素材不应保存临时 `download_url`，应保存稳定资源引用。
- 私有文件不应保存 `download_url`，应保存 `file_id` 并在访问时由后端生成临时 URL。

本计划用于统一前后端链路，并让 FileChooser、文件管理页、Storage API 和业务配置字段遵循同一套资源引用规则。

## 设计结论

### 资源引用规则

```text
public or tenant asset -> stable URI
private file -> file_id
runtime access -> download_url
```

### 公开/租户级素材

用于 Logo、品牌素材、登录页背景、主题图、公共知识库封面等长期配置时，保存稳定 URI：

```text
s3://bucket/object_key
https://cdn.example.com/path/to/file
```

### 私有文件

用于私有附件、私有文档、需要审计或权限校验的文件时，保存：

```text
file_id
```

访问时通过后端接口生成：

```text
download_url
```

### 临时下载 URL

`download_url` 只允许作为运行时访问结果，用于立即预览、立即下载、短期分享。不得作为配置项或业务字段的长期持久化值。

## 后端任务

### P0 - 明确 Storage API 契约

- [ ] 在 API/文档中明确 `File.bucket + File.object_key` 是对象的稳定身份。
- [ ] 明确 `DownloadInfo.download_url` 是临时访问结果，不作为持久化字段使用。
- [ ] 保持 `ListFiles` 返回 `bucket`、`object_key`、`visibility`、`uploaded_by`。
- [ ] 检查 `BatchGetDownloadUrls` 对多选私有文件的可用性，确保权限校验与 `GetDownloadUrl` 一致。
- [ ] 明确前端持久化稳定 URI 时的构造规则：`s3://${bucket}/${object_key}`。
- [ ] 明确后端是否需要提供 `storage_uri` 只读派生字段。如不提供，前端统一由 `bucket/object_key` 构造。

### P0 - 强化 visibility 语义

- [ ] 明确 `visibility = 1` 表示 private，只允许上传者或业务授权访问。
- [ ] 明确 `visibility = 2` 表示 tenant，当前租户内可访问。
- [ ] 明确 `visibility = 3` 表示 public，但仍受租户边界约束，除非未来引入跨租户共享。
- [ ] 检查 `GetDownloadUrl` / `BatchGetDownloadUrls` 是否严格执行租户隔离和 visibility 校验。

### P1 - 公共素材选择支持

- [ ] 如 FileChooser 用于公共/租户配置素材，后端列表接口需能过滤可选范围，例如 `visibility in (TENANT, PUBLIC)`。
- [ ] 如果当前 `ListFilesRequest` 不支持 `visibility` 过滤，补充 API 参数或前端先做临时过滤。
- [ ] 明确上传公共素材时默认 visibility 应该是 `TENANT` 或 `PUBLIC`，不能默认私有后被配置页引用。
- [ ] 明确 FileChooser 上传入口在 asset 模式下传入 `visibility = TENANT` 或 `PUBLIC`。
- [ ] 明确 FileChooser 上传入口在 private 模式下传入 `visibility = PRIVATE`。

### P1 - API 与类型生成

- [ ] 如果 proto 增加 `visibility` 过滤、`biz_type` 过滤或派生 `storage_uri` 字段，执行 `make api` 生成前端/后端代码。
- [ ] 同步更新 `web/src/api/storage/v1/file.ts` 的 TypeScript 类型。
- [ ] 检查 Alova API 封装是否仍与 proto HTTP 路径一致。
- [ ] 补充接口文档，避免前端继续猜字段语义。

### P1 - 文件夹模型校验

- [ ] 保持文件夹使用 `type = "folder"` 的 `File` 记录。
- [ ] 文件夹不要求 `bucket/object_key`。
- [ ] 检查 `(tenant_id, parent_id, name)` 唯一约束是否满足目录同级唯一。
- [ ] 检查移动文件夹时是否完整更新 `parent_id`、`level`、`tree` 及所有后代。

## 前端任务

### P0 - 统一 FileChooser 输出契约

FileChooser 必须按使用场景显式声明输出类型。

公共/租户素材模式：

```text
output: s3://bucket/object_key
```

私有附件模式：

```text
output: file_id
```

禁止 FileChooser 将 `download_url` 作为最终保存值。

现有调用点需要逐一确认：

- [x] `web/src/views/core/config/basic.vue` 的品牌素材：asset 模式，输出稳定 URI。
- [x] `web/src/views/core/config/login.vue` 的登录页素材：asset 模式，输出稳定 URI。
- [x] `web/src/views/core/account/account.vue` 的头像选择：当前按 asset 模式保存稳定 URI，并调用现有账号更新接口持久化。
- [ ] 后续新增 FileChooser 调用必须显式声明 mode，禁止依赖默认隐式语义。

### P0 - 收敛选择链路

- [x] 点击文件时只更新选中状态，不请求下载 URL。
- [ ] 选中状态以 `selectedIds` 和 `selectedFileMap` 为唯一来源。
- [x] 确认时根据模式输出稳定 URI 或 `file_id`。
- [ ] 父组件只消费 `confirm(payload)`，不要依赖 `saveChange -> fileList -> confirm` 的间接链路。
- [ ] `saveChange` 如需保留，只用于实时 UI 状态，不参与最终提交。

### P0 - 配置页素材保存

- [ ] 系统配置 Logo、品牌素材、主题图等字段保存 `s3://bucket/object_key`。
- [x] 回显时统一使用 `buildAccessUrl(value, { previewPrefix })`。
- [x] 不再保存预签名 `download_url`。
- [x] 配置保存前不再调用下载 URL 接口。
- [ ] 配置读取后只接受新契约值：`s3://`、合法公网 URL 或空值。
- [ ] 不再为历史 `download_url`、裸 `object_key`、旧相对路径提供兼容解析。
- [ ] 如果配置值为空、文件被删除、对象不存在，UI 要显示占位并允许重新选择。

### P1 - FileChooser 与文件管理页组件复用

不要继续复制文件管理页大模板到 Chooser。

建议拆分共享组件，但只抽取确实被文件管理页和 FileChooser 同时使用的部分。不要为了“统一”新增空壳 composable。

```text
web/src/views/storage/files/
  composables/
    useStorageFiles.ts
    useStorageSelection.ts
    useStorageFileUrls.ts  # 仅当列表/选择器确实共享下载 URL 缓存时创建
  components/
    StorageBreadcrumb.vue
    StorageToolbar.vue
    StorageFileList.vue
    StorageFileGrid.vue
    StoragePagination.vue
```

文件管理页负责：

- 上传
- 新建文件夹
- 删除
- 移动
- 重命名
- 批量操作
- 下载

FileChooser 负责：

- 列表/网格展示
- 文件夹导航
- 文件选择
- 确认/取消
- 根据模式输出稳定引用

### P1 - 前端访问 URL 统一

- [x] 保留 `web/src/composables/useAccessUrl.ts` 作为公开/租户素材访问地址的唯一前端入口，不新增 `resolvePreviewUrl()` 之类同义工具。
- [x] 在 `useAccessUrl.ts` 内补充 `buildStorageUri(file)`：输入 `File` 或 `{ bucket, object_key }`，输出 `s3://bucket/object_key`；文件夹或缺少字段时返回空字符串，调用方必须阻断确认/保存并提示。
- [x] `buildAccessUrl(value, { previewPrefix })` 只负责把稳定引用转成浏览器可访问 URL，不负责请求私有下载 URL。
- [x] 私有文件预览/下载直接使用 `web/src/api/storage/v1/file.ts` 中已有的 `getDownloadUrl` / `batchGetDownloadUrls`。只有出现多个页面重复缓存逻辑时，才抽取 `useStorageFileUrls.ts`。
- [x] 清理散落在 Upload、Editor、FileChooser 中的对象路径 fallback 逻辑，统一改成 `buildStorageUri()`、`buildAccessUrl()` 或 storage API 调用。
- [x] 更新 `docs/storage/README.md`，明确 `useAccessUrl.ts` 的职责边界、函数清单和禁止新增重复工具的规则。

### P1 - 上传组件联动

- [x] 检查 `web/src/components/FileChooser/src/Upload.vue` 当前输出 `file.object_key` 的行为，改为按 mode 输出稳定 URI 或 file ID。
- [x] 检查 `web/src/components/Upload/src/BasicUpload.vue`、`multipartUpload.vue`、`Editor.vue` 是否仍把 `download_url` 当长期值使用。
- [x] 保留 `web/src/composables/useStorageUpload.ts` 作为上传链路唯一封装，上传组件只决定“保存稳定 URI、保存 file_id、或仅插入临时预览 URL”，不要各自重写 initiate/confirm 流程。
- [ ] 上传成功后列表刷新应保留当前目录和当前筛选条件。
- [ ] 上传成功后如处于 asset 模式，新增文件 visibility 应满足素材可选规则。

### P1 - 工具函数治理

- [x] 不新增与 `buildAccessUrl()` 等价的 `resolvePreviewUrl()`、`getPreviewUrl()`、`formatAccessUrl()`。
- [x] 不新增与 `batchGetDownloadUrls()` 等价的无状态包装函数；如果需要缓存或批量状态管理，再以 composable 形式抽取。
- [x] 新增或修改 storage 相关工具函数时，必须同步更新 `docs/storage/README.md` 的“Frontend URL Resolution”章节。
- [x] 工具函数命名必须表达单一职责：`buildStorageUri` 构造持久引用，`buildAccessUrl` 构造公开访问地址，`getDownloadUrl/batchGetDownloadUrls` 获取私有临时访问地址。
- [x] FileChooser、Upload、Editor、配置页不得各自拼接 `s3://`、不得各自处理 preview prefix。

## FileChooser 推荐实现

### Props

```ts
type FileChooserMode = 'asset' | 'private';

interface Props {
  value: string | string[] | number | number[] | null;
  mode?: FileChooserMode;
  maxNumber?: number;
  fileType?: FileType;
  visibilityScope?: 'tenant_asset' | 'all_visible' | 'private';
  enableUpload?: boolean;
  enableCreateFolder?: boolean;
}
```

### 输出

asset 模式：

```ts
string | string[]
// 示例：s3://bucket/object_key
```

private 模式：

```ts
number | number[]
// file_id
```

### 选择流程

```text
打开弹窗
  -> loadList()

点击文件
  -> selectedIds 更新
  -> selectedFileMap 更新
  -> UI 立即显示选中

点击确定
  -> mode = asset: 输出 s3://bucket/object_key
  -> mode = private: 输出 file_id
  -> 父组件 update:value
  -> 关闭弹窗
```

### 回显流程

asset 模式：

```text
props.value = s3://bucket/object_key
  -> buildAccessUrl()
  -> 显示预览
```

private 模式：

```text
props.value = file_id
  -> GetFile / GetDownloadUrl
  -> 显示文件名和临时预览
```

注意：asset 模式只识别新稳定 URI。旧格式值不参与反选，也不做临时兼容展示。

### 预览流程

asset 模式：

```text
stable URI -> buildAccessUrl()
```

private 模式：

```text
file_id -> getDownloadUrl / batchGetDownloadUrls -> download_url
```

## 数据清理

- [ ] 搜索现有配置字段中是否已保存 `download_url`、裸 `object_key` 或旧相对路径。
- [ ] 不实现运行时兼容分支；旧值按数据清理任务一次性改成新契约值，无法可靠转换的置空并让用户重新选择。
- [ ] 新保存值必须使用稳定 URI 或 `file_id`。
- [ ] 清理任务必须按租户执行，不能跨租户猜测 bucket 或 object_key。
- [ ] 清理完成后删除前端和后端中为旧格式保留的 fallback 逻辑。

## 验证清单

### 后端

- [ ] 当前租户只能列出自己的文件。
- [ ] 其他租户文件 ID 访问返回租户隔离错误。
- [ ] private 文件非上传者无法获取下载 URL。
- [ ] tenant 文件当前租户用户可获取下载 URL。
- [ ] public 文件在当前租户边界内可获取下载 URL。
- [ ] batch download URL 与单文件 download URL 权限行为一致。
- [ ] asset 模式上传文件默认 visibility 符合素材规则。
- [ ] `ListFiles` 如增加 visibility 过滤，文件夹导航仍能正常显示目录。
- [ ] 文件被移动后，`s3://bucket/object_key` 引用仍然可用。

### 前端

- [ ] FileChooser 点击文件立即显示选中态。
- [ ] 点击文件夹进入目录，不参与选择。
- [ ] asset 模式确认后输出 `s3://bucket/object_key`。
- [ ] private 模式确认后输出 `file_id`。
- [ ] 父组件不再依赖 `saveChange` 完成最终提交。
- [ ] 配置页保存后刷新仍可正常回显素材。
- [ ] 预览不持久化临时 `download_url`。
- [ ] 代码中只有 `useAccessUrl.ts` 负责稳定 URI 与公开访问 URL 的转换。
- [ ] 新增或调整前端 storage 工具函数后，`docs/storage/README.md` 已同步说明。
- [ ] 历史 `download_url`、裸 `object_key`、旧相对路径不再进入运行时兼容分支。
- [ ] 无法转换的新契约外旧值显示为空占位，并允许重新选择。
- [ ] FileChooser 上传后新文件可立即选择并输出正确值。

### UI

- [ ] FileChooser 弹窗宽度适配桌面和小屏。
- [ ] 列表模式列宽清晰，名称、大小、类型、修改时间不挤压。
- [ ] 分页与文件管理页一致：总数、条/页、分页、跳页、确认/取消布局稳定。
- [ ] 文件管理页与 FileChooser 共享组件后视觉一致。

## 实施顺序

1. 固化文档和设计约定。
2. 修正 FileChooser 输出契约，先支持 asset 模式。
3. 扩展现有 `useAccessUrl.ts`，补充 `buildStorageUri()`，继续复用 `buildAccessUrl()`；私有下载继续使用 storage API。
4. 调整配置页使用 `s3://bucket/object_key` 保存素材。
5. 检查并修正上传组件输出值。
6. 补 private 模式，输出 `file_id`。
7. 同步更新 `docs/storage/README.md` 中的前端工具函数说明。
8. 抽取文件管理页和 FileChooser 的共享组件。
9. 一次性清理旧的 `download_url`、裸 `object_key` 和旧相对路径持久化数据，并删除运行时 fallback。
10. 补充后端和前端验证。

## 相关文档

- [Storage 服务设计](./README.md)
- [多租户架构](../../system/multi-tenant.md)
- [Core 服务架构](../core/architecture.md)

---

**更新时间**: 2026-05-17 03:32:31
