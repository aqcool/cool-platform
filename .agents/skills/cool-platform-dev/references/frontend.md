# 前端稳定约定

## 当前技术边界

版本以 `web/package.json` 和 lockfile 为准。项目使用 Vue 3、TypeScript、Vite、Tailwind CSS、shadcn-vue、Pinia 和 alova。

目录按服务域组织：

- `src/api/<service>/`
- `src/views/<service>/`
- `src/store/`
- `src/composables/`
- `src/components/`

## 组件

- Vue 组件文件使用 PascalCase；目录沿用所在模块的现有风格。
- 组合式逻辑使用 `use` 前缀。
- 页面级状态优先留在页面；跨页面共享状态再进入 Pinia。
- 优先组合 `components/ui/` 和 `components/ai-elements/`，不要直接修改其基础源文件。确需修复基础组件时，先确认它不是生成或上游同步内容，并说明影响。
- Workflow 编辑器等领域组件不属于上述只读基础组件目录。

## 数据与 API

- 前后端传输字段使用 Proto/HTTP 的 `snake_case`。
- API 文件放在对应服务目录，复用 `src/api/shared/` 中的 alova 实例和公共类型。
- API 函数命名沿用所在服务现有约定。不要在一次局部修改中批量统一历史 PascalCase/camelCase。
- ID 类型必须和 API 契约一致；注意 Go `int64` 超出 JavaScript 安全整数范围时的字符串表示。

## 页面与菜单

新增业务页面前确认业务范围和路由。只有用户要求或现有产品结构明确需要菜单时，才处理菜单记录；菜单位置、图标和排序属于产品决策，不在技能中预设。

## 样式

- 使用现有主题 token 和 Tailwind 约定，避免硬编码只适配浅色模式的颜色。
- 复用相邻页面的布局密度、间距和响应式行为。
- 不把某个页面的具体布局模板提升为全局强制规范。

## 验证

在 `web/` 中按改动范围运行：

```bash
pnpm lint
pnpm typecheck
pnpm build
```

`pnpm build` 不等同于完整类型检查。若全仓存在基线错误，至少确认改动文件未新增错误，并在结果中说明。
