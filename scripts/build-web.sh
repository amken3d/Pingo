#!/usr/bin/env bash
# Build the browser (WebAssembly) copy of Pingo into a directory, by
# default site/app, which is served at https://pin-go.app/app/.
#
#   scripts/build-web.sh [OUTDIR]
#
# Writes pingo.wasm.gz (gzipped; app/index.html unpacks it in the
# browser) and wasm_exec.js, the Go runtime glue for this Go version.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
out="${1:-$root/site/app}"
mkdir -p "$out"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cd "$root"
GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$tmp/pingo.wasm" .
gzip -9 -n -c "$tmp/pingo.wasm" > "$out/pingo.wasm.gz"

goroot="$(go env GOROOT)"
for f in "$goroot/lib/wasm/wasm_exec.js" "$goroot/misc/wasm/wasm_exec.js"; do
  if [ -f "$f" ]; then cp "$f" "$out/wasm_exec.js"; break; fi
done
[ -f "$out/wasm_exec.js" ] || { echo "wasm_exec.js not found in $goroot" >&2; exit 1; }

echo "Built $out/pingo.wasm.gz ($(du -h "$out/pingo.wasm.gz" | cut -f1)) with $(go env GOVERSION)"
