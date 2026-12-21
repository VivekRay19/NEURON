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
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// WorkerSetup handles the worker setup wizard
type WorkerSetup struct {
	manager    *SetupManager
	config     *WorkerConfig
	grpcClient v1.NexusClusterClient
	grpcConn   *grpc.ClientConn

	discoverySvc *discovery.MDNSDiscoveryService
	tlsConfig    *security.TLSConfig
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

// DiscoveredCoordinator represents a discovered coordinator
type DiscoveredCoordinator struct {
	ID      string
	Name    string
	Address string
	Port    int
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

// SetDiscoveryService sets the mDNS discovery service for coordinator discovery
func (w *WorkerSetup) SetDiscoveryService(svc *discovery.MDNSDiscoveryService) {
	w.discoverySvc = svc
}

// SetTLSConfig sets the TLS configuration for secure worker enrollment
func (w *WorkerSetup) SetTLSConfig(cfg *security.TLSConfig) {
	w.tlsConfig = cfg
}

// Run runs the worker setup wizard
func (w *WorkerSetup) Run(ctx context.Context) error {
	state := w.manager.CreateState("worker")
	if state == nil {
		return fmt.Errorf("failed to create setup state")
	}

	// Step 1: Discovery
	w.manager.UpdateStep("worker", 1, "Discovering coordinators")
	coordinators, err := w.discoverCoordinators(ctx)
	if err != nil {
		w.manager.UpdateStatus("worker", "error", "Discovery failed: "+err.Error())
		return err
	}
	if len(coordinators) > 0 {
		w.manager.SetData("worker", "discovered_coordinators", fmt.Sprintf("%d found", len(coordinators)))
	}
	w.manager.UpdateStatus("worker", "success", "Discovery complete")

	// Step 2: Connection
	w.manager.UpdateStep("worker", 2, "Connecting to coordinator")
	if err := w.connectToCoordinator(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Connected to coordinator")

	// Step 3: Authentication
	w.manager.UpdateStep("worker", 3, "Authenticating with coordinator")
	if err := w.authenticate(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Authentication successful")

	// Step 4: Resources
	w.manager.UpdateStep("worker", 4, "Configuring resources")
	if err := w.configureResources(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Resources configured")

	// Step 5: Launch worker
	w.manager.UpdateStep("worker", 5, "Launching worker")
	if err := w.launchWorker(ctx); err != nil {
		w.manager.SetError("worker", err)
		return err
	}
	w.manager.UpdateStatus("worker", "success", "Worker launched successfully")

	return nil
}

// discoverCoordinators attempts to discover coordinators via mDNS
func (w *WorkerSetup) discoverCoordinators(ctx context.Context) ([]DiscoveredCoordinator, error) {
	if w.discoverySvc == nil {
		log.Warn().Msg("mDNS discovery service not available, skipping auto-discovery")
		return []DiscoveredCoordinator{}, nil
	}

	coordinators := w.discoverySvc.GetDiscoveredCoordinators()
	result := make([]DiscoveredCoordinator, 0, len(coordinators))
	for _, c := range coordinators {
		result = append(result, DiscoveredCoordinator{
			ID:      c.ID,
			Name:    c.Name,
			Address: c.Address,
			Port:    c.Port,
		})
	}

	log.Info().Int("count", len(result)).Msg("Coordinators discovered via mDNS")
	return result, nil
}

// connectToCoordinator connects to the coordinator
func (w *WorkerSetup) connectToCoordinator(ctx context.Context) error {
	// Step 1: Try auto-discovery
	discovered, err := w.discoverCoordinators(ctx)
	if err != nil {
		log.Debug().Err(err).Msg("Auto-discovery failed")
	}

	// If we have discovered coordinators and no address is set, use the first one
	if len(w.config.CoordinatorAddress) == 0 && len(discovered) > 0 {
		first := discovered[0]
		w.config.CoordinatorIP = first.Address
		w.config.CoordinatorPort = first.Port
		w.config.CoordinatorAddress = first.Address + ":" + strconv.Itoa(first.Port)
	}

	if len(w.config.CoordinatorAddress) == 0 {
		return fmt.Errorf("no coordinator address specified and no coordinators discovered")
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

// authenticate authenticates with the coordinator using mTLS
func (w *WorkerSetup) authenticate(ctx context.Context) error {
	if w.config.AuthToken == "" {
		return fmt.Errorf("authentication token required")
	}

	// Build gRPC dial options with mTLS
	var dialOpts []grpc.DialOption
	if w.tlsConfig != nil && w.tlsConfig.Enabled {
		tlsConfig, err := w.tlsConfig.ClientTLSConfig()
		if err != nil {
			return fmt.Errorf("failed to create TLS config: %w", err)
		}
		// Set server name for certificate verification
		host, _, err := net.SplitHostPort(w.config.CoordinatorAddress)
		if err == nil {
			tlsConfig.ServerName = host
		}
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
		log.Warn().Msg("Using insecure gRPC connection - TLS not configured")
	}
	dialOpts = append(dialOpts, grpc.WithBlock())

	conn, err := grpc.DialContext(ctx, w.config.CoordinatorAddress, dialOpts...)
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

// launchWorker finalizes worker setup by saving configuration and closing
// the temporary gRPC connection used during authentication.
func (w *WorkerSetup) launchWorker(ctx context.Context) error {
	// Persist the worker configuration so it can be reused on restart
	w.manager.SetData("worker", "worker_id", w.config.WorkerID)
	w.manager.SetData("worker", "coordinator_address", w.config.CoordinatorAddress)
	w.manager.SetData("worker", "auth_token", w.config.AuthToken)
	w.manager.SetData("worker", "slots", strconv.Itoa(w.config.Slots))
	w.manager.SetData("worker", "task_types", w.config.SupportedTypes[0]) // primary task type

	log.Info().
		Str("worker_id", w.config.WorkerID).
		Str("coordinator", w.config.CoordinatorAddress).
		Msg("Worker setup complete")

	// Close gRPC connection used for setup
	if w.grpcConn != nil {
		if err := w.grpcConn.Close(); err != nil {
			log.Warn().Err(err).Msg("Failed to close setup gRPC connection")
		}
	}

	return nil
}


