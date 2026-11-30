FROM golang:1.25-alpine AS builder

ARG GOPROXY=https://goproxy.cn,direct
ARG VERSION=dev

WORKDIR /src

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY} go mod download

COPY . .

WORKDIR /src/app/atlas
RUN GOPROXY=${GOPROXY} make build VERSION=${VERSION}

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /src/app/atlas/bin/atlas /app/atlas

WORKDIR /app

EXPOSE 8000
EXPOSE 9000
VOLUME /data/conf

CMD ["./atlas", "-conf", "/data/conf"]
