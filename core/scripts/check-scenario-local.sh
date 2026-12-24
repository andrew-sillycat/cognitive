#!/usr/bin/env bash
# Exercise both HTTP handlers against the same unpublished ontology sources.
# Both hosts have the same Go module name. Never put them in one workspace.
set -euo pipefail
if [[ $# != 1 ]]; then
  echo "用法 bash scripts/check-scenario-local.sh <尽调工作台根目录>" >&2
  exit 2
fi
dd="$(cd "$1" && pwd -P)"
core="$(cd "$(dirname "$0")/.." && pwd -P)"
tmp="$(mktemp -d)"
trap 'rm -f "$tmp/go.work" "$tmp/go.work.sum" "$tmp/core.log" "$tmp/dd.log"; rmdir "$tmp"' EXIT
module=github.com/andrew-sillycat/cognitive/core/ontology/scenario

check_engine() {
  local source
  source="$(go list -mod=readonly -deps -f "{{if eq .ImportPath \"$module\"}}{{.Dir}}{{end}}" "$@")"
  [[ "$source" == "$core/ontology/scenario" ]] || {
    echo "未加载指定的共享推演源码 $source" >&2
    exit 1
  }
  echo "$PWD 使用 $source"
}

cd "$core"
export GOWORK="$core/go.work"
bash scripts/ensure-cypherlite.sh
check_engine ./cmd/cognitive
go test -count=1 ./ontology/scenario
go test -count=1 -v -run '^TestGraphReasoningCredit$' ./cmd/cognitive | tee "$tmp/core.log"
grep -Fq -- '--- PASS: TestGraphReasoningCredit/scenario_changes (' "$tmp/core.log"

(cd "$tmp" && GOWORK=off go work init "$dd" "$core/ontology")
cd "$dd"
export GOWORK="$tmp/go.work"
check_engine -tags=scenario_local ./cmd/dd-backend
go vet -mod=readonly -tags=scenario_local ./internal/server ./cmd/dd-backend
go test -mod=readonly -tags=scenario_local -count=1 -v -run '^TestWorkingCapitalDerivation$' ./internal/server | tee "$tmp/dd.log"
for dialect in sqlite supabase; do
  grep -Fq "scenario $dialect gap 800000000 → 799000000" "$tmp/dd.log"
  grep -Fq "scenario $dialect hit false → true" "$tmp/dd.log"
  for gap in 800 799; do
    grep -Fq -- "--- PASS: TestWorkingCapitalDerivation/$dialect/$gap (" "$tmp/dd.log"
  done
done
echo "一号厂房与流贷缺口的共享推演验收通过"
