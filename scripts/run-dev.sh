#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

ADDR="${ADDR:-:8087}"
DB="${DB:-data/etf_value_center.db}"
TZ_NAME="${TZ:-Asia/Shanghai}"

if [[ "$ADDR" == :* ]]; then
  PORT="${ADDR#:}"
else
  PORT="${ADDR##*:}"
fi
URL="http://127.0.0.1:${PORT}"

opened=0
open_browser() {
  [[ "$opened" -eq 1 ]] && return 0
  if command -v open >/dev/null 2>&1; then
    open "$URL" >/dev/null 2>&1 || true
  elif command -v xdg-open >/dev/null 2>&1; then
    xdg-open "$URL" >/dev/null 2>&1 || true
  else
    echo "ready: $URL"
    return 0
  fi
  opened=1
  echo "opened $URL"
}

cleanup() {
  if [[ -n "${server_pid:-}" ]] && kill -0 "$server_pid" 2>/dev/null; then
    kill "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "starting server on $URL …"
go run ./cmd/server -addr "$ADDR" -db "$DB" -tz "$TZ_NAME" &
server_pid=$!

for _ in $(seq 1 80); do
  if curl -fsS "$URL/api/health" >/dev/null 2>&1; then
    open_browser
    break
  fi
  if ! kill -0 "$server_pid" 2>/dev/null; then
    wait "$server_pid" || true
    exit 1
  fi
  sleep 0.2
done

if [[ "$opened" -eq 0 ]]; then
  echo "warning: server did not become ready in time; open manually: $URL" >&2
fi

wait "$server_pid"
