package worker

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	blenderadapter "github.com/VivekRay19/NEURON/examples/adapters/blender"
	ffmpegadapter "github.com/VivekRay19/NEURON/examples/adapters/ffmpeg"
	pythonadapter "github.com/VivekRay19/NEURON/examples/adapters/python"
	"github.com/VivekRay19/NEURON/internal/execution"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// Agent represents a worker agent that connects to the coordinator.
type Agent struct {
	config              Config
	conn                *grpc.ClientConn
	client              v1.NexusClusterClient
	executionRegistry   *execution.ExecutorRegistry
	heartbeat           *Heartbeat
	assetCache          *adapter.AssetCache
	assetManager        *WorkerAssetManager
	circuitBreakers     *execution.CircuitBreakerRegistry
	mu                  sync.Mutex
	reconnectMu         sync.Mutex
	running             bool
	activeTasks         map[string]*ActiveTask
	activeLeases        map[string]*ActiveLease
	slotsAvailable      int32
	hostname            string
	selectionHistory    map[string]*RuntimeSelectionRecord
	selectionHistoryMu  sync.Mutex
	performanceTracker  *PerformanceTracker
}

// ActiveTask represents a currently executing task.
type ActiveTask struct {
	TaskID         string
	LeaseID        string
	JobID          string
	TaskType       string
	Payload        []byte
	CheckpointData []byte
	CheckpointSeq  int64
	StartedAt      time.Time
	Cancel         context.CancelFunc
}

// ActiveLease represents an active lease.
type ActiveLease struct {
	LeaseID   string
	TaskID    string
	ExpiresAt time.Time
	RenewedAt time.Time
}

// NewAgent creates a new worker agent.
func NewAgent(config Config) *Agent {
	return NewAgentWithExecutorRegistry(config, nil)
}

// NewAgentWithExecutorRegistry creates a new worker agent with a custom executor registry.
// If executorRegistry is nil, a default registry with standard executors is created.
func NewAgentWithExecutorRegistry(config Config, executorRegistry *execution.ExecutorRegistry) *Agent {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = fmt.Sprintf("worker-%d", rand.Int64())
	}

	// Discover runtime capabilities if not provided (for registration metadata)
	if len(config.RuntimeCapabilities) == 0 {
		config.RuntimeCapabilities = discoverRuntimeCapabilities()
	}

	var executionRegistry *execution.ExecutorRegistry
	if executorRegistry != nil {
		executionRegistry = executorRegistry
	} else {
		// Create execution registry with Go executor
		executionRegistry = execution.NewExecutorRegistry()
		goExecutor := execution.NewGoExecutor(config.Registry)
		if err := executionRegistry.Register(goExecutor); err != nil {
			// Log error but continue - we can still run legacy tasks
			fmt.Printf("Warning: failed to register Go executor: %v\n", err)
		}

		// Register Blender executor
		blenderExecutor := execution.NewBlenderExecutor()
		if err := executionRegistry.Register(blenderExecutor); err != nil {
			fmt.Printf("Warning: failed to register Blender executor: %v\n", err)
		}

		// Register FFmpeg executor
		ffmpegExecutor := execution.NewFFmpegExecutor()
		if err := executionRegistry.Register(ffmpegExecutor); err != nil {
			fmt.Printf("Warning: failed to register FFmpeg executor: %v\n", err)
		}

		// Register Python executor
		pythonExecutor := execution.NewPythonExecutor()
		if err := executionRegistry.Register(pythonExecutor); err != nil {
			fmt.Printf("Warning: failed to register Python executor: %v\n", err)
		}

		// Register Rust executor (M23) - only if Rust runtime is available
		if _, err := execution.FindRustExecutable(); err == nil {
			rustExecutor := execution.NewRustExecutor()
			if err := executionRegistry.Register(rustExecutor); err != nil {
				fmt.Printf("Warning: failed to register Rust executor: %v\n", err)
			}
		}
	}

	// Initialize circuit breaker registry
	circuitBreakers := execution.NewCircuitBreakerRegistry()
	performanceTracker := NewPerformanceTracker()

	// Compute effective supported task types:
	// - Start with all task types supported by registered executors
	// - Filter by discovered runtime capabilities (intersection)
	// - Apply user restrictions if provided (intersection)
	executorSupportedTypes := executionRegistry.SupportedTaskTypes()
	runtimeSupportedTypes := getRuntimeSupportedTaskTypes(config.RuntimeCapabilities)

	// Intersection of executor-supported and runtime-supported
	runtimeTypeSet := make(map[string]bool)
	for _, t := range runtimeSupportedTypes {
		runtimeTypeSet[t] = true
	}

	executorAndRuntimeTypes := []string{}
	for _, t := range executorSupportedTypes {
		if runtimeTypeSet[t] {
			executorAndRuntimeTypes = append(executorAndRuntimeTypes, t)
		}
	}

	// Apply user restrictions if provided
	effectiveSupportedTypes := executorAndRuntimeTypes
	if len(config.SupportedTaskTypes) > 0 {
		// User provided explicit task types - use as restriction (intersection)
		userTypes := make(map[string]bool)
		for _, t := range config.SupportedTaskTypes {
			userTypes[t] = true
		}
		filtered := []string{}
		for _, t := range executorAndRuntimeTypes {
			if userTypes[t] {
				filtered = append(filtered, t)
			}
		}
		effectiveSupportedTypes = filtered
	} else {
		effectiveSupportedTypes = executorAndRuntimeTypes
	}

	// Update config with effective supported task types for registration and leasing
	config.SupportedTaskTypes = effectiveSupportedTypes

	// Create asset cache for input artifact caching
	cacheDir := filepath.Join(os.TempDir(), "neuron-asset-cache")
	assetCache, err := adapter.NewAssetCache(cacheDir, adapter.WithMaxAssetSize(10<<30))
	if err != nil {
		fmt.Printf("Warning: failed to create asset cache: %v\n", err)
	}

	// Determine asset service URL
	assetServiceURL := config.AssetServiceURL
	if assetServiceURL == "" {
		// Fallback: construct from coordinator address (replace gRPC port with HTTP port)
		// This is a best-effort fallback; explicit config is preferred
		assetServiceURL = config.CoordinatorAddr
		if strings.Contains(assetServiceURL, ":50051") {
			assetServiceURL = strings.Replace(assetServiceURL, ":50051", ":8080", 1)
		}
		// Add http scheme if missing
		if !strings.HasPrefix(assetServiceURL, "http://") && !strings.HasPrefix(assetServiceURL, "https://") {
			assetServiceURL = "http://" + assetServiceURL
		}
	}

	// Create asset manager for coordinator transfers
	tlsConfig := &TLSConfig{
		CertFile: config.TLSCertFile,
		KeyFile:  config.TLSKeyFile,
		CAFile:   config.TLSCAFile,
	}
	assetManager := NewWorkerAssetManager(assetServiceURL, config.AuthToken, tlsConfig, assetCache)

	return &Agent{
		config:              config,
		executionRegistry:   executionRegistry,
		assetCache:          assetCache,
		assetManager:        assetManager,
		circuitBreakers:     circuitBreakers,
		activeTasks:         make(map[string]*ActiveTask),
		activeLeases:        make(map[string]*ActiveLease),
		slotsAvailable:      int32(config.MaxConcurrentTasks),
		hostname:            hostname,
		selectionHistory:    make(map[string]*RuntimeSelectionRecord),
		performanceTracker:  performanceTracker,
	}
}

// getRuntimeSupportedTaskTypes extracts all supported task types from discovered runtime capabilities.
func getRuntimeSupportedTaskTypes(caps []RuntimeCapabilityConfig) []string {
	typeSet := make(map[string]bool)
	for _, rc := range caps {
		for _, t := range rc.SupportedTaskTypes {
			typeSet[t] = true
		}
	}
	types := make([]string, 0, len(typeSet))
	for t := range typeSet {
		types = append(types, t)
	}
	return types
}

