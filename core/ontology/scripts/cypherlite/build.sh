#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
src="$1"
out="$2"
target="$3"
rev=581d3b1451ca8c0e7c8dfc2b05db3d6ffc48ac50
lib=libcypherlite_ffi.a
digest=(shasum -a 256)
if command -v sha256sum >/dev/null; then digest=(sha256sum); fi
key="$(cat "$here/bridge.rs" "$here/Cargo.lock" "$here/build.sh" | "${digest[@]}" | cut -d' ' -f1)"
if [[ -s "$out/include/cypherlite.h" && -s "$out/$target/$lib" && -f "$out/$target/build-id" && "$(cat "$out/$target/build-id")" = "$key" ]]; then exit 0; fi

work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
if [[ ! -d "$src" ]]; then
  echo 'Set CYPHERLITE_SRC to a checkout of https://github.com/Epsilondelta-ai/CypherLite' >&2
  exit 1
fi
# No writes to the external checkout and no dependency on local patches.
git -C "$src" archive "$rev" Cargo.toml crates | tar -x -C "$work"
cp "$here/Cargo.lock" "$work/"
ffi="$work/crates/cypherlite-ffi"
cp "$here/bridge.rs" "$ffi/src/cognitive.rs"
printf '\nmod cognitive;\n' >> "$ffi/src/lib.rs"
(cd "$work" && cargo build --locked -p cypherlite-ffi --release --all-features)
mkdir -p "$out/include" "$out/$target"
cp "$ffi/include/cypherlite.h" "$out/include/cypherlite.h.$$"
mv "$out/include/cypherlite.h.$$" "$out/include/cypherlite.h"
cp "$work/target/release/$lib" "$out/$target/$lib.$$"
mv "$out/$target/$lib.$$" "$out/$target/$lib"
echo "$key" > "$out/$target/build-id"
