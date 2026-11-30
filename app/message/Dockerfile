FROM golang:1.25-alpine AS builder

ARG GOPROXY=https://goproxy.cn,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/message
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /src/app/message/bin/message /app/message

WORKDIR /app

EXPOSE 8500
EXPOSE 9500
VOLUME /data/conf

CMD ["./message", "-conf", "/data/conf"]
