#!/bin/bash
# Local-only synthetic data. Keep both services alive until the user stops the preview.
set -euo pipefail
export PATH="$HOME/.local/bin:/opt/homebrew/bin:$PATH"
cd "$(dirname "$0")/.."
if [[ "${COGNITIVE_PREVIEW_CHILD:-}" != 1 ]]; then
  bash scripts/ensure-cypherlite.sh
  exec go run ./scripts/testdata/withsupabase bash scripts/preview-credit.command "$@"
fi
for port in 5492 5493; do
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null; then
    echo "端口 $port 已占用，请先检查已有预览。" >&2
    exit 1
  fi
done
work=$(mktemp -d "${TMPDIR:-/tmp}/ui03.XXXXXXXX")
cleanup() {
  if [[ -n ${ui:-} ]]; then kill "$ui" 2>/dev/null || true; fi
  if [[ -n ${api:-} ]]; then kill "$api" 2>/dev/null || true; fi
  rm -rf -- "$work"
}
trap cleanup EXIT
trap 'exit 130' INT TERM HUP
CGO_ENABLED=1 go build -trimpath -o "$work/server" ./cmd/cognitive
d=$(TMPDIR="$work" go run ./scripts/testdata/credit)
llm_cfg="$d/absent.yml"
if [[ "${COGNITIVE_PREVIEW_OFFLINE:-}" != 1 ]]; then
  if [[ -f "var/copilot-models.yaml" ]]; then
    llm_cfg="var/copilot-models.yaml"
  elif [[ -f "var/copilot-pangu.yaml" ]]; then
    llm_cfg="var/copilot-pangu.yaml"
  fi
fi
COGNITIVE_AUTH_MODE=disabled "$work/server" -addr=127.0.0.1:5493 -osdk-demo-tenant=synthetic-credit \
  -pipeline-artifacts="$d/pipeline" -document-extractor=disabled -llm-config="$llm_cfg" -model-pack="$d/ontology.yaml" & api=$!
cd web
VITE_CREDIT_DEMO=1 VITE_WEB_PC_MOCK_AUTH=1 COGNITIVE_LOCAL_SERVICE=http://127.0.0.1:5493 \
  node node_modules/vite/bin/vite.js --mode dev --host 127.0.0.1 --port 5492 --strictPort & ui=$!
url=http://127.0.0.1:5492
for attempt in {1..60}; do
  kill -0 "$api" "$ui" || exit 1
  if curl -fsS "$url/api/cognitive/instance-graph?depth=1" 2>/dev/null | grep -q '样例·青川制造'; then
    if grep -q 'COGNITIVE OSDK MCP' "$HOME/.dsh/profiles/desktop/cordis.patch.yml" 2>/dev/null; then
      COGNITIVE_ORIGIN="http://127.0.0.1:5493" node ../scripts/sync-dsh-desktop.mjs --install-desktop --quiet || true
    fi
    echo "隔离合成授信样例 · 非生产，按 Ctrl+C 结束。$url/#/cognitive/object-explorer"
    if [[ ${1:-} != --no-open ]]; then open "$url/#/cognitive/object-explorer"; fi
    while kill -0 "$api" "$ui"; do sleep 2; done
    exit 1
  fi
  sleep 0.5
done
echo '未能读到隔离样例，请检查服务日志。' >&2
exit 1
