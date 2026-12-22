#!/usr/bin/env bash
set -euo pipefail

HOST="${1:-localhost:50051}"
METHOD="${2:-benchmark.v1.BenchmarkService.GetSmall}"
VUS="${3:-50}"
DURATION="${4:-120s}"
OUT_FILE="${5:-results/ghz_out.json}"

mkdir -p "$(dirname "$OUT_FILE")"

# Warm-up 30s (dibuang)
ghz --insecure   --proto proto/item.proto   --call "$METHOD"   -c "$VUS"   -z 30s   --connections 4   "$HOST" > /dev/null

# Pengukuran aktual
ghz --insecure   --proto proto/item.proto   --call "$METHOD"   -c "$VUS"   -z "$DURATION"   --connections 4   --format json   --output "$OUT_FILE"   "$HOST"
