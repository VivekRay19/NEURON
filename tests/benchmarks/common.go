package benchmarks

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nexus/api/nexus/v1"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/storage"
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
