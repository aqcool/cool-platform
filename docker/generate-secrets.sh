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

cat > "$ENV_FILE" << EOF
# Docker Compose 环境变量配置
# 此文件由 generate-secrets.sh 自动生成
# 警告：请勿将此文件提交到版本控制

COMPOSE_PROJECT_NAME=cool-platform

# PostgreSQL 配置
POSTGRES_USER=postgres
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
POSTGRES_DB=core

# OpenFGA 数据库
OPENFGA_DATABASE=postgres

# Redis 配置
REDIS_PASSWORD=${REDIS_PASSWORD}

# RustFS (S3 兼容存储) 配置
RUSTFS_ACCESS_KEY=${RUSTFS_ACCESS_KEY}
RUSTFS_SECRET_KEY=${RUSTFS_SECRET_KEY}

# Qdrant 向量数据库配置
QDRANT_API_KEY=${QDRANT_API_KEY}
EOF

chmod 600 "$ENV_FILE"

echo "已生成 $ENV_FILE"
echo ""
echo "密码摘要："
echo "  PostgreSQL: ${POSTGRES_PASSWORD:0:8}..."
echo "  Redis:      ${REDIS_PASSWORD:0:8}..."
echo "  RustFS:     ${RUSTFS_ACCESS_KEY:0:8}... / ${RUSTFS_SECRET_KEY:0:8}..."
echo "  Qdrant:     ${QDRANT_API_KEY:0:8}..."
