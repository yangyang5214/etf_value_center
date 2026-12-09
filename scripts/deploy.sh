#!/usr/bin/env bash
set -euo pipefail

# 一键部署到 SSH config Host（默认 beer，域名 etf.fittools.cc）
# 用法: task deploy
#       DEPLOY_HOST=beer task deploy

HOST="${DEPLOY_HOST:-beer}"
REMOTE_DIR="${REMOTE_DIR:-/opt/etf-value-center}"
APP=etf-value-center
LINUX_BIN="dist/${APP}-linux-amd64"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if ! command -v rsync >/dev/null 2>&1; then
  echo "rsync is required" >&2
  exit 1
fi

if ! ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" true 2>/dev/null; then
  echo "SSH to Host '$HOST' failed (check ~/.ssh/config)" >&2
  exit 1
fi

echo "==> build linux/amd64"
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" \
  -o "./${LINUX_BIN}" ./cmd/server

if [[ ! -f "./${LINUX_BIN}" ]]; then
  echo "missing ./${LINUX_BIN}" >&2
  exit 1
fi

echo "==> ensure remote user + dirs"
ssh "$HOST" "id -u etf >/dev/null 2>&1 || useradd --system --no-create-home etf"
ssh "$HOST" "mkdir -p ${REMOTE_DIR}/data && chown -R etf:etf ${REMOTE_DIR}"

echo "==> install systemd + nginx (idempotent)"
scp deploy/etf-value-center.service "${HOST}:/etc/systemd/system/etf-value-center.service"
scp deploy/nginx_etf_fittools.conf "${HOST}:/etc/nginx/conf.d/etf.conf"
ssh "$HOST" "systemctl daemon-reload && systemctl enable etf-value-center.service"
ssh "$HOST" "nginx -t && systemctl reload nginx"

echo "==> stop etf-value-center"
ssh "$HOST" "systemctl stop etf-value-center.service || true"

echo "==> upload binary"
scp "./${LINUX_BIN}" "${HOST}:${REMOTE_DIR}/${APP}"
ssh "$HOST" "chmod +x ${REMOTE_DIR}/${APP} && chown etf:etf ${REMOTE_DIR}/${APP}"

echo "==> start etf-value-center"
ssh "$HOST" "systemctl start etf-value-center.service && systemctl --no-pager --full status etf-value-center.service | head -25"

echo "==> health check"
ssh "$HOST" 'for i in 1 2 3 4 5 6 7 8 9 10; do curl -sf http://127.0.0.1:8087/api/health && exit 0; sleep 2; done; exit 1' && echo

echo "done: https://etf.fittools.cc (${HOST}:${REMOTE_DIR})"
