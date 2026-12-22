#!/usr/bin/env sh
set -eu
ROOT="$(CDPATH= cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/dist"
mkdir -p "$OUT"
export CGO_ENABLED=0
cd "$ROOT"
go test ./...
go build -trimpath -ldflags="-s -w" -o "$OUT/bridge" ./cmd/bridge
echo "Built $OUT/bridge"