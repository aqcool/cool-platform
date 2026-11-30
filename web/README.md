# Cool-Platform Web Frontend

Cool-Platform 的前端应用，基于 Vue 3 + Vite + TypeScript 构建的现代化管理平台。

## 技术栈

- **核心框架**: Vue 3 (Composition API)
- **构建工具**: Vite 8
- **脚本语言**: TypeScript 6
- **UI 组件库**:
  - **shadcn-vue**: 基于 Reka UI 的高质量组件库
  - **ai-elements**: AI 交互组件库
- **CSS 框架**: Tailwind CSS 4
- **状态管理**: Pinia 3
- **路由管理**: Vue Router 4
- **数据可视化**:
  - **Vue Flow**: 流程图与节点编辑
  - **Unovis**: 数据可视化图表
- **在线编辑**:
  - **OnlyOffice**: 集成专业级在线协同编辑能力，支持 Docx, Xlsx, Pptx
  - **Tiptap**: 基于 ProseMirror 的无头富文本编辑器
- **网络请求**: Alova (主要) + Axios (辅助)
- **图标库**: Lucide Vue Next
- **通知提示**: vue-sonner (shadcn-vue Toaster)
- **工具库**: VueUse, date-fns, zod, lodash-es

## 本地开发

### 环境准备

1. 安装 Node.js 20+
2. 安装 pnpm (推荐):
   ```bash
   npm install -g pnpm
   ```

### 启动说明

1. **安装依赖**
   ```bash
   pnpm install
   ```

2. **环境变量**
   检查 `.env.development` 配置文件，主要环境变量：
   - `VITE_GLOB_API_URL`: Core 服务地址 (默认 http://localhost:8300)
   - `VITE_STORAGE_API_URL`: Storage 服务地址
   - `VITE_MESSAGE_API_URL`: Message 服务地址

3. **启动开发服务器**
   ```bash
   pnpm dev
   ```

4. **代码检查与格式化**
   ```bash
   # oxlint 代码检查
   pnpm lint
   
   # oxfmt 代码格式化
   pnpm format
   ```

5. **提交代码**
   ```bash
   # 使用 commitizen 规范化提交
   pnpm cz
   ```

## 目录结构

```text
src/
├── api/            # API 接口定义 (Alova)
├── assets/         # 静态资源 (图片、SVG)
├── backups/        # 备份文件
├── components/     # 全局复用组件
│   ├── ai-elements/  # AI 交互组件
│   └── ui/           # shadcn-vue 组件
├── composables/    # 组合式函数 (Composables)
├── constants/      # 常量定义
├── directives/     # 自定义指令
├── enums/          # 枚举类型
├── layout/         # 页面布局框架
├── lib/            # 工具库
├── locale/         # 国际化配置
├── plugins/        # 插件配置
├── router/         # 路由配置
├── settings/       # 应用设置
├── store/          # Pinia 状态管理
├── styles/         # 全局样式
├── types/          # TypeScript 类型定义
├── utils/          # 公共工具函数
└── views/          # 业务逻辑页面
    └── core/user/  # 系统用户管理（菜单 component: /core/user/index）
```

## 路由约定

- **动态菜单页面**：后端 `component` 字段对应 `src/views/` 下的相对路径，例如 `/core/user/index` → `views/core/user/index.vue`
- **个人账户设置**：静态路由 `/core/account` → `views/core/account/account.vue`（与系统用户管理分离）
- **兼容旧菜单**：`core/user/user`、`core/account/index` 会自动映射到 `core/user/index`
- **MindCore 请求**：从 `@/views/mindcore/shared/composables` 引入 `useMindcorePagination` / `useMindcoreRequest`（封装自 `alova/client`，与 Core 一致）

## 构建发布

```bash
# 生成生产环境产物
pnpm build

# 预览构建产物
pnpm preview
```

构建生成的 `dist` 目录产物可直接部署至 Nginx 等静态资源服务器。
