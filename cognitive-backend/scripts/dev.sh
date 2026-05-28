#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_DIR"

echo "[harvest] Starting query trace workbench demo..."
echo "[harvest] URL: http://localhost:9902"
exec go run ./cmd/harvest-query-trace
