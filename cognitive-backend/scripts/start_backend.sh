#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

PORT="9902"
if [ "${1:-}" = "--port" ]; then
    PORT="${2:-9902}"
elif [ -n "${1:-}" ]; then
    PORT="$1"
fi

if [ "$PORT" != "9902" ]; then
    echo "[harvest] harvest-query-trace demo currently uses fixed port 9902; requested port $PORT is not supported yet." >&2
    exit 2
fi

cd "$PROJECT_DIR"

echo "[harvest] Starting backend wrapper via harvest-query-trace..."
echo "[harvest] URL: http://localhost:9902"
exec go run ./cmd/harvest-query-trace
