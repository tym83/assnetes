#!/usr/bin/env bash
# Builds the browser labs and the handbook into one directory of static files.
#
#   marketplace/labs/build.sh engine   # the WASM module
#   marketplace/labs/build.sh test     # the engine's own tests, natively
#   marketplace/labs/build.sh site     # pages, handbook and the module into OUT
#   marketplace/labs/build.sh all      # everything
#
# OUT is where the site goes (default _output/site).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT="${OUT:-${root}/_output/site}"
WASM="${WASM:-${root}/_output/wasm}"

engine() {
  mkdir -p "${WASM}"
  (cd "${root}" && GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "${WASM}/kontora.wasm" ./marketplace/labs/kontora)
  # The loader has to be the one of the Go that built the module.
  install -m 0644 "$(cd "${root}" && go env GOROOT)/lib/wasm/wasm_exec.js" "${WASM}/wasm_exec.js"
  ls -l "${WASM}"
}

engine_test() { (cd "${root}" && go vet ./marketplace/labs/kontora && go test ./marketplace/labs/kontora); }

site() {
  [ -f "${WASM}/kontora.wasm" ] || { echo "no module in ${WASM}; run $0 engine first" >&2; exit 1; }
  (cd "${root}/marketplace/site" && go run . -root "${root}" -out "${OUT}")
  mkdir -p "${OUT}/lab"
  cp -R "${root}/marketplace/labs/web/." "${OUT}/lab/"
  cp "${WASM}/kontora.wasm" "${WASM}/wasm_exec.js" "${OUT}/lab/"
}

case "${1:-all}" in
  engine) engine ;;
  test) engine_test ;;
  site) site ;;
  all) engine_test; engine; site ;;
  *) echo "usage: $0 [engine|test|site|all]" >&2; exit 2 ;;
esac
