# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates tzdata

# 暂时仅打包 AMD64（后续恢复 ARM 多架构构建时移除 GOARCH=amd64，并取消下方 TARGETARCH 注释）
# ARG TARGETARCH
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/yunshangshu-api ./cmd/server && \
    go build -trimpath -ldflags="-s -w" -o /out/create-admin ./cmd/create-admin

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 appuser && \
    mkdir -p /app/uploads && \
    chown -R appuser:appuser /app

ENV TZ=Asia/Shanghai \
    GIN_MODE=release \
    APP_PORT=8080 \
    UPLOAD_DIR=/app/uploads

COPY --from=builder /out/yunshangshu-api /app/yunshangshu-api
COPY --from=builder /out/create-admin /app/create-admin

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/yunshangshu-api"]
