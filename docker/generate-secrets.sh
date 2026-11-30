#!/bin/bash
# 生成随机密码并创建 .env 文件

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="$SCRIPT_DIR/.env"

# 生成随机密码函数
generate_password() {
    local length=${1:-32}
    openssl rand -base64 48 | tr -d '/+=' | head -c "$length"
}

echo "生成随机密码..."

POSTGRES_PASSWORD=$(generate_password 32)
REDIS_PASSWORD=$(generate_password 32)
RUSTFS_ACCESS_KEY=$(generate_password 20)
RUSTFS_SECRET_KEY=$(generate_password 40)
QDRANT_API_KEY=$(generate_password 32)
NEO4J_PASSWORD=$(generate_password 32)
CORE_AES_KEY=$(generate_password 32)
MINDCORE_ENCRYPTION_SECRET_KEY=$(generate_password 32)
INTERNAL_JWT_SECRET=$(generate_password 32)

cat > "$ENV_FILE" << EOF
# Docker Compose 环境变量配置
# 此文件由 generate-secrets.sh 自动生成
# 警告：请勿将此文件提交到版本控制

COMPOSE_PROJECT_NAME=cool-platform

# PostgreSQL 配置
POSTGRES_USER=postgres
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
POSTGRES_DB=cool-platform

# Redis 配置
REDIS_PASSWORD=${REDIS_PASSWORD}

# RustFS (S3 兼容存储) 配置
RUSTFS_ACCESS_KEY=${RUSTFS_ACCESS_KEY}
RUSTFS_SECRET_KEY=${RUSTFS_SECRET_KEY}
STORAGE_PUBLIC_ENDPOINT=localhost:9000

# Qdrant 向量数据库配置
QDRANT_API_KEY=${QDRANT_API_KEY}

# Neo4j 图数据库配置
NEO4J_PASSWORD=${NEO4J_PASSWORD}

# Core 2FA 敏感字段落盘加密密钥（32 字节）
CORE_AES_KEY=${CORE_AES_KEY}

# MindCore 凭据加密密钥（必须为 32 字节）
MINDCORE_ENCRYPTION_SECRET_KEY=${MINDCORE_ENCRYPTION_SECRET_KEY}

# Gateway 与微服务间内部 JWT 密钥
INTERNAL_JWT_SECRET=${INTERNAL_JWT_SECRET}
EOF

chmod 600 "$ENV_FILE"

echo "已生成 $ENV_FILE"
echo ""
echo "密码摘要："
echo "  PostgreSQL:   ${POSTGRES_PASSWORD:0:8}..."
echo "  Redis:        ${REDIS_PASSWORD:0:8}..."
echo "  RustFS:       ${RUSTFS_ACCESS_KEY:0:8}... / ${RUSTFS_SECRET_KEY:0:8}..."
echo "  Qdrant:       ${QDRANT_API_KEY:0:8}..."
echo "  Neo4j:        ${NEO4J_PASSWORD:0:8}..."
echo "  MindCore Key: ${MINDCORE_ENCRYPTION_SECRET_KEY:0:8}..."
echo "  Internal JWT: ${INTERNAL_JWT_SECRET:0:8}..."
