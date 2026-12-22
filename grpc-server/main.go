package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"

	pb "github.com/example/rest-grpc-bench/grpc-server/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedBenchmarkServiceServer
	smallPayload  *pb.SmallItem
	mediumPayload *pb.MediumResponse
	largePayload  *pb.LargeResponse
}

func newServer() *server {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	small := &pb.SmallItem{
		Id:          "ITEM-0001",
		Name:        "Sensor Suhu Edge Node v2",
		Category:    "hardware",
		Price:       149000.0,
		Stock:       42,
		Active:      true,
		UpdatedAt:   now,
		Description: "Modul sensor suhu dan kelembapan untuk pemantauan komputasi edge berdaya rendah.",
	}

	items := make([]*pb.SmallItem, 25)
	for i := 0; i < 25; i++ {
		items[i] = &pb.SmallItem{
			Id:          fmt.Sprintf("ITEM-%04d", i+1),
			Name:        fmt.Sprintf("Perangkat Edge Node #%d", i+1),
			Category:    "hardware",
			Price:       float64(100000 + i*5000),
			Stock:       int32(10 + i),
			Active:      true,
			UpdatedAt:   now,
			Description: "Deskripsi ringkas produk untuk pengujian payload menengah REST vs gRPC pada Go.",
		}
	}
	medium := &pb.MediumResponse{Total: int32(len(items)), Items: items}

	largeItems := make([]*pb.LargeItem, 40)
	for i := 0; i < 40; i++ {
		specs := make([]*pb.Spec, 8)
		for j := 0; j < 8; j++ {
			specs[j] = &pb.Spec{
				Key:   fmt.Sprintf("spec_%d", j+1),
				Value: fmt.Sprintf("nilai_spesifikasi_teknis_perangkat_%d_%d", i+1, j+1),
			}
		}
		reviews := make([]*pb.Review, 6)
		for k := 0; k < 6; k++ {
			reviews[k] = &pb.Review{
				User:      fmt.Sprintf("pengguna_%d", k+1),
				Rating:    int32(3 + (k % 3)),
				Comment:   "Kinerja perangkat stabil saat dijalankan pada lingkungan kontainer dengan sumber daya CPU dan memori terbatas.",
				CreatedAt: now,
			}
		}
		largeItems[i] = &pb.LargeItem{
			Base:    items[i%len(items)],
			Specs:   specs,
			Reviews: reviews,
			Tags:    []string{"golang", "edge", "iot", "microservice", "benchmark", "rest-vs-grpc"},
		}
	}
	large := &pb.LargeResponse{Total: int32(len(largeItems)), Items: largeItems}

	return &server{
		smallPayload:  small,
		mediumPayload: medium,
		largePayload:  large,
	}
}

func (s *server) GetSmall(ctx context.Context, _ *pb.Empty) (*pb.SmallItem, error) {
	return s.smallPayload, nil
}

func (s *server) GetMedium(ctx context.Context, _ *pb.Empty) (*pb.MediumResponse, error) {
	return s.mediumPayload, nil
}

func (s *server) GetLarge(ctx context.Context, _ *pb.Empty) (*pb.LargeResponse, error) {
	return s.largePayload, nil
}

func startMetricsServer(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/memstats", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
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
	log.Printf("gRPC memstats listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("memstats server stopped: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}
	metricsPort := os.Getenv("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "8081"
	}

	go startMetricsServer(":" + metricsPort)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterBenchmarkServiceServer(grpcServer, newServer())
	reflection.Register(grpcServer)

	log.Printf("gRPC server listening on :%s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
