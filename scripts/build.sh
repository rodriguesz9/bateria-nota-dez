#!/bin/sh
# Rebuilds the engine that the page in docs/ loads.
set -e
cd "$(dirname "$0")/.."
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o docs/bateria.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/wasm_exec.js
ls -l docs/bateria.wasm
