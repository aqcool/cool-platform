VERSION=$(shell git describe --tags --always)

.PHONY: api build generate all

api:
	cd ../../api && buf generate

build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./cmd/license

generate:
	go generate ./...
	go mod tidy

all:
	make api
	make generate
