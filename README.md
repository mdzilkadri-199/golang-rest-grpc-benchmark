# Paket Eksperimen Komparatif REST API vs gRPC (Golang, Komputasi Terbatas)

Paket kode sumber ini merupakan implementasi langsung dari protokol eksperimen pada jurnal:
**"Analisis Komparatif Kinerja REST API dan gRPC pada Layanan Backend Berbasis Golang dalam Lingkungan Komputasi Terbatas"**.

## Struktur Direktori

- `proto/item.proto`: Skema Protocol Buffers (payload kecil, menengah, besar).
- `rest-server/`: Layanan backend REST API (`net/http` + `encoding/json`) dan endpoint `/debug/memstats`.
- `grpc-server/`: Layanan backend gRPC (`google.golang.org/grpc` + Protobuf) dan endpoint `/debug/memstats`.
- `Dockerfile.rest` & `Dockerfile.grpc`: Multi-stage Docker build (Alpine minimal).
- `docker-compose.yml`: Konfigurasi pembatasan cgroup:
  - Profil A: `1.0 vCPU`, `512 MB RAM` (`GOMEMLIMIT=460MiB`)
  - Profil B: `0.5 vCPU`, `256 MB RAM` (`GOMEMLIMIT=220MiB`)
- `loadtest/k6_rest.js`: Skrip uji beban REST menggunakan `k6`.
- `loadtest/run_ghz.sh`: Skrip uji beban gRPC menggunakan `ghz` (HTTP/2 *connection reuse*).
- `loadtest/run_all.sh`: Skrip orkestrasi matriks eksperimen (5 pengulangan per skenario).
- `analysis/analyze_results.py`: Skrip Python untuk agregasi CSV, uji Mann-Whitney U, dan *Cliff's delta*.

## Prasyarat

- Docker & Docker Compose v2
- `k6` (https://k6.io)
- `ghz` (https://ghz.sh)
- Python 3 dengan `pandas`, `numpy`, dan `scipy`

## Langkah Eksekusi

1. Bangun dan jalankan kontainer (Profil A dan B):
   ```bash
   docker compose up -d --build
   ```
2. Verifikasi layanan aktif:
   ```bash
   curl http://localhost:8080/health
   curl http://localhost:8082/health
   ```
3. Jalankan seluruh pengujian beban (default 5 pengulangan, 120 detik per skenario):
   ```bash
   chmod +x loadtest/run_ghz.sh loadtest/run_all.sh
   bash loadtest/run_all.sh
   ```
4. Untuk uji cepat (*smoke test* 1 pengulangan, durasi 15 detik):
   ```bash
   REPEATS=1 DURATION=15s bash loadtest/run_all.sh
   ```
5. Jalankan analisis statistik:
   ```bash
   python3 analysis/analyze_results.py
   ```
   Output tersimpan pada `results/summary_raw.csv` dan `results/stat_tests_p95.csv`.
6. Hentikan kontainer setelah selesai:
   ```bash
   docker compose down
   ```

## Catatan Pengukuran
Untuk merekam utilisasi CPU & RSS kontainer selama uji beban berlangsung, buka terminal terpisah dan jalankan:
```bash
docker stats --format "{{.Name}},{{.CPUPerc}},{{.MemUsage}}" >> results/docker_stats.csv
```
