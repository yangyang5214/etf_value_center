#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

targets=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
)

for t in "${targets[@]}"; do
  IFS=/ read -r os arch <<<"$t"
  echo "==> building ${os}/${arch}"
  GOOS="$os" GOARCH="$arch" "${ROOT}/scripts/build.sh"
done

echo "==> all binaries in ${ROOT}/dist"
