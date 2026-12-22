package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

type SmallItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int32   `json:"stock"`
	Active      bool    `json:"active"`
	UpdatedAt   string  `json:"updated_at"`
	Description string  `json:"description"`
}

type MediumResponse struct {
	Total int32       `json:"total"`
	Items []SmallItem `json:"items"`
}

type Spec struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Review struct {
	User      string `json:"user"`
	Rating    int32  `json:"rating"`
	Comment   string `json:"comment"`
	CreatedAt string `json:"created_at"`
}

type LargeItem struct {
	Base    SmallItem `json:"base"`
	Specs   []Spec    `json:"specs"`
	Reviews []Review  `json:"reviews"`
	Tags    []string  `json:"tags"`
}

type LargeResponse struct {
	Total int32       `json:"total"`
	Items []LargeItem `json:"items"`
}

var (
	smallPayload  SmallItem
	mediumPayload MediumResponse
	largePayload  LargeResponse
)

func initData() {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	smallPayload = SmallItem{
		ID:          "ITEM-0001",
		Name:        "Sensor Suhu Edge Node v2",
		Category:    "hardware",
		Price:       149000.0,
		Stock:       42,
		Active:      true,
		UpdatedAt:   now,
		Description: "Modul sensor suhu dan kelembapan untuk pemantauan komputasi edge berdaya rendah.",
	}

	items := make([]SmallItem, 25)
	for i := 0; i < 25; i++ {
		items[i] = SmallItem{
			ID:          fmt.Sprintf("ITEM-%04d", i+1),
			Name:        fmt.Sprintf("Perangkat Edge Node #%d", i+1),
			Category:    "hardware",
			Price:       float64(100000 + i*5000),
			Stock:       int32(10 + i),
			Active:      true,
			UpdatedAt:   now,
			Description: "Deskripsi ringkas produk untuk pengujian payload menengah REST vs gRPC pada Go.",
		}
	}
	mediumPayload = MediumResponse{Total: int32(len(items)), Items: items}

	largeItems := make([]LargeItem, 40)
	for i := 0; i < 40; i++ {
		specs := make([]Spec, 8)
		for j := 0; j < 8; j++ {
			specs[j] = Spec{
				Key:   fmt.Sprintf("spec_%d", j+1),
				Value: fmt.Sprintf("nilai_spesifikasi_teknis_perangkat_%d_%d", i+1, j+1),
			}
		}
		reviews := make([]Review, 6)
		for k := 0; k < 6; k++ {
			reviews[k] = Review{
				User:      fmt.Sprintf("pengguna_%d", k+1),
				Rating:    int32(3 + (k % 3)),
				Comment:   "Kinerja perangkat stabil saat dijalankan pada lingkungan kontainer dengan sumber daya CPU dan memori terbatas.",
				CreatedAt: now,
			}
		}
		largeItems[i] = LargeItem{
			Base:    items[i%len(items)],
			Specs:   specs,
			Reviews: reviews,
			Tags:    []string{"golang", "edge", "iot", "microservice", "benchmark", "rest-vs-grpc"},
		}
	}
	largePayload = LargeResponse{Total: int32(len(largeItems)), Items: largeItems}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	initData()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok", "protocol": "rest-json"})
	})
	mux.HandleFunc("/items/small", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, smallPayload)
	})
	mux.HandleFunc("/items/medium", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, mediumPayload)
	})
	mux.HandleFunc("/items/large", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, largePayload)
	})
	mux.HandleFunc("/debug/memstats", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		writeJSON(w, map[string]any{
			"alloc_mb":       float64(m.Alloc) / 1024 / 1024,
			"total_alloc_mb": float64(m.TotalAlloc) / 1024 / 1024,
			"sys_mb":         float64(m.Sys) / 1024 / 1024,
			"heap_alloc_mb":  float64(m.HeapAlloc) / 1024 / 1024,
			"heap_inuse_mb":  float64(m.HeapInuse) / 1024 / 1024,
			"num_gc":         m.NumGC,
			"pause_total_ms": float64(m.PauseTotalNs) / 1e6,
			"goroutines":     runtime.NumGoroutine(),
		})
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("REST server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
