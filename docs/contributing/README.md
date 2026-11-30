# 贡献指南

感谢你对 Cool-Platform 的关注！本文档介绍如何参与项目贡献。

## 贡献方式

- 报告 Bug
- 提交功能建议
- 改进文档
- 提交代码 PR

## 开发流程

### 1. Fork 项目

```bash
# Fork 后克隆到本地
git clone https://github.com/YOUR_USERNAME/cool-platform.git
cd cool-platform

# 添加上游仓库
git remote add upstream https://github.com/aqcool/cool-platform.git
```

### 2. 创建分支

```bash
# 同步上游代码
git fetch upstream
git checkout main
git merge upstream/main

# 创建功能分支
git checkout -b feature/your-feature
```

### 3. 开发和测试

```bash
# 后端开发
cd app/core
go mod tidy
go test ./...

# 前端开发
cd web
pnpm install
pnpm lint
pnpm typecheck
pnpm build
```

### 4. 提交代码

```bash
git add .
git commit -m "feat: 添加新功能"
git push origin feature/your-feature
```

### 5. 创建 Pull Request

在 GitHub 上创建 PR，描述变更内容。

## 代码规范

### Go 代码规范

1. **格式化**
   ```bash
   go fmt ./...
   goimports -w .
   ```

2. **命名规范**
   - 包名：小写单词
   - 导出函数：PascalCase
   - 私有函数：camelCase

3. **注释**
   - 导出函数必须有注释
   - 注释以函数名开头

### 前端代码规范

1. **格式化**
   ```bash
   pnpm lint
   pnpm format
   ```

2. **命名规范**
   - 组件：PascalCase
   - 变量/函数：camelCase
   - 常量：UPPER_SNAKE_CASE

3. **TypeScript**
   - 所有变量和函数都有类型
   - 避免 `any` 类型

## 提交规范

使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Type

| 类型 | 说明 |
|------|------|
| feat | 新功能 |
| fix | Bug 修复 |
| docs | 文档更新 |
| style | 代码格式（不影响功能） |
| refactor | 重构 |
| test | 测试相关 |
| chore | 构建/工具相关 |

### 示例

```
feat(account): 添加批量导入功能

支持通过 Excel 文件批量导入账号

Closes #123
```

## PR 检查清单

- [ ] 代码通过 lint 检查
- [ ] 添加必要的测试
- [ ] 更新相关文档
- [ ] 提交信息符合规范
- [ ] 无合并冲突

## 行为准则

- 尊重所有贡献者
- 接受建设性批评
- 关注对社区最有利的事情

## 联系方式

- GitHub Issues: https://github.com/aqcool/cool-platform/issues
- Email: support@example.com
---

**更新时间**: 2026-05-17 03:18:00
