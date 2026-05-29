#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_DIR"

ADDR=":9902"
if [ "${1:-}" = "--port" ]; then
    ADDR=":${2:-9902}"
elif [ -n "${1:-}" ]; then
    ADDR=":$1"
fi

echo "[harvest] Starting cognitive-server on ${ADDR}..."
exec env HARVEST_LISTEN_ADDR="${ADDR}" go run ./cmd/cognitive-server
