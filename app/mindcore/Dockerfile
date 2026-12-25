FROM rust:1.89-alpine AS document-native-builder

ARG ANYDOC_GO_VERSION=v0.1.2
ARG PDF_INSPECTOR_VERSION=1.17.0

RUN apk add --no-cache build-base git

RUN git clone --depth 1 --branch ${ANYDOC_GO_VERSION} https://github.com/aqcool/anydoc-go.git /src/anydoc-go
RUN cargo build --release --locked --manifest-path /src/anydoc-go/native/Cargo.toml
RUN cargo install pdf-inspector --version ${PDF_INSPECTOR_VERSION} --locked

FROM golang:1.26-alpine AS builder

ARG GOPROXY=https://goproxy.cn|https://proxy.golang.org,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make build-base

COPY --from=document-native-builder /src/anydoc-go/native/target/release/libanydoc_go_ffi.a /usr/local/lib/libanydoc_go_ffi.a

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/mindcore
RUN CGO_ENABLED=1 CGO_LDFLAGS="-L/usr/local/lib" GOPROXY=${GOPROXY} \
    go build -ldflags "-X main.Version=${VERSION}" -o ./bin/mindcore ./cmd/mindcore

FROM alpine:3.19

RUN apk --no-cache add ca-certificates ffmpeg \
    && addgroup -S -g 10001 appgroup \
    && adduser -S -u 10001 -G appgroup appuser

COPY --from=builder /src/app/mindcore/bin/mindcore /app/mindcore
COPY --from=document-native-builder /usr/local/cargo/bin/pdf2md /usr/local/bin/pdf2md

WORKDIR /app
RUN mkdir -p /data/conf && chown -R appuser:appgroup /app /data/conf

EXPOSE 8400
EXPOSE 9400
VOLUME /data/conf

USER appuser

CMD ["./mindcore", "-conf", "/data/conf"]
