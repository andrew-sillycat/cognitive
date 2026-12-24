#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
src="${CYPHERLITE_SRC:-$root/../../3RD项目/CypherLite}"
out="$root/ontology/store/cypherlite/native"
target="$(go env GOOS)_$(go env GOARCH)"
case "$target" in
  darwin_arm64|linux_arm64|linux_amd64) ;;
  *) echo "Unsupported CypherLite target: $target" >&2; exit 1 ;;
esac
[[ "$(go env CGO_ENABLED)" = 1 ]] || { echo "CypherLite requires CGO_ENABLED=1" >&2; exit 1; }
exec bash "$root/ontology/scripts/cypherlite/build.sh" "$src" "$out" "$target"
