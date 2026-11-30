FROM golang:1.26-alpine AS builder

ARG GOPROXY=https://goproxy.cn,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/storage
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates \
    && addgroup -S -g 10001 appuser \
    && adduser -S -u 10001 -G appuser -h /app -s /sbin/nologin appuser \
    && mkdir -p /app /data/conf \
    && chown -R appuser:appuser /app /data/conf \
    && chmod 755 /app /data/conf

COPY --from=builder --chown=appuser:appuser /src/app/storage/bin/storage /app/storage
RUN chmod 755 /app/storage

WORKDIR /app

USER appuser

EXPOSE 8103
EXPOSE 9103
VOLUME /data/conf

CMD ["./storage", "-conf", "/data/conf"]
