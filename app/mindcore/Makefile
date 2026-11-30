GOHOSTOS:=$(shell go env GOHOSTOS)
GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always)
ANYDOC_GO_DIR=$(shell go list -m -f '{{.Dir}}' github.com/aqcool/anydoc-go)
GOOS=$(shell go env GOOS)
GOARCH=$(shell go env GOARCH)
RUST_TARGET_darwin_amd64=x86_64-apple-darwin
RUST_TARGET_darwin_arm64=aarch64-apple-darwin
RUST_TARGET_linux_amd64=x86_64-unknown-linux-gnu
RUST_TARGET_linux_arm64=aarch64-unknown-linux-gnu
RUST_TARGET?=$(RUST_TARGET_$(GOOS)_$(GOARCH))
ANYDOC_TARGET_DIR=$(CURDIR)/bin/anydoc-native
ANYDOC_NATIVE_LIB_DIR=$(ANYDOC_TARGET_DIR)/$(RUST_TARGET)/release

.PHONY: init
# init env
init:
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/bufbuild/buf/cmd/buf@latest

.PHONY: api
# generate api proto
api:
	cd ../../api && buf generate && ruby scripts/filter_mindcore_openapi.rb

.PHONY: anydoc-native print-anydoc-native-lib-dir
# build the in-process anydoc-go native bridge
anydoc-native:
	CARGO_TARGET_DIR=$(ANYDOC_TARGET_DIR) cargo build --release --locked --target $(RUST_TARGET) --manifest-path $(ANYDOC_GO_DIR)/native/Cargo.toml

print-anydoc-native-lib-dir:
	@printf '%s\n' '$(ANYDOC_NATIVE_LIB_DIR)'

.PHONY: build
# build
build: anydoc-native
	mkdir -p bin/ && CGO_ENABLED=1 CGO_LDFLAGS="-L$(ANYDOC_NATIVE_LIB_DIR)" go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: generate
# generate
generate:
	go generate ./...
	go mod tidy

.PHONY: all
# generate all
all:
	make api
	make generate

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
