FROM golang:1.26-alpine AS builder

ARG GOPROXY=https://goproxy.cn|https://proxy.golang.org,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/gateway
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates \
    && addgroup -S -g 10001 appuser \
    && adduser -S -u 10001 -G appuser -h /app -s /sbin/nologin appuser \
    && mkdir -p /app /data/conf \
    && chown -R appuser:appuser /app /data/conf \
    && chmod 755 /app /data/conf

COPY --from=builder --chown=appuser:appuser /src/app/gateway/bin/gateway /app/gateway
RUN chmod 755 /app/gateway

WORKDIR /app

USER appuser

EXPOSE 8080
VOLUME /data/conf

CMD ["./gateway", "-conf", "/data/conf", "-addr", "0.0.0.0:8080"]
