# Langfuse 可选自部署

这不是一套重复的基础设施。长期运行的新增容器只有 Langfuse Web、Worker 和 Langfuse v4 必需的 ClickHouse；PostgreSQL、Redis、RustFS 直接复用 Cool Platform 已有实例。

| 能力 | 使用方式 |
| --- | --- |
| PostgreSQL | 复用 `postgres:5432` 及项目 PostgreSQL 用户；初始化 SQL 创建业务库和迁移 shadow 库 |
| Redis | 复用 `redis:6379`，默认使用逻辑库 1 |
| 对象存储 | 复用 RustFS 的 `cool-platform-storage` bucket，使用 `langfuse/*` 前缀 |
| ClickHouse | 项目原本没有，但 Langfuse v4 强制需要，因此作为唯一新增中间件 |

## 启动

先确保项目基础设施和外部网络已启动：

```bash
cd docker
docker network inspect cool-platform-net >/dev/null 2>&1 || docker network create cool-platform-net
docker compose up -d postgres redis rustfs
```

复制环境文件，并将其中 4 个空密钥填好。每个密钥只生成一次，之后持续复用：

```bash
cp langfuse/.env.example langfuse/.env
openssl rand -hex 32
```

如果现有 PostgreSQL、Redis 或 RustFS 已修改默认密码，也要把 `langfuse/.env` 顶部对应连接信息改成实际值。已有 PostgreSQL 数据目录不会自动重新执行初始化 SQL，因此先显式补齐逻辑数据库，然后校验并启动：

```bash
docker compose -f docker-compose.yaml exec -T \
  postgres sh -c 'psql --username "$POSTGRES_USER" --dbname postgres --set=ON_ERROR_STOP=1' \
  < postgres/initdb/20-init-databases.sql
docker compose --env-file langfuse/.env -f langfuse/docker-compose.yaml config --quiet
docker compose --env-file langfuse/.env -f langfuse/docker-compose.yaml up -d --wait --wait-timeout 300
```

打开 <http://localhost:3001>。健康检查：

```bash
curl -fsS 'http://127.0.0.1:3001/api/public/health?failIfDatabaseUnavailable=true'
```

## 停止与删除

这个 Compose 使用独立项目名，停止它不会停止 Cool Platform 的共享中间件：

```bash
docker compose --env-file langfuse/.env -f langfuse/docker-compose.yaml down
```

不要附加 `-v`，否则会删除 ClickHouse 中的 Langfuse trace 数据。PostgreSQL 数据库和 RustFS 对象仍在共享基础设施中，需要按各自的备份策略处理。

## 注意事项

- Web 默认绑定 `127.0.0.1:3001`。生产环境应放在 HTTPS 反向代理后，并把 `LANGFUSE_NEXTAUTH_URL` 改为实际公网 URL。
- 事件写入只走 Docker 内部的 `http://rustfs:9000`。媒体预签名 URL 默认走现有 Gateway `http://localhost:8080/cool-platform-storage/*`；远程部署时必须把 `LANGFUSE_S3_EXTERNAL_ENDPOINT` 改为 SDK 和浏览器可访问的 Gateway origin。
- RustFS 是 S3 兼容实现，但不是 Langfuse 官方重点验证的存储后端，上线前应真实验证事件写入、媒体上传、读取与删除。
- `LANGFUSE_AUTH_DISABLE_SIGNUP` 初始保持 `false`；创建管理员后，生产环境可改为 `true`。
- Docker Compose 适合单机和低规模部署，不提供高可用或自动备份。

当前版本依据：

- [Langfuse v4.22.0 官方 Compose](https://github.com/langfuse/langfuse/blob/v4.22.0/docker-compose.yml)
- [Langfuse Docker Compose 部署说明](https://langfuse.com/self-hosting/deployment/docker-compose)
- [Langfuse Redis 要求](https://langfuse.com/self-hosting/deployment/infrastructure/cache)
- [Langfuse S3/Blob Storage 配置](https://langfuse.com/self-hosting/deployment/infrastructure/blobstorage)
