# 代码生成

## Proto

Proto 源在 `api/proto/`，生成结果在 `api/gen/`。从目标服务目录运行：

```bash
make api
```

该命令会进入仓库的 `api/` 目录执行 Buf；MindCore 还包含自身的 OpenAPI 过滤步骤。以各服务 Makefile 为准，不使用技能中复制的 Buf 参数。

## ENT、Wire 与其他 Go 生成物

从目标服务目录运行：

```bash
make generate
```

当前 Makefile 使用 `go generate ./...` 并执行 `go mod tidy`。运行前检查工作树，因为生成命令可能改动较多文件和依赖清单。

## 操作顺序

1. 修改 Proto、ENT schema、Wire provider 或其他生成源。
2. 运行目标服务的生成命令。
3. 检查 `git diff`，确认没有无关生成漂移。
4. 格式化手写代码。
5. 运行相关测试和构建。

## 禁止事项

- 不手改 `api/gen/` 下的生成文件。
- 不手改 ENT 生成实体和 migration snapshot 来绕过 schema。
- 不手改 `wire_gen.go`。
- 不从旧文档复制生成命令；先读当前 Makefile、`api/buf.yaml` 和 `api/buf.gen.yaml`。

## 常用验证

```bash
# 在 app/<service>/
make build

# 在仓库根目录按范围测试
go test ./app/<service>/...
```
