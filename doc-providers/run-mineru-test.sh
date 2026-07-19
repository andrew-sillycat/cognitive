#!/bin/zsh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
PDF="${1:-$HOME/workspace/行业数据/福田智库文件清单/四、统计内参报告（2021-2026）/第38期+《福田区1-10月经济运行分析》-1.pdf}"
OUT="${2:-$ROOT/output/mineru/第38期}"
VENV="$ROOT/.venv-mineru"

if [[ ! -f "$PDF" ]]; then
  print -u2 "PDF not found: $PDF"
  exit 1
fi

mkdir -p "$OUT"
"$VENV/bin/mineru" -p "$PDF" -o "$OUT" -l ch -b pipeline -m auto
