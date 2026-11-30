#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOCKER_DIR="${ROOT_DIR}/docker"
ENV_FILE="${DOCKER_DIR}/.env"
SERVICES_DEFAULT="core mindcore message storage"

if docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE=(docker-compose)
else
  echo "docker compose or docker-compose is required" >&2
  exit 1
fi

if [[ -f "${ENV_FILE}" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "${ENV_FILE}"
  set +a
fi

IMAGE_REGISTRY="${IMAGE_REGISTRY:-${REGISTRY:-cool-platform}}"
IMAGE_TAG="${IMAGE_TAG:-${TAG:-$(git -C "${ROOT_DIR}" describe --tags --always 2>/dev/null || echo latest)}}"
GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
SERVICES="${SERVICES:-${SERVICES_DEFAULT}}"

POSTGRES_USER="${POSTGRES_USER:-postgres}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-cool-platform2025}"
POSTGRES_DB="${POSTGRES_DB:-core}"
REDIS_PASSWORD="${REDIS_PASSWORD:-123456}"
RUSTFS_ACCESS_KEY="${RUSTFS_ACCESS_KEY:-rustfsadmin}"
RUSTFS_SECRET_KEY="${RUSTFS_SECRET_KEY:-rustfsadmin}"

usage() {
  cat <<EOF
Usage: $(basename "$0") <command>

Commands:
  build      Build service images
  push       Push service images
  infra      Start infrastructure only
  config     Generate container configs only
  deploy     Start infra, create databases, generate configs, build images, run apps
  up         Generate configs and run app containers with existing images
  restart    Restart app containers
  down       Stop app containers
  down-all   Stop app containers and infrastructure
  logs       Tail app logs
  ps         Show compose status

Environment:
  IMAGE_REGISTRY=${IMAGE_REGISTRY}
  IMAGE_TAG=${IMAGE_TAG}
  SERVICES="${SERVICES}"
  GOPROXY=${GOPROXY}

Examples:
  scripts/docker-release.sh deploy
  IMAGE_REGISTRY=registry.example.com/cool IMAGE_TAG=v1.0.0 scripts/docker-release.sh build
  IMAGE_REGISTRY=registry.example.com/cool IMAGE_TAG=v1.0.0 scripts/docker-release.sh push
EOF
}

ensure_network() {
  docker network inspect cool-platform-net >/dev/null 2>&1 || docker network create cool-platform-net >/dev/null
}

compose_infra() {
  (cd "${DOCKER_DIR}" && "${COMPOSE[@]}" --env-file .env -f docker-compose.yaml "$@")
}

compose_apps() {
  (
    cd "${DOCKER_DIR}"
    IMAGE_REGISTRY="${IMAGE_REGISTRY}" IMAGE_TAG="${IMAGE_TAG}" REDIS_PASSWORD="${REDIS_PASSWORD}" \
      "${COMPOSE[@]}" --env-file .env -f docker-compose.yaml -f docker-compose.apps.yaml "$@"
  )
}

build_images() {
  for service in ${SERVICES}; do
    echo "==> Building ${IMAGE_REGISTRY}/${service}:${IMAGE_TAG}"
    docker build \
      --build-arg "GOPROXY=${GOPROXY}" \
      --build-arg "VERSION=${IMAGE_TAG}" \
      -f "${ROOT_DIR}/app/${service}/Dockerfile" \
      -t "${IMAGE_REGISTRY}/${service}:${IMAGE_TAG}" \
      "${ROOT_DIR}"
  done
}

push_images() {
  for service in ${SERVICES}; do
    echo "==> Pushing ${IMAGE_REGISTRY}/${service}:${IMAGE_TAG}"
    docker push "${IMAGE_REGISTRY}/${service}:${IMAGE_TAG}"
  done
}

start_infra() {
  ensure_network
  compose_infra up -d
}

create_databases() {
  echo "==> Ensuring application databases exist"
  for db in core mindcore message storage; do
    docker exec -e "PGPASSWORD=${POSTGRES_PASSWORD}" postgres \
      psql -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" -tc "SELECT 1 FROM pg_database WHERE datname='${db}'" \
      | grep -q 1 || docker exec -e "PGPASSWORD=${POSTGRES_PASSWORD}" postgres \
      psql -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" -c "CREATE DATABASE ${db}"
  done
}

generate_configs() {
  echo "==> Generating container configs"
  python3 - "${ROOT_DIR}" "${DOCKER_DIR}" "${POSTGRES_USER}" "${POSTGRES_PASSWORD}" "${REDIS_PASSWORD}" "${RUSTFS_ACCESS_KEY}" "${RUSTFS_SECRET_KEY}" <<'PY'
import re
import sys
from pathlib import Path

root = Path(sys.argv[1])
docker_dir = Path(sys.argv[2])
pg_user, pg_password, redis_password, rustfs_key, rustfs_secret = sys.argv[3:8]

db_names = {
    "core": "core",
    "mindcore": "mindcore",
    "message": "message",
    "storage": "storage",
}

out_root = docker_dir / "generated-configs"
out_root.mkdir(parents=True, exist_ok=True)

def set_or_insert_after(text, anchor_pattern, line):
    if re.search(rf"(?m)^\s*{re.escape(line.split(':', 1)[0])}:", text):
        key = re.escape(line.split(':', 1)[0])
        return re.sub(rf"(?m)^(\s*){key}:.*$", rf"\1{line}", text)
    return re.sub(anchor_pattern, lambda m: m.group(0) + "\n" + line, text, count=1)

for service, db_name in db_names.items():
    source = root / "app" / service / "configs" / "config.yaml"
    target_dir = out_root / service
    target_dir.mkdir(parents=True, exist_ok=True)
    text = source.read_text()

    text = re.sub(
        r"source: host=.*? sslmode=disable",
        f"source: host=postgres port=5432 user={pg_user} password={pg_password} dbname={db_name} sslmode=disable",
        text,
    )
    text = text.replace("127.0.0.1:6379", "redis:6379")
    text = text.replace("http://127.0.0.1:8080", "http://openfga:8080")
    text = text.replace("127.0.0.1:9000", "rustfs:9000")
    text = text.replace("access_key: REPLACE_ME", f"access_key: {rustfs_key}")
    text = text.replace("secret_key: REPLACE_ME", f"secret_key: {rustfs_secret}")
    text = text.replace("password: REPLACE_ME", f"password: {redis_password}")
    text = text.replace("redis_password: \"\"", f"redis_password: \"{redis_password}\"")

    if service in {"mindcore", "message"} and "  redis:\n" in text and "    password:" not in text.split("  redis:\n", 1)[1].split("\n\n", 1)[0]:
        text = re.sub(r"(  redis:\n\s+addr: redis:6379)", rf"\1\n    password: {redis_password}", text, count=1)

    (target_dir / "config.yaml").write_text(text)
PY
}

run_apps() {
  ensure_network
  generate_configs
  compose_apps up -d core mindcore message storage
}

case "${1:-deploy}" in
  build)
    build_images
    ;;
  push)
    push_images
    ;;
  infra)
    start_infra
    ;;
  config)
    generate_configs
    ;;
  deploy)
    start_infra
    create_databases
    generate_configs
    build_images
    compose_apps up -d core mindcore message storage
    ;;
  up)
    run_apps
    ;;
  restart)
    compose_apps restart core mindcore message storage
    ;;
  down)
    compose_apps stop core mindcore message storage
    compose_apps rm -f core mindcore message storage
    ;;
  down-all)
    compose_infra down
    ;;
  logs)
    compose_apps logs -f --tail=200 core mindcore message storage
    ;;
  ps)
    compose_apps ps
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    usage
    exit 1
    ;;
esac