// Run starts the worker agent and runs until the context is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	if err := a.connectWithRetry(ctx); err != nil {
		return err
	}
	defer a.close()

	if err := a.registerWithRetry(ctx); err != nil {
		return err
	}

	a.heartbeat = NewHeartbeat(a)
	go a.heartbeat.Run(ctx)
	go a.taskRequestLoop(ctx)

	<-ctx.Done()

	log.Info().Msg("Shutting down worker...")
	a.shutdown(ctx)
	return nil
}

// connectWithRetry retries the initial connection until the coordinator is
// reachable or the context is cancelled.
func (a *Agent) connectWithRetry(ctx context.Context) error {
	delay := a.config.ReconnectInitialDelay
	if delay <= 0 {
		delay = time.Second
	}
	for {
		if err := a.connect(ctx); err == nil {
			return nil
		} else {
			log.Warn().Err(err).Dur("retry_in", delay).Msg("Coordinator not reachable")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = nextDelay(delay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
	}
}

// registerWithRetry retries registration until it succeeds or the context is
// cancelled.
func (a *Agent) registerWithRetry(ctx context.Context) error {
	delay := a.config.ReconnectInitialDelay
	if delay <= 0 {
		delay = time.Second
	}
	for {
		if err := a.register(ctx); err == nil {
			return nil
		} else {
			log.Warn().Err(err).Dur("retry_in", delay).Msg("Registration failed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = nextDelay(delay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
	}
}

// connect establishes a gRPC connection to the coordinator.
func (a *Agent) connect(ctx context.Context) error {
	// Load TLS config if needed
	if a.config.TLSCertFile != "" && a.config.TLSKeyFile != "" {
		if err := a.config.LoadTLSConfig(); err != nil {
			return fmt.Errorf("load TLS config: %w", err)
		}
	}

	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	token := a.config.AuthToken
	if a.config.Credential != "" {
		token = a.config.Credential
	}
	dialCtx = metadata.AppendToOutgoingContext(dialCtx, "authorization", "Bearer "+token)

	opts := a.config.GetDialOptions()
	opts = append(opts, grpc.WithBlock())

	conn, err := grpc.DialContext(dialCtx, a.config.CoordinatorAddr, opts...)
	if err != nil {
		return err
	}

	a.mu.Lock()
	oldConn := a.conn
	a.conn = conn
	a.client = v1.NewNexusClusterClient(conn)
	a.mu.Unlock()

	if oldConn != nil {
		_ = oldConn.Close()
	}

	log.Info().Str("address", a.config.CoordinatorAddr).Msg("Connected to coordinator")
	return nil
}

// getClient returns the current client under the agent lock.
func (a *Agent) getClient() (v1.NexusClusterClient, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, errors.New("not connected to coordinator")
	}
	return a.client, nil
}

// authContext returns a context with the auth token in metadata.
// Uses per-worker credential if available, otherwise falls back to shared AuthToken.
func (a *Agent) authContext(ctx context.Context) context.Context {
	token := a.config.AuthToken
	if a.config.Credential != "" {
		token = a.config.Credential
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

// ReportRuntimeTelemetry sends runtime execution telemetry to the coordinator.
func (a *Agent) ReportRuntimeTelemetry(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}

	// Collect circuit breaker states
	cbInfos := a.circuitBreakers.GetAllInfos()
	cbStates := make(map[string]string)
	for name, info := range cbInfos {
		cbStates[name] = info.State
	}

	// Get all runtime IDs from performance tracker
	runtimeIDs := a.performanceTracker.GetAllRuntimeIDs()

	// Build per-runtime telemetry records
	var records []*v1.RuntimeTelemetryRecord
	for _, runtimeID := range runtimeIDs {
		stats := a.performanceTracker.GetRuntimeStats(runtimeID)

		// Find the language and version for this runtime from the agent's runtime capabilities
		language := ""
		runtimeVersion := ""
		implVersion := ""
		runtimeName := runtimeID
		for _, rc := range a.config.RuntimeCapabilities {
			if rc.RuntimeID == runtimeID {
				language = rc.Language
				runtimeVersion = rc.RuntimeVersion
				implVersion = rc.RuntimeVersion
				runtimeName = rc.RuntimeID
				break
			}
		}

		cbState := "closed"
		if cbInfo, ok := cbInfos[runtimeID]; ok {
			cbState = cbInfo.State
		}

		records = append(records, &v1.RuntimeTelemetryRecord{
			RuntimeId:               runtimeID,
			RuntimeName:             runtimeName,
			Language:                language,
			RuntimeVersion:          runtimeVersion,
			ImplementationVersion:   implVersion,
			RuntimeHealth:           stats.health(),
			CircuitBreakerState:     cbState,
			SupportedWorkloadTypes:  stats.supportedWorkloadTypes(a.config.RuntimeCapabilities, runtimeID),
			RecentExecutionCount:    int32(stats.TotalExecutions),
			RecentFailureCount:      int32(stats.FailedExecutions),
			AverageExecutionMs:      int32(stats.AverageExecutionMs),
			LastSuccessfulExecution: func() int64 {
				if stats.LastSuccessfulExecution != nil {
					return *stats.LastSuccessfulExecution
				}
				return 0
			}(),
			LastFailure: func() int64 {
				if stats.LastFailure != nil {
					return *stats.LastFailure
				}
				return 0
			}(),
			Timestamp: time.Now().UnixMilli(),
		})
	}

	// If no runtime stats exist yet, send a single record with zero values
	if len(records) == 0 {
		records = append(records, &v1.RuntimeTelemetryRecord{
			RuntimeId:               "",
			RuntimeName:             "",
			Language:                "",
			RuntimeHealth:           "unknown",
			CircuitBreakerState:     "unknown",
			RecentExecutionCount:    0,
			RecentFailureCount:      0,
			AverageExecutionMs:      0,
			Timestamp:               time.Now().UnixMilli(),
		})
	}

	_, err = client.ReportRuntimeTelemetry(a.authContext(ctx), &v1.ReportRuntimeTelemetryRequest{
		WorkerId:               a.config.WorkerID,
		RuntimeTelemetryRecords: records,
	})

	return err
}

// health returns a health status string based on execution stats.
func (s *RuntimeStats) health() string {
	if s.TotalExecutions == 0 {
		return "unknown"
	}
	if s.FailedExecutions == 0 {
		return "healthy"
	}
	failureRate := float64(s.FailedExecutions) / float64(s.TotalExecutions)
	if failureRate < 0.1 {
		return "healthy"
	}
	if failureRate < 0.5 {
		return "degraded"
	}
	return "unavailable"
}

// supportedWorkloadTypes returns the supported workload types for a runtime
// from the agent's runtime capabilities config.
func (s *RuntimeStats) supportedWorkloadTypes(caps []RuntimeCapabilityConfig, runtimeID string) []string {
	for _, rc := range caps {
		if rc.RuntimeID == runtimeID {
			return rc.SupportedTaskTypes
		}
	}
	return nil
}

// register registers the worker with the coordinator.
func (a *Agent) register(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}
	authCtx := a.authContext(ctx)

	// Discover GPUs
	gpus := discoverGPUs()

	// Build runtime capabilities from config (M19+)
	var runtimeCaps []*v1.RuntimeCapability
	for _, rc := range a.config.RuntimeCapabilities {
		runtimeCaps = append(runtimeCaps, &v1.RuntimeCapability{
			RuntimeId:          rc.RuntimeID,
			Language:           rc.Language,
			RuntimeVersion:     rc.RuntimeVersion,
			ProtocolVersion:    rc.ProtocolVersion,
			SupportedTaskTypes: rc.SupportedTaskTypes,
			ExecutionCapabilities: func() []*v1.ExecutionCapability {
				var caps []*v1.ExecutionCapability
				for _, ec := range rc.ExecutionCapabilities {
					caps = append(caps, &v1.ExecutionCapability{
						CapabilityId: ec.CapabilityID,
						Description:  ec.Description,
					})
				}
				return caps
			}(),
			SupportedOs:   rc.SupportedOS,
			SupportedArch: rc.SupportedArch,
			Resources: &v1.ResourceInfo{
				CpuCores:           int32(runtime.NumCPU()),
				MemoryBytes:        getTotalMemoryBytes(),
				DiskBytes:          getTotalDiskBytes(),
				MaxConcurrentTasks: int32(a.config.MaxConcurrentTasks),
			},
			CheckpointFeatures: &v1.CheckpointFeatures{
				SupportsCheckpoint: rc.CheckpointFeatures.SupportsCheckpoint,
				MaxCheckpointBytes: rc.CheckpointFeatures.MaxCheckpointBytes,
				CheckpointFormats:  rc.CheckpointFeatures.CheckpointFormats,
			},
			Available: rc.Available,
			Metadata: func() []*v1.RuntimeMetadata {
				var md []*v1.RuntimeMetadata
				for k, v := range rc.Metadata {
					md = append(md, &v1.RuntimeMetadata{Key: k, Value: v})
				}
				return md
			}(),
		})
	}

	resp, err := client.RegisterWorker(authCtx, &v1.RegisterWorkerRequest{
		WorkerId:               a.config.WorkerID,
		Hostname:               a.hostname,
		CpuCores:               int32(runtime.NumCPU()),
		MaxConcurrentTasks:     int32(a.config.MaxConcurrentTasks),
		AuthToken:              a.config.AuthToken,
		TotalMemoryBytes:       getTotalMemoryBytes(),
		TotalDiskBytes:         getTotalDiskBytes(),
		Os:                     runtime.GOOS,
		Arch:                   runtime.GOARCH,
		Gpus:                   gpus,
		SupportedWorkloadTypes: a.config.SupportedTaskTypes,
		RuntimeCapabilities:    runtimeCaps,
	})
	if err != nil {
		return err
	}

	if !resp.Success {
		return fmt.Errorf("registration rejected: %s", resp.Message)
	}

	// Store per-worker credential for subsequent requests
	if resp.Credential != "" {
		a.config.Credential = resp.Credential
		// Update asset manager with new credential
		if a.assetManager != nil {
			a.assetManager.SetCredential(resp.Credential)
		}
		log.Info().Str("worker_id", resp.WorkerId).Msg("Received per-worker credential")
	}

	log.Info().
		Str("worker_id", resp.WorkerId).
		Msg("Successfully registered with coordinator")
	return nil
}

// getTotalMemoryBytes returns the total system memory in bytes.
func getTotalMemoryBytes() int64 {
	// Use gopsutil to get real memory info
	// For now, try to read from /proc/meminfo on Linux or use OS APIs
	// This is a best-effort implementation; if unavailable, return 0 to indicate unknown
	return getSystemMemoryBytes()
}

// getTotalDiskBytes returns the total disk space in bytes for the working directory.
func getTotalDiskBytes() int64 {
	// Get disk space for current working directory
	return getDiskSpaceBytes(".")
}

// getAvailableMemoryBytes returns the available system memory in bytes.
func getAvailableMemoryBytes() int64 {
	return getSystemAvailableMemoryBytes()
}

// getAvailableDiskBytes returns the available disk space in bytes for the working directory.
func getAvailableDiskBytes() int64 {
	return getDiskAvailableSpaceBytes(".")
}

// discoverRuntimeCapabilities discovers available runtimes and builds capability configs.
func discoverRuntimeCapabilities() []RuntimeCapabilityConfig {
	var caps []RuntimeCapabilityConfig

	// Discover Blender
	if blenderPath, err := blenderadapter.FindBlenderExecutable(); err == nil {
		version, _ := blenderadapter.GetBlenderVersion(blenderPath)
		devices, _ := blenderadapter.DetectBlenderDevices(blenderPath)
		caps = append(caps, RuntimeCapabilityConfig{
			RuntimeID:          "blender",
			Language:           "python", // Blender uses Python API
			RuntimeVersion:     version,
			ProtocolVersion:    "1",
			SupportedTaskTypes: []string{"blender_render_frame"},
			ExecutionCapabilities: []ExecutionCapabilityConfig{
				{CapabilityID: "blender_render", Description: "Blender frame-based rendering"},
				{CapabilityID: "cycles", Description: "Cycles render engine"},
				{CapabilityID: "eevee", Description: "Eevee render engine"},
			},
			SupportedOS:        []string{"windows", "linux", "darwin"},
			SupportedArch:      []string{"amd64"},
			MaxConcurrentTasks: 1,
			CheckpointFeatures: CheckpointFeaturesConfig{
				SupportsCheckpoint: false,
			},
			Available: true,
			Metadata: map[string]string{
				"executable_path":   blenderPath,
				"available_devices": strings.Join(devices, ","),
				"supports_gpu":      fmt.Sprintf("%v", hasGPUDevice(devices)),
			},
		})
	}

	// Discover FFmpeg
	if ffmpegPath, err := ffmpegadapter.FindFFmpegExecutable(); err == nil {
		ffprobePath, _ := ffmpegadapter.FindFFprobeExecutable()
		version, _ := ffmpegadapter.GetFFmpegVersion(ffmpegPath)
		ffprobeVersion, _ := ffmpegadapter.GetFFprobeVersion(ffprobePath)
		encoders, _ := ffmpegadapter.GetAvailableEncoders(ffmpegPath)
		decoders, _ := ffmpegadapter.GetAvailableDecoders(ffmpegPath)
		filters, _ := ffmpegadapter.GetAvailableFilters(ffmpegPath)
		hwAccel, _ := ffmpegadapter.GetHardwareAcceleration(ffmpegPath)

		caps = append(caps, RuntimeCapabilityConfig{
			RuntimeID:          "ffmpeg",
			Language:           "native",
			RuntimeVersion:     version,
			ProtocolVersion:    "1",
			SupportedTaskTypes: []string{"ffmpeg_transcode", "ffmpeg_video_segment", "ffmpeg_audio_process", "ffmpeg_probe"},
			ExecutionCapabilities: []ExecutionCapabilityConfig{
				{CapabilityID: "ffmpeg_transcode", Description: "Video/audio transcoding"},
				{CapabilityID: "ffmpeg_video_segment", Description: "Video segment processing"},
				{CapabilityID: "ffmpeg_audio_process", Description: "Audio processing"},
				{CapabilityID: "ffmpeg_probe", Description: "Media inspection"},
			},
			SupportedOS:        []string{"windows", "linux", "darwin"},
			SupportedArch:      []string{"amd64", "arm64"},
			MaxConcurrentTasks: 2,
			CheckpointFeatures: CheckpointFeaturesConfig{
				SupportsCheckpoint: false,
			},
			Available: true,
			Metadata: map[string]string{
				"ffmpeg_path":     ffmpegPath,
				"ffprobe_path":    ffprobePath,
				"ffmpeg_version":  version,
				"ffprobe_version": ffprobeVersion,
				"encoders":        strings.Join(encoders, ","),
				"decoders":        strings.Join(decoders, ","),
				"filters":         strings.Join(filters, ","),
				"hw_acceleration": strings.Join(hwAccel, ","),
				"has_nvenc":       fmt.Sprintf("%v", hasEncoder(encoders, "nvenc")),
				"has_qsv":         fmt.Sprintf("%v", hasEncoder(encoders, "qsv")),
				"has_vaapi":       fmt.Sprintf("%v", hasEncoder(encoders, "vaapi")),
			},
		})
	}

	// Discover Python
	if pythonPath, err := pythonadapter.FindPythonExecutable(); err == nil {
		version, _ := pythonadapter.GetPythonVersion(pythonPath)
		impl, _ := pythonadapter.GetPythonImplementation(pythonPath)
		arch, _ := pythonadapter.GetPythonArch(pythonPath)
		packages, _ := pythonadapter.GetInstalledPackages(pythonPath)
		frameworks := pythonadapter.DetectFrameworks(pythonPath, packages)
		hwCaps := pythonadapter.DetectHardwareCapabilities(pythonPath, frameworks)

		// Determine supported task types based on available frameworks
		supportedTypes := []string{"python_script", "python_batch"}
		if _, ok := frameworks["torch"]; ok {
			supportedTypes = append(supportedTypes, "python_ai_inference", "python_ai_inference_distributed", "python_ml_train")
		}
		if _, ok := frameworks["tensorflow"]; ok {
			supportedTypes = append(supportedTypes, "python_ai_inference", "python_ai_inference_distributed", "python_ml_train")
		}
		if _, ok := frameworks["onnxruntime"]; ok {
			supportedTypes = append(supportedTypes, "python_ai_inference", "python_ai_inference_distributed")
		}
		if _, ok := frameworks["numpy"]; ok || len(packages) > 0 {
			supportedTypes = append(supportedTypes, "python_data_processing")
		}

		// Build metadata
		metadata := map[string]string{
			"executable_path": pythonPath,
			"python_version":  version,
			"implementation":  impl,
			"architecture":    arch,
			"packages":        strings.Join(mapKeys(packages), ","),
			"frameworks":      strings.Join(mapKeys(frameworks), ","),
		}
		for k, v := range hwCaps {
			metadata[k] = fmt.Sprintf("%v", v)
		}

		caps = append(caps, RuntimeCapabilityConfig{
			RuntimeID:          "python",
			Language:           "python",
			RuntimeVersion:     version,
			ProtocolVersion:    "1",
			SupportedTaskTypes: supportedTypes,
			ExecutionCapabilities: []ExecutionCapabilityConfig{
				{CapabilityID: "python_script", Description: "General Python script execution"},
				{CapabilityID: "python_batch", Description: "Batch Python processing"},
				{CapabilityID: "python_ai_inference", Description: "AI/ML model inference"},
				{CapabilityID: "python_ai_inference_distributed", Description: "Distributed AI/ML model inference"},
				{CapabilityID: "python_ml_train", Description: "ML model training"},
				{CapabilityID: "python_data_processing", Description: "Data processing with pandas/numpy"},
			},
			SupportedOS:        []string{"windows", "linux", "darwin"},
			SupportedArch:      []string{"amd64", "arm64"},
			MaxConcurrentTasks: 2,
			CheckpointFeatures: CheckpointFeaturesConfig{
				SupportsCheckpoint: true,
				MaxCheckpointBytes: 1024 * 1024,
				CheckpointFormats:  []string{"json"},
			},
			Available: true,
			Metadata:  metadata,
		})
	}

	// Discover Rust runtime (M23)
	if rustPath, err := execution.FindRustExecutable(); err == nil {
		// Verify Rust runtime health
		rustExecutor := execution.NewRustExecutorWithBinary(rustPath)
		healthCtx, healthCancel := context.WithTimeout(context.Background(), 5*time.Second)
		healthErr := rustExecutor.HealthCheck(healthCtx)
		healthCancel()

		if healthErr == nil {
			caps = append(caps, RuntimeCapabilityConfig{
				RuntimeID:          "rust",
				Language:           "rust",
				RuntimeVersion:     "0.1.0",
				ProtocolVersion:    "1",
				SupportedTaskTypes: []string{"rust_vector_sum", "rust_vector_dot", "rust_vector_scale"},
				ExecutionCapabilities: []ExecutionCapabilityConfig{
					{CapabilityID: "rust_vector_sum", Description: "Vector sum computation"},
					{CapabilityID: "rust_vector_dot", Description: "Vector dot product"},
					{CapabilityID: "rust_vector_scale", Description: "Vector scaling"},
				},
				SupportedOS:        []string{"windows", "linux", "darwin"},
				SupportedArch:      []string{"amd64", "arm64"},
				MaxConcurrentTasks: 4,
				CheckpointFeatures: CheckpointFeaturesConfig{
					SupportsCheckpoint: false,
				},
				Available: true,
				Metadata: map[string]string{
					"executable_path": rustPath,
					"runtime_version": "0.1.0",
					"protocol_version": "1",
				},
			})
		}
	}

	// Always add Go runtime
	caps = append(caps, RuntimeCapabilityConfig{
		RuntimeID:          "go",
		Language:           "go",
		RuntimeVersion:     runtime.Version(),
		ProtocolVersion:    "1",
		SupportedTaskTypes: []string{"monte_carlo_pi", "mandelbrot", "batch-text-analysis-task"},
		ExecutionCapabilities: []ExecutionCapabilityConfig{
			{CapabilityID: "monte_carlo_pi", Description: "Monte Carlo Pi estimation with checkpointing"},
			{CapabilityID: "mandelbrot", Description: "Mandelbrot tile rendering"},
			{CapabilityID: "batch_text_analysis", Description: "Batch text analysis"},
		},
		SupportedOS:        []string{"windows", "linux", "darwin"},
		SupportedArch:      []string{"amd64", "arm64"},
		MaxConcurrentTasks: 4,
		CheckpointFeatures: CheckpointFeaturesConfig{
			SupportsCheckpoint: true,
			MaxCheckpointBytes: 1024 * 1024,
			CheckpointFormats:  []string{"json", "gob"},
		},
		Available: true,
		Metadata: map[string]string{
			"go_version": runtime.Version(),
		},
	})

	return caps
}

// discoverGPUs discovers GPU information.
func discoverGPUs() []*v1.GPUInfo {
	var gpus []*v1.GPUInfo

	// Try to get GPU info from Python if available (most reliable cross-platform)
	if pythonPath, err := pythonadapter.FindPythonExecutable(); err == nil {
		// Try PyTorch
		cmd := exec.Command(pythonPath, "-c", "import torch; print(torch.cuda.is_available()); print(torch.version.cuda); print(torch.cuda.device_count()); print([{'name': torch.cuda.get_device_name(i), 'capability': torch.cuda.get_device_capability(i)} for i in range(torch.cuda.device_count())] if torch.cuda.is_available() else [])")
		output, err := cmd.CombinedOutput()
		if err == nil {
			outputStr := strings.TrimSpace(string(output))
			lines := strings.Split(outputStr, "\n")
			if len(lines) >= 4 && strings.TrimSpace(lines[0]) == "True" {
				cudaVersion := strings.TrimSpace(lines[1])
				if count, err := strconv.Atoi(strings.TrimSpace(lines[2])); err == nil && count > 0 {
					// Parse GPU names and capabilities
					gpuNamesStr := strings.TrimSpace(lines[3])
					gpuNamesStr = strings.Trim(gpuNamesStr, "[]")
					if gpuNamesStr != "" {
						// Simple parsing for GPU info
						for i := 0; i < count; i++ {
							gpus = append(gpus, &v1.GPUInfo{
								DeviceId:          int32(i),
								Name:              fmt.Sprintf("GPU %d", i),
								VramBytes:         0, // Unknown without more detailed query
								ComputeCapability: "",
								DriverVersion:     "",
								CudaVersion:       cudaVersion,
							})
						}
					}
				}
			}
		}
	}

	// On Windows, try WMI or DXGI
	if runtime.GOOS == "windows" && len(gpus) == 0 {
		gpus = append(gpus, discoverWindowsGPUs()...)
	}

	// On Linux, try nvidia-smi
	if runtime.GOOS == "linux" && len(gpus) == 0 {
		gpus = append(gpus, discoverLinuxGPUs()...)
	}

	return gpus
}

// hasGPUDevice checks if any device is a GPU type
func hasGPUDevice(devices []string) bool {
	gpuTypes := map[string]bool{"CUDA": true, "OPTIX": true, "HIP": true, "METAL": true}
	for _, d := range devices {
		if gpuTypes[strings.ToUpper(d)] {
			return true
		}
	}
	return false
}

// hasEncoder checks if encoder list contains a specific encoder
func hasEncoder(encoders []string, substr string) bool {
	for _, e := range encoders {
		if strings.Contains(strings.ToLower(e), strings.ToLower(substr)) {
			return true
		}
	}
	return false
}

// mapKeys returns the keys of a map
func mapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// unregister gracefully unregisters the worker.
func (a *Agent) unregister(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}

	a.mu.Lock()
	activeTaskIDs := make([]string, 0, len(a.activeTasks))
	activeLeaseIDs := make([]string, 0, len(a.activeLeases))
	for _, task := range a.activeTasks {
		activeTaskIDs = append(activeTaskIDs, task.TaskID)
	}
	for _, lease := range a.activeLeases {
		activeLeaseIDs = append(activeLeaseIDs, lease.LeaseID)
	}
	a.mu.Unlock()

	_, err = client.UnregisterWorker(a.authContext(ctx), &v1.UnregisterWorkerRequest{
		WorkerId:       a.config.WorkerID,
		ActiveTaskIds:  activeTaskIDs,
		ActiveLeaseIds: activeLeaseIDs,
	})
	return err
}

// shutdown gracefully shuts down the worker.
func (a *Agent) shutdown(ctx context.Context) {
	a.mu.Lock()
	for _, task := range a.activeTasks {
		task.Cancel()
	}
	a.mu.Unlock()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Wait for active tasks to complete (they should respond to cancellation)
	// Since we don't have a taskRunner anymore, we just wait with a timeout
	select {
	case <-shutdownCtx.Done():
		log.Warn().Msg("Timed out waiting for active tasks to stop")
	case <-time.After(10 * time.Second):
		log.Warn().Msg("Timed out waiting for active tasks to stop")
	}

	if err := a.unregister(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Failed to unregister worker")
	} else {
		log.Info().Msg("Successfully unregistered from coordinator")
	}
}

// close closes the gRPC connection.
func (a *Agent) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.conn != nil {
		_ = a.conn.Close()
		a.conn = nil
		a.client = nil
	}
}

// taskRequestLoop continuously requests tasks from the coordinator.
func (a *Agent) taskRequestLoop(ctx context.Context) {
	retryDelay := a.config.ReconnectInitialDelay
	if retryDelay <= 0 {
		retryDelay = time.Second
	}
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if !a.hasAvailableSlots() {
			if !sleepContext(ctx, 250*time.Millisecond) {
				return
			}
			continue
		}

		err := a.requestTask(ctx)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to request task")
			if !sleepContext(ctx, retryDelay) {
				return
			}
			retryDelay = nextDelay(retryDelay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
			continue
		}
		retryDelay = a.config.ReconnectInitialDelay
		if retryDelay <= 0 {
			retryDelay = time.Second
		}
	}
}

