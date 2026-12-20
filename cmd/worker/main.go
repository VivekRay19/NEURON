package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	batchtext "github.com/VivekRay19/NEURON/examples/adapters/batch-text-analysis"
	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/VivekRay19/NEURON/internal/compute/mandelbrot"
	"github.com/VivekRay19/NEURON/internal/compute/pi"
	"github.com/VivekRay19/NEURON/internal/worker"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Command line flags
	workerID := flag.String("id", "worker-1", "Unique worker ID")
	coordinatorAddr := flag.String("coordinator", "localhost:50051", "Coordinator gRPC address")
	assetServiceURL := flag.String("asset-service-url", "", "Asset service HTTP(S) URL (e.g., http://192.168.1.100:8080)")
	authToken := flag.String("auth-token", "", "Shared authentication token")
	maxConcurrentTasks := flag.Int("slots", 2, "Maximum concurrent tasks")
	heartbeatInterval := flag.Int("heartbeat-interval", 5, "Heartbeat interval in seconds")
	reconnectInitialDelay := flag.Int("reconnect-initial-delay", 1, "Initial reconnect delay in seconds")
	reconnectMaxDelay := flag.Int("reconnect-max-delay", 30, "Maximum reconnect delay in seconds")
	reconnectMultiplier := flag.Float64("reconnect-multiplier", 2.0, "Reconnect delay multiplier")
	taskTypes := flag.String("task-type", "", "Supported task types (comma-separated, empty for auto-discovery)")

	flag.Parse()

	// Configure logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// Get auth token from environment if not provided
	if *authToken == "" {
		*authToken = os.Getenv("NEURON_AUTH_TOKEN")
	}
	if *authToken == "" {
		// Backward-compatible fallback for existing installations
		*authToken = os.Getenv("NEXUS_AUTH_TOKEN")
		if *authToken != "" {
			log.Warn().Msg("NEXUS_AUTH_TOKEN is deprecated. Use NEURON_AUTH_TOKEN instead.")
		}
	}
	if *authToken == "" {
		log.Fatal().Msg("Authentication token required. Set NEURON_AUTH_TOKEN environment variable or use --auth-token flag.")
	}

	// Parse supported task types
	supportedTypes := []string{}
	for _, t := range splitAndTrim(*taskTypes, ",") {
		if t != "" {
			supportedTypes = append(supportedTypes, t)
		}
	}

	// Create compute registry
	registry := compute.DefaultRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())
	registry.Register(mandelbrot.NewMandelbrotHandler())
	// The bundled example adapter demonstrates custom task handlers. Workers
	// must be started with -task-type=batch-text-analysis-task to lease these.
	registry.Register(batchtext.NewBatchTextAnalysisTaskHandler())

	// Verify all supported types are registered - warn if not in compute registry
	// (executors handle additional task types via the execution registry)
	for _, t := range supportedTypes {
		if _, ok := registry.Get(compute.TaskType(t)); !ok {
			log.Warn().Str("task_type", t).Msg("Task type not in compute registry; executor will handle at runtime")
		}
	}

	// Create worker agent
	agent := worker.NewAgent(worker.Config{
		WorkerID:              *workerID,
		CoordinatorAddr:       *coordinatorAddr,
		AssetServiceURL:       *assetServiceURL,
		AuthToken:             *authToken,
		MaxConcurrentTasks:    *maxConcurrentTasks,
		HeartbeatInterval:     time.Duration(*heartbeatInterval) * time.Second,
		ReconnectInitialDelay: time.Duration(*reconnectInitialDelay) * time.Second,
		ReconnectMaxDelay:     time.Duration(*reconnectMaxDelay) * time.Second,
		ReconnectMultiplier:   *reconnectMultiplier,
		SupportedTaskTypes:    supportedTypes,
		Registry:              registry,
	})

	// Connect to coordinator
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info().Msg("Shutdown signal received")
		cancel()
	}()

	// Start the agent
	if err := agent.Run(ctx); err != nil {
		log.Fatal().Err(err).Msg("Worker agent failed")
	}

	log.Info().Msg("Worker stopped")
}

func splitAndTrim(s, sep string) []string {
	result := []string{}
	for _, part := range split(s, sep) {
		trimmed := trim(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func split(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	result := []string{}
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

func trim(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

