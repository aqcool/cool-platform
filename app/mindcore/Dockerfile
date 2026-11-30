FROM golang:1.25-alpine AS builder

ARG GOPROXY=https://goproxy.cn,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/mindcore
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /src/app/mindcore/bin/mindcore /app/mindcore

WORKDIR /app

EXPOSE 8400
EXPOSE 9400
VOLUME /data/conf

CMD ["./mindcore", "-conf", "/data/conf"]