// requestTask requests a task from the coordinator.
func (a *Agent) requestTask(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}
	resp, err := client.LeaseTask(a.authContext(ctx), &v1.LeaseTaskRequest{
		WorkerId:           a.config.WorkerID,
		AvailableSlots:     int32(atomic.LoadInt32(&a.slotsAvailable)),
		SupportedTaskTypes: a.config.SupportedTaskTypes,
	})
	if err != nil {
		return err
	}

	if !resp.HasTask {
		sleepContext(ctx, time.Duration(resp.RetryDelayMs)*time.Millisecond)
		return nil
	}

	// Check if we have an executor for this task type
	executor, ok := a.executionRegistry.Get(resp.TaskType)
	if !ok {
		log.Warn().Str("task_type", resp.TaskType).Msg("No executor for task type, releasing lease")
		_, reportErr := client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
			WorkerId:     a.config.WorkerID,
			TaskId:       resp.TaskId,
			LeaseId:      resp.LeaseId,
			ErrorMessage: "Unsupported task type: " + resp.TaskType,
			Retryable:    false,
		})
		if reportErr != nil {
			return reportErr
		}
		return nil
	}

	a.executeTask(ctx, resp, executor)
	return nil
}

// executeTask executes a task asynchronously using the execution interface.
func (a *Agent) executeTask(ctx context.Context, resp *v1.LeaseTaskResponse, executor execution.TaskExecutor) {
	atomic.AddInt32(&a.slotsAvailable, -1)

	taskCtx, cancel := context.WithCancel(ctx)

	activeTask := &ActiveTask{
		TaskID:         resp.TaskId,
		LeaseID:        resp.LeaseId,
		JobID:          resp.JobId,
		TaskType:       resp.TaskType,
		Payload:        resp.Payload,
		CheckpointData: resp.CheckpointData, // May be nil for fresh tasks
		CheckpointSeq:  resp.CheckpointSequence,
		StartedAt:      time.Now(),
		Cancel:         cancel,
	}

	activeLease := &ActiveLease{
		LeaseID:   resp.LeaseId,
		TaskID:    resp.TaskId,
		ExpiresAt: time.UnixMilli(resp.LeaseExpiresAt),
		RenewedAt: time.Now(),
	}

	a.mu.Lock()
	a.activeTasks[resp.TaskId] = activeTask
	a.activeLeases[resp.LeaseId] = activeLease
	a.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			atomic.AddInt32(&a.slotsAvailable, 1)
			a.mu.Lock()
			delete(a.activeTasks, resp.TaskId)
			delete(a.activeLeases, resp.LeaseId)
			a.mu.Unlock()
		}()

		startTime := time.Now()

		// Build execution request
		execReq := &execution.ExecutionRequest{
			TaskID:         resp.TaskId,
			JobID:          resp.JobId,
			TaskType:       resp.TaskType,
			WorkloadID:     resp.TaskId, // Use task ID as workload ID for now
			Payload:        resp.Payload,
			LeaseID:        resp.LeaseId,
			LeaseExpiresAt: resp.LeaseExpiresAt,
			CheckpointData: resp.CheckpointData,
			CheckpointSeq:  resp.CheckpointSequence,
			Timeout:        int64(resp.LeaseExpiresAt - time.Now().UnixMilli()), // Remaining lease time
			MaxRetries:     3,                                                   // Default, could be from portable spec
			AttemptNumber:  int32(1),                                            // TODO: get from lease
		}

		// Extract portable task spec if available
		if resp.PortableTaskSpec != nil {
			execReq.PortableTaskSpec = adapter.FromProtoPortableTaskSpec(resp.PortableTaskSpec)
			execReq.WorkloadID = execReq.PortableTaskSpec.WorkloadID
			if execReq.PortableTaskSpec.CheckpointRetry != nil {
				execReq.MaxRetries = execReq.PortableTaskSpec.CheckpointRetry.MaxRetries
			}

			// Download input artifacts if specified in portable task spec
			if a.assetManager != nil && execReq.PortableTaskSpec.Input != nil && len(execReq.PortableTaskSpec.Input.Artifacts) > 0 {
				// Convert adapter.InputArtifact to v1.InputArtifact
				protoArtifacts := make([]*v1.InputArtifact, len(execReq.PortableTaskSpec.Input.Artifacts))
				for i, a := range execReq.PortableTaskSpec.Input.Artifacts {
					protoArtifacts[i] = &v1.InputArtifact{
						AssetId:     a.AssetID,
						Name:        a.Name,
						Sha256:      a.SHA256,
						SizeBytes:   a.SizeBytes,
						ContentType: a.ContentType,
						Required:    a.Required,
					}
				}

				inputArtifacts, err := a.assetManager.DownloadInputAssets(taskCtx, resp.TaskId, resp.JobId, protoArtifacts)
				if err != nil {
					log.Error().
						Err(err).
						Str("task_id", resp.TaskId).
						Msg("Failed to download input artifacts")

					client, clientErr := a.getClient()
					if clientErr == nil {
						_, _ = client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
							WorkerId:     a.config.WorkerID,
							TaskId:       resp.TaskId,
							LeaseId:      resp.LeaseId,
							ErrorMessage: fmt.Sprintf("Failed to download input artifacts: %v", err),
							Retryable:    false,
						})
					}
					return
				}
				execReq.InputArtifacts = inputArtifacts
				log.Info().
					Str("task_id", resp.TaskId).
					Int("artifact_count", len(inputArtifacts)).
					Msg("Downloaded input artifacts")
			}
		}

		// Execute the task - check circuit breaker first
		runtimeID := executor.RuntimeID()
		cb := a.circuitBreakers.GetOrCreate(runtimeID, 3, time.Minute, 30*time.Second, 1)

		if !cb.CanExecute() {
			cbInfo := cb.GetInfo()
			log.Warn().
				Str("task_id", resp.TaskId).
				Str("runtime", runtimeID).
				Str("circuit_state", cbInfo.State).
				Str("cooldown_remaining", cbInfo.CooldownRemaining).
				Msg("Circuit breaker open - rejecting task for this runtime")
			// Report as retryable so the coordinator can reassign to another
			// compatible worker. An open circuit is temporary runtime
			// unavailability, not a permanent task failure.
			client, clientErr := a.getClient()
			if clientErr == nil {
				_, _ = client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
					WorkerId:     a.config.WorkerID,
					TaskId:       resp.TaskId,
					LeaseId:      resp.LeaseId,
					ErrorMessage: fmt.Sprintf("circuit breaker open for runtime %s (cooldown: %s)", runtimeID, cbInfo.CooldownRemaining),
					Retryable:    true,
				})
			}
			return
		}

		result, execErr := executor.Execute(taskCtx, execReq)

		executionTime := time.Since(startTime).Milliseconds()

		// Classify the execution result/error using the error classification system
		classified := classifyExecutionError(execReq, result, execErr)

		// Record runtime selection
		a.recordSelection(runtimeID, resp.TaskId, execReq.TaskType, classified, executionTime)

		if execErr != nil || (result != nil && result.Status != execution.ExecutionStatusSuccess) {
			// Record failure in circuit breaker (but not for invalid input or security violations)
			if classified != nil && !classified.IsSecurityViolation() && classified.Category != execution.ErrorCategoryInputInvalid {
				cb.RecordFailure()
			}

			// Record performance telemetry for failed execution
			a.performanceTracker.Record(&RuntimePerformanceMetric{
				RuntimeID:     runtimeID,
				TaskType:      execReq.TaskType,
				DurationMs:    executionTime,
				Success:       false,
				WorkerID:      a.config.WorkerID,
				Timestamp:     time.Now(),
				ErrorCategory: string(classified.Category),
			})

			if execErr != nil {
				if errors.Is(execErr, context.Canceled) {
					log.Info().Str("task_id", resp.TaskId).Msg("Task cancelled")
					cb.RecordSuccess() // Cancellation is not a runtime failure
					return
				}
				log.Error().
					Err(execErr).
					Str("task_id", resp.TaskId).
					Str("lease_id", resp.LeaseId).
					Str("category", string(classified.Category)).
					Str("retryable", fmt.Sprintf("%v", classified.RetryEligible)).
					Msg("Task execution failed")
			} else if result != nil {
				log.Error().
					Str("task_id", resp.TaskId).
					Str("lease_id", resp.LeaseId).
					Str("status", fmt.Sprintf("%v", result.Status)).
					Str("error", result.Error).
					Str("category", string(classified.Category)).
					Msg("Task execution returned non-success status")
			}

			client, clientErr := a.getClient()
			if clientErr != nil {
				return
			}
			retryable := classified != nil && classified.RetryEligible
			_, reportErr := client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
				WorkerId:     a.config.WorkerID,
				TaskId:       resp.TaskId,
				LeaseId:      resp.LeaseId,
				ErrorMessage: func() string {
					if execErr != nil {
						return execErr.Error()
					}
					if result != nil {
						return result.Error
					}
					return "unknown execution error"
				}(),
				Retryable:    retryable,
			})
			if reportErr != nil {
				log.Error().Err(reportErr).Str("task_id", resp.TaskId).Msg("Failed to report task failure")
			}
			return
		}

		// Record success in circuit breaker
		cb.RecordSuccess()

		// Record performance telemetry for successful execution
		a.performanceTracker.Record(&RuntimePerformanceMetric{
			RuntimeID:     runtimeID,
			TaskType:      execReq.TaskType,
			DurationMs:    executionTime,
			Success:       true,
			WorkerID:      a.config.WorkerID,
			Timestamp:     time.Now(),
		})

		// Upload output artifacts if any
		var outputArtifactRefs []*v1.OutputArtifactReference
		if a.assetManager != nil && len(result.OutputArtifacts) > 0 {
			artifactRefs, err := a.assetManager.UploadOutputArtifacts(taskCtx, resp.TaskId, resp.LeaseId, result.OutputArtifacts)
			if err != nil {
				log.Error().
					Err(err).
					Str("task_id", resp.TaskId).
					Msg("Failed to upload output artifacts")

				client, clientErr := a.getClient()
				if clientErr == nil {
					_, _ = client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
						WorkerId:     a.config.WorkerID,
						TaskId:       resp.TaskId,
						LeaseId:      resp.LeaseId,
						ErrorMessage: fmt.Sprintf("Failed to upload output artifacts: %v", err),
						Retryable:    true,
					})
				}
				return
			}
			outputArtifactRefs = artifactRefs
			log.Info().
				Str("task_id", resp.TaskId).
				Int("artifact_count", len(outputArtifactRefs)).
				Msg("Uploaded output artifacts")
		}

		client, err := a.getClient()
		if err != nil {
			log.Error().Err(err).Str("task_id", resp.TaskId).Msg("No coordinator connection to submit result")
			return
		}
		submitResp, err := client.SubmitResult(a.authContext(ctx), &v1.SubmitResultRequest{
			WorkerId:        a.config.WorkerID,
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          result.Result,
			ExecutionTimeMs: executionTime,
			OutputArtifacts: outputArtifactRefs,
		})
		if err != nil {
			log.Error().Err(err).Str("task_id", resp.TaskId).Msg("Failed to submit result")
			return
		}

		if !submitResp.Accepted {
			log.Warn().
				Str("task_id", resp.TaskId).
				Str("message", submitResp.Message).
				Msg("Result rejected by coordinator")
		} else {
			log.Info().
				Str("task_id", resp.TaskId).
				Int64("execution_time_ms", executionTime).
				Msg("Task completed successfully")
		}
	}()
}

