.PHONY: check fmt vet buf-lint test build-all web-check docker-up docker-down seed

MINDCORE_CGO_LDFLAGS ?= -L$(CURDIR)/app/mindcore/bin/anydoc-native/x86_64-apple-darwin/release

# 一键全仓库规范与回归检查（后端格式化/静态检查/Proto规范/单测/架构守卫 + 前端类型/Lint）
check: fmt-check vet buf-lint test web-check

.PHONY: buf-lint
buf-lint:
	cd api && buf lint

fmt:
	@gofmt -w app pkg

fmt-check:
	@unformatted=$$(gofmt -l app pkg); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	CGO_LDFLAGS="$(MINDCORE_CGO_LDFLAGS)" go vet ./...

test:
	CGO_LDFLAGS="$(MINDCORE_CGO_LDFLAGS)" go test -count=1 ./...

build-all:
	go build -o /dev/null ./app/polaris/cmd/polaris
	go build -o /dev/null ./app/gateway/cmd/gateway
	go build -o /dev/null ./app/license/cmd/license
	CGO_LDFLAGS="$(MINDCORE_CGO_LDFLAGS)" go build -o /dev/null ./app/mindcore/cmd/mindcore

web-check:
	cd web && pnpm -r typecheck && ./node_modules/.bin/oxlint --quiet

docker-up:
	docker compose -f docker/docker-compose.apps.yaml up -d

docker-down:
	docker compose -f docker/docker-compose.apps.yaml down

# 幂等初始化 Core 控制台应用和 Fail-Closed 端点权限（可重复执行）
seed:
	docker exec -i postgres psql -U "$${POSTGRES_USER:-postgres}" -d "$${POSTGRES_DB:-cool-platform}" -v ON_ERROR_STOP=1 $${WEB_CONSOLE_REDIRECT_URIS:+-v "console_redirect_uris=$$WEB_CONSOLE_REDIRECT_URIS"} $${WEB_MINDCORE_REDIRECT_URIS:+-v "mindcore_redirect_uris=$$WEB_MINDCORE_REDIRECT_URIS"} $${WEB_LICENSE_REDIRECT_URIS:+-v "license_redirect_uris=$$WEB_LICENSE_REDIRECT_URIS"} < scripts/seed-polaris.sql
