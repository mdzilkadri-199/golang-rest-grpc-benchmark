#!/usr/bin/env bash
set -euo pipefail

RESULTS_DIR="results"
REPEATS="${REPEATS:-5}"
DURATION="${DURATION:-30s}"
WARMUP="${WARMUP:-10s}"
mkdir -p "$RESULTS_DIR"

trim_ghz() {
  python3 - "$1" <<'PY'
import json, sys
p = sys.argv[1]
with open(p, 'r', encoding='utf-8') as f:
    d = json.load(f)
if 'details' in d:
    d['detailsStored'] = len(d.pop('details') or [])
    with open(p, 'w', encoding='utf-8') as f:
        json.dump(d, f)
PY
}

echo "Menjalankan REST vs gRPC (REPEATS=$REPEATS, WARMUP=$WARMUP, DURATION=$DURATION)..."

for PROFILE in "a" "b"; do
  if [ "$PROFILE" = "a" ]; then
    REST_URL="http://localhost:8080"
    GRPC_HOST="localhost:50051"
    GRPC_METRICS="http://localhost:8081"
  else
    REST_URL="http://localhost:8082"
    GRPC_HOST="localhost:50052"
    GRPC_METRICS="http://localhost:8083"
  fi

  for PAYLOAD in "small" "medium" "large"; do
    case "$PAYLOAD" in
      small) METHOD="benchmark.v1.BenchmarkService.GetSmall" ;;
      medium) METHOD="benchmark.v1.BenchmarkService.GetMedium" ;;
      large) METHOD="benchmark.v1.BenchmarkService.GetLarge" ;;
    esac

    for VUS in 50 200 500; do
      for RUN in $(seq 1 "$REPEATS"); do
        TAG="p${PROFILE}_${PAYLOAD}_vu${VUS}_r${RUN}"
        if [ -s "$RESULTS_DIR/grpc_${TAG}_mem.json" ] && [ -s "$RESULTS_DIR/rest_${TAG}_mem.json" ]; then
          echo ">>> Lewati $TAG (sudah lengkap)"
          continue
        fi
        echo ">>> Profil=$PROFILE | Payload=$PAYLOAD | VUs=$VUS | Run=$RUN"

        # REST warm-up + ukur
        k6 run --quiet -e BASE_URL="$REST_URL" -e PAYLOAD="$PAYLOAD" -e VUS="$VUS" -e DURATION="$WARMUP" loadtest/k6_rest.js > /dev/null
        k6 run --summary-export="$RESULTS_DIR/rest_${TAG}.json" \
          -e BASE_URL="$REST_URL" -e PAYLOAD="$PAYLOAD" -e VUS="$VUS" -e DURATION="$DURATION" \
          loadtest/k6_rest.js
        curl -s "$REST_URL/debug/memstats" > "$RESULTS_DIR/rest_${TAG}_mem.json"

        # gRPC warm-up + ukur + trim details
        ghz --insecure --proto proto/item.proto --call "$METHOD" \
          -c "$VUS" -z "$WARMUP" --connections 4 "$GRPC_HOST" > /dev/null
        ghz --insecure --proto proto/item.proto --call "$METHOD" \
          -c "$VUS" -z "$DURATION" --connections 4 --format json \
          --output "$RESULTS_DIR/grpc_${TAG}.json" "$GRPC_HOST"
        trim_ghz "$RESULTS_DIR/grpc_${TAG}.json"
        curl -s "$GRPC_METRICS/debug/memstats" > "$RESULTS_DIR/grpc_${TAG}_mem.json"
      done
    done
  done
done

echo "Selesai. Hasil tersimpan di $RESULTS_DIR/"