// hasAvailableSlots returns true if the worker has available execution slots.
func (a *Agent) hasAvailableSlots() bool {
	return atomic.LoadInt32(&a.slotsAvailable) > 0
}

// GetActiveTasks returns the currently active tasks.
func (a *Agent) GetActiveTasks() []*ActiveTask {
	a.mu.Lock()
	defer a.mu.Unlock()

	tasks := make([]*ActiveTask, 0, len(a.activeTasks))
	for _, t := range a.activeTasks {
		clone := *t
		tasks = append(tasks, &clone)
	}
	return tasks
}

// GetActiveLeases returns the currently active leases.
func (a *Agent) GetActiveLeases() []*ActiveLease {
	a.mu.Lock()
	defer a.mu.Unlock()

	leases := make([]*ActiveLease, 0, len(a.activeLeases))
	for _, l := range a.activeLeases {
		clone := *l
		leases = append(leases, &clone)
	}
	return leases
}

// RenewLease renews a lease expiration time.
func (a *Agent) RenewLease(leaseID string, newExpiration time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if lease, ok := a.activeLeases[leaseID]; ok {
		lease.ExpiresAt = newExpiration
		lease.RenewedAt = time.Now()
	}
}

// saveCheckpoint sends a checkpoint to the coordinator.
func (a *Agent) saveCheckpoint(ctx context.Context, taskID, leaseID string, sequence int64, version int32, data []byte) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}

	resp, err := client.SaveCheckpoint(a.authContext(ctx), &v1.SaveCheckpointRequest{
		WorkerId: a.config.WorkerID,
		TaskId:   taskID,
		LeaseId:  leaseID,
		Sequence: sequence,
		Version:  version,
		Data:     data,
	})
	if err != nil {
		return err
	}

	if !resp.Accepted {
		return fmt.Errorf("checkpoint rejected: %s", resp.Message)
	}

	// Update local checkpoint sequence
	a.mu.Lock()
	if task, ok := a.activeTasks[taskID]; ok {
		task.CheckpointSeq = sequence
	}
	a.mu.Unlock()

	return nil
}

