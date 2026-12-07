# AGENTS.md

- 后端结构：`app/{polaris,gateway,mindcore}/internal/{service,biz,data,server,infra}/`，跨服务共用包在 `pkg/`；Proto 在 `api/proto/`。`api/gen/`、ENT 生成代码、`wire_gen.go` 只读，由 `make api` / `make generate` 生成。
- 前端结构：`web/apps/{platform,mindcore}/src/` 与 `web/packages/{api,shared,ui}/src/`。
- 校验：`make check`、`make build-all`；前端单独检查：`cd web && pnpm -r typecheck && ./node_modules/.bin/oxlint --quiet && pnpm --filter @cool/platform build`。
- 约束：保留工作树已有未提交改动；Go 按业务聚合组织并优先复用现有 helper；管理员测试凭据 `admin` / `123456`。
