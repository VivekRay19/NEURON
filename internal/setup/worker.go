package setup

import (
	"context"
	"fmt"
	"net"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// WorkerSetup handles the worker setup wizard
type WorkerSetup struct {
	manager    *SetupManager
	config     *WorkerConfig
	grpcClient v1.NexusClusterClient
	grpcConn   *grpc.ClientConn
}

// WorkerConfig holds the worker configuration
type WorkerConfig struct {
	CoordinatorAddress string
	CoordinatorIP      string
	CoordinatorPort    int
	AuthToken          string
	WorkerID           string
	Slots              int
	CPUCores           int
	SupportedTypes     []string
	SaveToken          bool
}

// NewWorkerSetup creates a new worker setup wizard
func NewWorkerSetup(manager *SetupManager) *WorkerSetup {
	return &WorkerSetup{
		manager: manager,
		config: &WorkerConfig{
			CPUCores:       runtime.NumCPU(),
			Slots:          max(1, runtime.NumCPU()/2),
			SupportedTypes: []string{"monte_carlo_pi", "mandelbrot"},
		},
	}
}

// Run runs the worker setup wizard
func (w *WorkerSetup) Run(ctx context.Context) error {
	state := w.manager.CreateState("worker")
	if state == nil {
		return fmt.Errorf("failed to create setup state")
	}

	// Step 1: Connection
	w.manager.UpdateStep("worker", 1, "Connecting to coordinator")
	if err := w.connectToCoordinator(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Connected to coordinator")

	// Step 2: Authentication
	w.manager.UpdateStep("worker", 2, "Authenticating with coordinator")
	if err := w.authenticate(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Authentication successful")

	// Step 3: Resources
	w.manager.UpdateStep("worker", 3, "Configuring resources")
	if err := w.configureResources(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Resources configured")

	// Step 4: Launch worker
	w.manager.UpdateStep("worker", 4, "Launching worker")
	if err := w.launchWorker(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Worker launched successfully")

	return nil
}

// discoverCoordinators attempts to discover coordinators via mDNS
func (w *WorkerSetup) discoverCoordinators(ctx context.Context) ([]DiscoveredCoordinator, error) {
	// In real implementation, use mDNS/DNS-SD
	// For now, return empty
	return []DiscoveredCoordinator{}, nil
}

// DiscoveredCoordinator represents a discovered coordinator
type DiscoveredCoordinator struct {
	ID      string
	Name    string
	Address string
	Port    int
}

// connectToCoordinator connects to the coordinator
func (w *WorkerSetup) connectToCoordinator(ctx context.Context) error {
	// Step 1: Try auto-discovery
	_, err := w.discoverCoordinators(ctx)
	if err != nil {
		log.Debug().Err(err).Msg("Auto-discovery failed")
	}

	if len(w.config.CoordinatorAddress) == 0 {
		// In real implementation, prompt user for address
		// For now, use default
		w.config.CoordinatorIP = "127.0.0.1"
		w.config.CoordinatorPort = 50051
		w.config.CoordinatorAddress = "127.0.0.1:50051"
	}

	// Test connection
	if err := w.testConnection(ctx); err != nil {
		return fmt.Errorf("failed to connect to coordinator: %w", err)
	}

	log.Info().Str("address", w.config.CoordinatorAddress).Msg("Connected to coordinator")
	return nil
}

// testConnection tests the connection to coordinator
func (w *WorkerSetup) testConnection(ctx context.Context) error {
	// Parse address
	host, _, err := net.SplitHostPort(w.config.CoordinatorAddress)
	if err != nil {
		return fmt.Errorf("invalid coordinator address: %w", err)
	}

	// Try to connect
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(w.config.CoordinatorPort)))
	if err != nil {
		return fmt.Errorf("failed to connect to %s:%d: %w", host, w.config.CoordinatorPort, err)
	}
	conn.Close()

	log.Debug().Str("host", host).Int("port", w.config.CoordinatorPort).Msg("Connection test successful")
	return nil
}

// authenticate authenticates with the coordinator
func (w *WorkerSetup) authenticate(ctx context.Context) error {
	if w.config.AuthToken == "" {
		return fmt.Errorf("authentication token required")
	}

	// Create gRPC connection
	conn, err := grpc.DialContext(ctx, w.config.CoordinatorAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return fmt.Errorf("failed to dial coordinator: %w", err)
	}
	w.grpcConn = conn
	w.grpcClient = v1.NewNexusClusterClient(conn)

	// Call RegisterWorker RPC
	authCtx := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+w.config.AuthToken)
	resp, err := w.grpcClient.RegisterWorker(authCtx, &v1.RegisterWorkerRequest{
		WorkerId:           w.config.WorkerID,
		Hostname:           getHostname(),
		CpuCores:           int32(w.config.CPUCores),
		MaxConcurrentTasks: int32(w.config.Slots),
		AuthToken:          w.config.AuthToken,
	})
	if err != nil {
		return fmt.Errorf("registration RPC failed: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("registration rejected: %s", resp.Message)
	}

	w.config.WorkerID = resp.WorkerId
	log.Info().
		Str("worker_id", resp.WorkerId).
		Msg("Successfully registered with coordinator")
	return nil
}

func getHostname() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = fmt.Sprintf("worker-%d", time.Now().UnixNano()%1000000)
	}
	return hostname
}

// configureResources configures worker resources
func (w *WorkerSetup) configureResources(ctx context.Context) error {
	// Set defaults
	if w.config.WorkerID == "" {
		w.config.WorkerID = fmt.Sprintf("worker-%d", time.Now().UnixNano()%1000000)
	}

	if w.config.Slots <= 0 {
		w.config.Slots = max(1, runtime.NumCPU()/2)
	}

	// Validate slots
	if w.config.Slots < 1 {
		w.config.Slots = 1
	}
	if w.config.Slots > runtime.NumCPU() {
		w.config.Slots = runtime.NumCPU()
	}

	w.config.CPUCores = runtime.NumCPU()

	log.Info().
		Int("slots", w.config.Slots).
		Int("cpu_cores", w.config.CPUCores).
		Str("worker_id", w.config.WorkerID).
		Msg("Resources configured")

	return nil
}

// launchWorker launches the worker process
func (w *WorkerSetup) launchWorker(ctx context.Context) error {
	steps := []struct {
		name    string
		detail  string
		execute func() error
	}{
		{"Validate Configuration", "Checking all settings", func() error { return nil }},
		{"Connect to Coordinator", "Connecting to coordinator", w.connectStep},
		{"Authenticate", "Verifying cluster token", w.authenticateStep},
		{"Register Worker", "Registering with coordinator", w.registerStep},
		{"Start Heartbeat", "Beginning health checks", w.heartbeatStep},
		{"Ready for Tasks", "Worker ready to accept tasks", func() error { return nil }},
	}

	for _, step := range steps {
		log.Info().Str("step", step.name).Msg("Starting step")

		if err := step.execute(); err != nil {
			return fmt.Errorf("%s failed: %w", step.name, err)
		}

		log.Info().Str("step", step.name).Msg("Step completed")
		time.Sleep(100 * time.Millisecond)
	}

	// Close gRPC connection used for setup
	if w.grpcConn != nil {
		w.grpcConn.Close()
	}

	return nil
}

func (w *WorkerSetup) connectStep() error {
	// In real implementation, establish gRPC connection
	return nil
}

func (w *WorkerSetup) authenticateStep() error {
	// In real implementation, send RegisterWorker RPC with auth token
	return nil
}

func (w *WorkerSetup) registerStep() error {
	// In real implementation, complete registration
	return nil
}

func (w *WorkerSetup) heartbeatStep() error {
	// In real implementation, start heartbeat
	return nil
}


