#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${ROOT}/dist"
VERSION="${VERSION:-$(date +%Y%m%d)}"

mkdir -p "${OUT}"

echo "==> build current platform"
GOOS="${GOOS:-$(go env GOOS)}" GOARCH="${GOARCH:-$(go env GOARCH)}" \
  go build -trimpath -ldflags "-s -w" \
  -o "${OUT}/etf-value-center-${GOOS}-${GOARCH}" "${ROOT}/cmd/server"

echo "==> done: ${OUT}/etf-value-center-${GOOS}-${GOARCH}"
