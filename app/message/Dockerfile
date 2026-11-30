FROM golang:1.26-alpine AS builder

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

RUN apk --no-cache add ca-certificates && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /src/app/message/bin/message /app/message

WORKDIR /app
RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8500
VOLUME /data/conf

CMD ["./message", "-conf", "/data/conf"]
