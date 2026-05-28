#!/bin/bash
# dintal-harvest backend start script
# Called by DinTalClaw masterLoader when autoStart=true

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

PORT="${1:-8000}"
if [ "$1" = "--port" ]; then
    PORT="$2"
fi

cd "$PROJECT_DIR"

if [ ! -d ".venv" ]; then
    echo "[harvest] Creating virtual environment..."
    uv venv --python 3.11 .venv
    source .venv/bin/activate
    uv pip install -e ".[dev]"
else
    source .venv/bin/activate
fi

echo "[harvest] Starting backend on port $PORT..."
exec uvicorn src.api.main:app --host 0.0.0.0 --port "$PORT"
