FROM golang:1.26-alpine AS builder

ARG GOPROXY=https://goproxy.cn|https://proxy.golang.org,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/license
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates \
    && adduser -D -u 10001 -h /app appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appuser /src/app/license/bin/license /app/license

USER appuser

EXPOSE 8500
EXPOSE 9500
VOLUME /data/conf

CMD ["./license", "-conf", "/data/conf"]