// RuntimeSelectionRecord records why a particular runtime was selected for a task.
type RuntimeSelectionRecord struct {
	TaskID          string    `json:"task_id"`
	TaskType        string    `json:"task_type"`
	SelectedRuntime string    `json:"selected_runtime"`
	SelectedWorker  string    `json:"selected_worker"`
	Reason          string    `json:"reason"`
	Timestamp       time.Time `json:"timestamp"`
	ExecutionTimeMs int64     `json:"execution_time_ms,omitempty"`
	Success         bool      `json:"success"`
	ErrorCategory   string    `json:"error_category,omitempty"`
	RecoveryLevel   string    `json:"recovery_level,omitempty"`
}

// isRetryableError determines if an error is retryable using the error classification system.
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	// Use the error classification system for proper retry eligibility
	classified := execution.ClassifyError(execution.ExecutionStatusFailed, err.Error())
	return classified.RetryEligible
}

// classifyExecutionError classifies an execution result error using the error
// classification system, providing structured error metadata for recovery decisions.
func classifyExecutionError(req *execution.ExecutionRequest, result *execution.TaskExecutionResult, execErr error) *execution.ClassifiedError {
	if execErr != nil {
		// Execute returned an error - classify it
		return execution.ClassifyError(execution.ExecutionStatusFailed, execErr.Error())
	}
	if result == nil {
		return execution.ClassifyError(execution.ExecutionStatusFailed, "nil result from executor")
	}

	// Classify based on execution status
	switch result.Status {
	case execution.ExecutionStatusSuccess:
		return nil // No error
	case execution.ExecutionStatusCancelled:
		return execution.ClassifyError(execution.ExecutionStatusCancelled, result.Error)
	case execution.ExecutionStatusTimeout:
		return execution.ClassifyError(execution.ExecutionStatusTimeout, result.Error)
	case execution.ExecutionStatusUnsupported:
		return execution.ClassifyError(execution.ExecutionStatusUnsupported, result.Error)
	case execution.ExecutionStatusInvalidInput:
		return execution.ClassifyError(execution.ExecutionStatusInvalidInput, result.Error)
	case execution.ExecutionStatusOOM:
		return execution.ClassifyError(execution.ExecutionStatusOOM, result.Error)
	case execution.ExecutionStatusResourceExhausted:
		return execution.ClassifyError(execution.ExecutionStatusResourceExhausted, result.Error)
	case execution.ExecutionStatusRetryable:
		return execution.ClassifyError(execution.ExecutionStatusRetryable, result.Error)
	case execution.ExecutionStatusFailed:
		return execution.ClassifyError(execution.ExecutionStatusFailed, result.Error)
	default:
		return execution.ClassifyError(execution.ExecutionStatusFailed, result.Error)
	}
}

