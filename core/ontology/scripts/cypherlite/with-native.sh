#!/usr/bin/env bash
# Use as "bash .../with-native.sh -- go test ..." or source to export flags.
set -euo pipefail

ontology_native_env() {
  local here src target out
  here="$(cd "$(dirname "$1")" && pwd)"
  target="$(go env GOOS)_$(go env GOARCH)"
  case "$target" in
    darwin_arm64|linux_arm64|linux_amd64) ;;
    *) echo "Unsupported CypherLite target: $target" >&2; return 1 ;;
  esac
  [[ "$(go env CGO_ENABLED)" = 1 ]] || { echo "CypherLite requires CGO_ENABLED=1" >&2; return 1; }
  src="${CYPHERLITE_SRC:-}"
  out="${CYPHERLITE_OUT:-$PWD/.build/cypherlite}"
  bash "$here/build.sh" "$src" "$out" "$target"
  out="$(cd "$out" && pwd)"
  export GOFLAGS="${GOFLAGS:+$GOFLAGS }-tags=cypherlite_external"
  export CGO_CPPFLAGS="\"-I$out/include\"${CGO_CPPFLAGS:+ $CGO_CPPFLAGS}"
  export CGO_LDFLAGS="\"-L$out/$target\"${CGO_LDFLAGS:+ $CGO_LDFLAGS}"
}

ontology_native_env "${BASH_SOURCE[0]}"
if [[ "${BASH_SOURCE[0]}" == "$0" && $# -gt 0 ]]; then
  if [[ "$1" == -- ]]; then shift; fi
  exec "$@"
fi
