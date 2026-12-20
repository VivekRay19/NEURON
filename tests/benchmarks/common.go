package benchmarks

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/storage"
	"google.golang.org/protobuf/proto"
)

func makeBenchConfig() coordinator.Config {
	return coordinator.Config{
		AuthToken:              "bench-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}
}

func makeFastBenchConfig() coordinator.Config {
	return coordinator.Config{
		AuthToken:              "bench-token",
		HeartbeatInterval:      1 * time.Second,
		LeaseDuration:          10 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 3 * time.Second,
		WorkerOfflineThreshold: 5 * time.Second,
	}
}

func openBenchDB(b *testing.B) (*storage.DB, string) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		b.Fatalf("Failed to open database: %v", err)
	}
	return db, dbPath
}

func setupBenchCoordinator(b *testing.B) *coordinator.Server {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Failed to start coordinator: %v", err)
	}
	b.Cleanup(func() {
		coord.Shutdown()
		db.Close()
		time.Sleep(50 * time.Millisecond) // Allow Windows file handle release
	})
	return coord
}

func setupFastBenchCoordinator(b *testing.B) *coordinator.Server {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Failed to start coordinator: %v", err)
	}
	b.Cleanup(func() {
		coord.Shutdown()
		db.Close()
		time.Sleep(50 * time.Millisecond) // Allow Windows file handle release
	})
	return coord
}

// startBenchCoordinator starts a fast-config coordinator and registers cleanup
// so the SQLite database is closed before b.TempDir() removes the directory.
// Without this, Windows keeps the database file open and cleanup fails.
func startBenchCoordinator(b *testing.B) *coordinator.Server {
	b.Helper()
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}
	b.Cleanup(func() {
		coord.Shutdown()
		db.Close()
		time.Sleep(50 * time.Millisecond) // Allow Windows file handle release
	})
	return coord
}

// registerBenchWorker registers a worker with enough slots for benchmarks that
// lease without submitting results immediately. LeaseTask requires a
// registered, online worker.
func registerBenchWorker(b *testing.B, coord *coordinator.Server, workerID string, slots int32) {
	b.Helper()
	response, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           workerID,
		Hostname:           "bench-host",
		CpuCores:           4,
		MaxConcurrentTasks: slots,
		AuthToken:          "bench-token",
	})
	if err != nil {
		b.Fatalf("RegisterWorker %s failed: %v", workerID, err)
	}
	if !response.Success {
		b.Fatalf("RegisterWorker %s rejected: %s", workerID, response.Message)
	}
}

func registerBenchWorkerRange(b *testing.B, coord *coordinator.Server, prefix string, count int, slots int32) {
	b.Helper()
	for i := 0; i < count; i++ {
		registerBenchWorker(b, coord, fmt.Sprintf("%s-%d", prefix, i), slots)
	}
}

func createPiPayload(samples int64) []byte {
	payload := &v1.MonteCarloPiPayload{
		Samples: samples,
		Seed:    12345,
	}
	data, _ := proto.Marshal(payload)
	return data
}

func createPiResult(pointsInside, totalSamples int64) []byte {
	result := &v1.MonteCarloPiResult{
		PointsInside: pointsInside,
		TotalSamples: totalSamples,
	}
	data, _ := proto.Marshal(result)
	return data
}


