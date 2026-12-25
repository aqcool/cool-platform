FROM golang:1.26-alpine AS builder

ARG GOPROXY=https://goproxy.cn|https://proxy.golang.org,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/polaris
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates \
    && adduser -D -u 10001 -h /app appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appuser /src/app/polaris/bin/polaris /app/polaris

USER appuser

EXPOSE 8300
EXPOSE 9300
VOLUME /data/conf

CMD ["./polaris", "-conf", "/data/conf"]