// recordSelection records why a runtime was selected for a task, for diagnostics
// and historical performance tracking.
func (a *Agent) recordSelection(runtimeID, taskID, taskType string, classified *execution.ClassifiedError, executionTimeMs int64) {
	reason := "compatible runtime available"
	if classified != nil && classified.Category != "" {
		reason = fmt.Sprintf("execution completed (category: %s)", classified.Category)
	}

	record := &RuntimeSelectionRecord{
		TaskID:          taskID,
		TaskType:        taskType,
		SelectedRuntime: runtimeID,
		SelectedWorker:  a.config.WorkerID,
		Reason:          reason,
		Timestamp:       time.Now(),
		ExecutionTimeMs: executionTimeMs,
		Success:         classified == nil,
	}
	if classified != nil {
		record.ErrorCategory = string(classified.Category)
		record.RecoveryLevel = fmt.Sprintf("%d", execution.DetermineRecoveryLevel(classified))
	}

	a.selectionHistoryMu.Lock()
	defer a.selectionHistoryMu.Unlock()
	a.selectionHistory[taskID] = record

	// Prune old records to prevent unbounded growth
	if len(a.selectionHistory) > 10000 {
		// Keep the most recent 5000
		type kv struct {
			k string
			v *RuntimeSelectionRecord
		}
		var records []kv
		for k, v := range a.selectionHistory {
			records = append(records, kv{k, v})
		}
		// Sort by timestamp descending
		for i := 0; i < len(records); i++ {
			for j := i + 1; j < len(records); j++ {
				if records[i].v.Timestamp.Before(records[j].v.Timestamp) {
					records[i], records[j] = records[j], records[i]
				}
			}
		}
		a.selectionHistory = make(map[string]*RuntimeSelectionRecord)
		for i := 0; i < 5000 && i < len(records); i++ {
			a.selectionHistory[records[i].k] = records[i].v
		}
	}
}

