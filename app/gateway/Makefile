API_PROTO_FILES=$(shell find api -name *.proto)
VERSION ?= dev

.PHONY: api
# generate api proto
api:
	protoc --proto_path=./api \
 	       --go_out=paths=source_relative:./api \
	       $(API_PROTO_FILES)

.PHONY: build
# build gateway binary
build:
	mkdir -p bin/ && go build -o ./bin/gateway ./cmd/gateway/