// GetSelectionHistory returns the runtime selection history for diagnostics.
func (a *Agent) GetSelectionHistory() []*RuntimeSelectionRecord {
	a.selectionHistoryMu.Lock()
	defer a.selectionHistoryMu.Unlock()

	records := make([]*RuntimeSelectionRecord, 0, len(a.selectionHistory))
	for _, r := range a.selectionHistory {
		clone := *r
		records = append(records, &clone)
	}
	return records
}

// GetCircuitBreakerStates returns the current state of all circuit breakers.
func (a *Agent) GetCircuitBreakerStates() map[string]string {
	result := make(map[string]string)
	for name, cb := range a.circuitBreakers.All() {
		result[name] = cb.State().String()
	}
	return result
}

// PerformanceTracker tracks historical runtime performance metrics.
type PerformanceTracker struct {
	mu      sync.RWMutex
	metrics map[string][]*RuntimePerformanceMetric
}

// RuntimePerformanceMetric records a single execution performance data point.
type RuntimePerformanceMetric struct {
	RuntimeID     string    `json:"runtime_id"`
	TaskType      string    `json:"task_type"`
	DurationMs    int64     `json:"duration_ms"`
	Success       bool      `json:"success"`
	WorkerID      string    `json:"worker_id"`
	Timestamp     time.Time `json:"timestamp"`
	ErrorCategory string    `json:"error_category,omitempty"`
}

// NewPerformanceTracker creates a new performance tracker.
func NewPerformanceTracker() *PerformanceTracker {
	return &PerformanceTracker{
		metrics: make(map[string][]*RuntimePerformanceMetric),
	}
}

// Record records a performance metric.
func (pt *PerformanceTracker) Record(metric *RuntimePerformanceMetric) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	key := metric.RuntimeID + ":" + metric.TaskType
	pt.metrics[key] = append(pt.metrics[key], metric)

	// Prune old entries - keep last 1000 per key
	if len(pt.metrics[key]) > 1000 {
		pt.metrics[key] = pt.metrics[key][len(pt.metrics[key])-1000:]
	}
}

// GetAverageDuration returns the average execution duration for a runtime/task type.
func (pt *PerformanceTracker) GetAverageDuration(runtimeID, taskType string) (int64, int) {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	key := runtimeID + ":" + taskType
	metrics, ok := pt.metrics[key]
	if !ok || len(metrics) == 0 {
		return 0, 0
	}

	var total int64
	count := 0
	for _, m := range metrics {
		if m.Success {
			total += m.DurationMs
			count++
		}
	}
	if count == 0 {
		return 0, 0
	}
	return total / int64(count), count
}

// GetSuccessRate returns the success rate for a runtime/task type.
func (pt *PerformanceTracker) GetSuccessRate(runtimeID, taskType string) (float64, int) {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	key := runtimeID + ":" + taskType
	metrics, ok := pt.metrics[key]
	if !ok || len(metrics) == 0 {
		return 0, 0
	}

	successCount := 0
	for _, m := range metrics {
		if m.Success {
			successCount++
		}
	}
	return float64(successCount) / float64(len(metrics)) * 100, len(metrics)
}

// RuntimeStats holds aggregated performance statistics for a single runtime.
type RuntimeStats struct {
	RuntimeID              string
	Language               string
	TotalExecutions        int
	SuccessfulExecutions   int
	FailedExecutions       int
	AverageExecutionMs     int64
	LastSuccessfulExecution *int64
	LastFailure            *int64
}

// GetRuntimeStats returns aggregated performance statistics for a runtime
// across all task types.
func (pt *PerformanceTracker) GetRuntimeStats(runtimeID string) *RuntimeStats {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	var totalExecutions, successfulExecutions, failedExecutions int
	var totalDuration int64
	var lastSuccess, lastFailure *int64

	for key, metrics := range pt.metrics {
		// Parse runtimeID from key (format: "runtimeID:taskType")
		parts := splitKey(key)
		if len(parts) != 2 || parts[0] != runtimeID {
			continue
		}

		for _, m := range metrics {
			totalExecutions++
			if m.Success {
				successfulExecutions++
				totalDuration += m.DurationMs
				ts := m.Timestamp.UnixMilli()
				if lastSuccess == nil || ts > *lastSuccess {
					lastSuccess = &ts
				}
			} else {
				failedExecutions++
				ts := m.Timestamp.UnixMilli()
				if lastFailure == nil || ts > *lastFailure {
					lastFailure = &ts
				}
			}
		}
	}

	avgMs := int64(0)
	if successfulExecutions > 0 {
		avgMs = totalDuration / int64(successfulExecutions)
	}

	return &RuntimeStats{
		RuntimeID:               runtimeID,
		TotalExecutions:         totalExecutions,
		SuccessfulExecutions:    successfulExecutions,
		FailedExecutions:        failedExecutions,
		AverageExecutionMs:      avgMs,
		LastSuccessfulExecution: lastSuccess,
		LastFailure:             lastFailure,
	}
}

// GetAllRuntimeIDs returns all unique runtime IDs tracked by the performance tracker.
func (pt *PerformanceTracker) GetAllRuntimeIDs() []string {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	seen := make(map[string]bool)
	var ids []string
	for key := range pt.metrics {
		parts := splitKey(key)
		if len(parts) == 2 && !seen[parts[0]] {
			seen[parts[0]] = true
			ids = append(ids, parts[0])
		}
	}
	return ids
}

// splitKey splits a metrics key "runtimeID:taskType" into its components.
func splitKey(key string) []string {
	for i := len(key) - 1; i >= 0; i-- {
		if key[i] == ':' {
			return []string{key[:i], key[i+1:]}
		}
	}
	return []string{key, ""}
}

func nextDelay(current time.Duration, multiplier float64, max time.Duration) time.Duration {
	if multiplier < 1 {
		multiplier = 2
	}
	next := time.Duration(float64(current) * multiplier)
	if max <= 0 {
		max = 30 * time.Second
	}
	if next > max {
		next = max
	}
	if next < time.Second {
		next = time.Second
	}
	return next
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		d = time.Millisecond
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// getSystemMemoryBytes returns total system memory using gopsutil or OS-specific methods.
func getSystemMemoryBytes() int64 {
	// Try to use gopsutil if available
	// For now, implement OS-specific detection
	switch runtime.GOOS {
	case "windows":
		return getWindowsTotalMemory()
	case "linux":
		return getLinuxTotalMemory()
	case "darwin":
		return getDarwinTotalMemory()
	default:
		return 0 // Unknown
	}
}

// getSystemAvailableMemoryBytes returns available system memory.
func getSystemAvailableMemoryBytes() int64 {
	switch runtime.GOOS {
	case "windows":
		return getWindowsAvailableMemory()
	case "linux":
		return getLinuxAvailableMemory()
	case "darwin":
		return getDarwinAvailableMemory()
	default:
		return 0
	}
}

// getDiskSpaceBytes returns total disk space for a path.
func getDiskSpaceBytes(path string) int64 {
	switch runtime.GOOS {
	case "windows":
		return getWindowsDiskSpace(path)
	case "linux", "darwin":
		return getUnixDiskSpace(path)
	default:
		return 0
	}
}

// getDiskAvailableSpaceBytes returns available disk space for a path.
func getDiskAvailableSpaceBytes(path string) int64 {
	switch runtime.GOOS {
	case "windows":
		return getWindowsDiskAvailable(path)
	case "linux", "darwin":
		return getUnixDiskAvailable(path)
	default:
		return 0
	}
}

// Windows memory/disk detection
func getWindowsTotalMemory() int64 {
	// Use wmic or PowerShell
	cmd := exec.Command("powershell", "-Command", "(Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	val := strings.TrimSpace(string(output))
	if bytes, err := strconv.ParseInt(val, 10, 64); err == nil {
		return bytes
	}
	return 0
}

func getWindowsAvailableMemory() int64 {
	cmd := exec.Command("powershell", "-Command", "(Get-CimInstance Win32_OperatingSystem).FreePhysicalMemory*1024")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	val := strings.TrimSpace(string(output))
	if bytes, err := strconv.ParseInt(val, 10, 64); err == nil {
		return bytes
	}
	return 0
}

func getWindowsDiskSpace(path string) int64 {
	// Get the drive letter from path
	drive := filepath.VolumeName(path)
	if drive == "" {
		drive = "C:"
	}
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("(Get-PSDrive %s).Used + (Get-PSDrive %s).Free", strings.TrimSuffix(drive, ":"), strings.TrimSuffix(drive, ":")))
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	val := strings.TrimSpace(string(output))
	if bytes, err := strconv.ParseInt(val, 10, 64); err == nil {
		return bytes
	}
	return 0
}

func getWindowsDiskAvailable(path string) int64 {
	drive := filepath.VolumeName(path)
	if drive == "" {
		drive = "C:"
	}
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("(Get-PSDrive %s).Free", strings.TrimSuffix(drive, ":")))
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	val := strings.TrimSpace(string(output))
	if bytes, err := strconv.ParseInt(val, 10, 64); err == nil {
		return bytes
	}
	return 0
}

// Linux memory/disk detection
func getLinuxTotalMemory() int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if kb, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					return kb * 1024
				}
			}
		}
	}
	return 0
}

func getLinuxAvailableMemory() int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	lines := strings.Split(string(data), "\n")
	var memAvailable, memFree, buffers, cached int64
	for _, line := range lines {
		if strings.HasPrefix(line, "MemAvailable:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if kb, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					return kb * 1024
				}
			}
		}
		if strings.HasPrefix(line, "MemFree:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if kb, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					memFree = kb * 1024
				}
			}
		}
		if strings.HasPrefix(line, "Buffers:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if kb, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					buffers = kb * 1024
				}
			}
		}
		if strings.HasPrefix(line, "Cached:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if kb, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					cached = kb * 1024
				}
			}
		}
	}
	// Fallback: MemFree + Buffers + Cached
	if memAvailable == 0 {
		return memFree + buffers + cached
	}
	return memAvailable
}

func getUnixDiskSpace(path string) int64 {
	cmd := exec.Command("df", "-B1", path)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(string(output), "\n")
	if len(lines) >= 2 {
		parts := strings.Fields(lines[1])
		if len(parts) >= 2 {
			if bytes, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
				return bytes
			}
		}
	}
	return 0
}

func getUnixDiskAvailable(path string) int64 {
	cmd := exec.Command("df", "-B1", path)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(string(output), "\n")
	if len(lines) >= 2 {
		parts := strings.Fields(lines[1])
		if len(parts) >= 4 {
			if bytes, err := strconv.ParseInt(parts[3], 10, 64); err == nil {
				return bytes
			}
		}
	}
	return 0
}

// macOS memory/disk detection
func getDarwinTotalMemory() int64 {
	cmd := exec.Command("sysctl", "-n", "hw.memsize")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	val := strings.TrimSpace(string(output))
	if bytes, err := strconv.ParseInt(val, 10, 64); err == nil {
		return bytes
	}
	return 0
}

func getDarwinAvailableMemory() int64 {
	// On macOS, use vm_stat
	cmd := exec.Command("vm_stat")
	_, err := cmd.Output()
	if err != nil {
		return 0
	}
	// Parse vm_stat output for free pages
	// This is simplified; real implementation would parse all page types
	return getUnixDiskAvailable("/")
}

// GPU Discovery
func discoverWindowsGPUs() []*v1.GPUInfo {
	var gpus []*v1.GPUInfo
	cmd := exec.Command("powershell", "-Command", "Get-CimInstance Win32_VideoController | Select-Object Name, AdapterRAM, DriverVersion | ConvertTo-Json")
	_, err := cmd.Output()
	if err != nil {
		return gpus
	}
	// Parse JSON output - simplified for now
	// Real implementation would properly unmarshal
	return gpus
}

func discoverLinuxGPUs() []*v1.GPUInfo {
	var gpus []*v1.GPUInfo
	// Try nvidia-smi
	cmd := exec.Command("nvidia-smi", "--query-gpu=index,name,memory.total,driver_version", "--format=csv,noheader,nounits")
	output, err := cmd.Output()
	if err != nil {
		return gpus
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for i, line := range lines {
		parts := strings.Split(line, ", ")
		if len(parts) >= 4 {
			vramMB, _ := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
			gpus = append(gpus, &v1.GPUInfo{
				DeviceId:      int32(i),
				Name:          strings.TrimSpace(parts[1]),
				VramBytes:     vramMB * 1024 * 1024,
				DriverVersion: strings.TrimSpace(parts[3]),
				CudaVersion:   "",
			})
		}
	}
	return gpus
}


