package coordinator

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"math/rand/v2"
	"net"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/VivekRay19/NEURON/internal/execution"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Server is the main coordinator gRPC server.
type Server struct {
	v1.UnimplementedNexusClusterServer

	config         Config
	db             *storage.DB
	workerRegistry *WorkerRegistry
	leaseManager   *LeaseManager
	taskQueue      *TaskQueue
	scheduler      *Scheduler
	aggregator     *Aggregator
	activity       *ActivityLog
	supportedTypes []compute.TaskType

	adapterRegistry *adapter.AdapterRegistry
	workloadRuntime *adapter.WorkloadRuntime
	assetStore      *AssetStore

	// Security components (M13)
	enrollmentManager *security.EnrollmentManager
	auditLogger       *security.AuditLogger
	permissionManager *security.PermissionManager
	sessionManager    *security.SessionManager
	executor          *execution.Executor
	tlsConfig         *tls.Config
	caCertPool        *x509.CertPool

	mu      sync.Mutex
	started bool
	shutdownCh chan struct{}
}

// NewServer creates a new coordinator server.
func NewServer(config Config, db *storage.DB) *Server {
	// Apply defaults for scheduling configuration
	if config.SchedulingPolicy == "" {
		config.SchedulingPolicy = SchedulingPolicyPriorityFIFO
	}
	if config.PriorityAgingInterval <= 0 {
		config.PriorityAgingInterval = 30 * time.Second
	}
	if config.DefaultShareWeight <= 0 {
		config.DefaultShareWeight = 1
	}
	if config.MaxShareWeight <= 0 {
		config.MaxShareWeight = 10
	}
	if config.MaxWorkerCPUUtil <= 0 {
		config.MaxWorkerCPUUtil = 90.0
	}
	if config.MaxWorkerMemoryUtil <= 0 {
		config.MaxWorkerMemoryUtil = 90.0
	}
	if config.WorkerHeartbeatStale <= 0 {
		config.WorkerHeartbeatStale = 30 * time.Second
	}
	if !config.EnableResourceScoring {
		// Default to false to preserve existing behavior
		config.EnableResourceScoring = false
	}
	if config.EnrollmentTTL <= 0 {
		config.EnrollmentTTL = 10 * time.Minute
	}
	if config.SessionTTL <= 0 {
		config.SessionTTL = 24 * time.Hour
	}

	s := &Server{
		config:       config,
		db:           db,
		activity:     NewActivityLog(200),
		supportedTypes: []compute.TaskType{compute.TaskTypeMonteCarloPi},
		shutdownCh:   make(chan struct{}),
	}

	s.workerRegistry = NewWorkerRegistry(s)
	s.leaseManager = NewLeaseManager(s)
	s.taskQueue = NewTaskQueue(s)
	s.scheduler = NewScheduler(s)
	s.aggregator = NewAggregator(s)
	s.adapterRegistry = adapter.NewAdapterRegistry()
	s.workloadRuntime = adapter.NewWorkloadRuntime(&schedulerWorkloadBridge{server: s}, s.adapterRegistry)

	// Initialize security components
	s.permissionManager = security.NewPermissionManager()
	s.sessionManager = security.NewSessionManager(config.SessionTTL, config.SecureCookies)

	// Initialize executor for external process execution
	s.executor = execution.NewExecutor(execution.DefaultExecutionPolicy())

	// Initialize TLS if configured
	if config.TLS != nil && config.TLS.Enabled {
		if err := s.initTLS(); err != nil {
			log.Fatal().Err(err).Msg("Failed to initialize TLS")
		}
	}

	// Initialize enrollment manager
	if config.TLS != nil && config.TLS.Enabled && config.TLS.CertDirectory != "" {
		caCert := s.caCertPool
		var caCertObj *x509.Certificate
		if caCert != nil && len(caCert.Subjects()) > 0 {
			// Get first cert from pool
		}
		em, err := security.NewEnrollmentManager(config.TLS, caCertObj, nil)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to initialize enrollment manager")
		} else {
			s.enrollmentManager = em
		}
	}

	// Initialize audit logger
	if config.AuditLogPath != "" {
		al, err := security.NewAuditLogger(config.AuditLogPath, 100) // 100 MB max
		if err != nil {
			log.Warn().Err(err).Msg("Failed to initialize audit logger")
		} else {
			s.auditLogger = al
		}
	}

	return s
}

// initTLS initializes TLS configuration.
func (s *Server) initTLS() error {
	tlsCfg, err := s.config.TLS.ServerTLSConfig()
	if err != nil {
		return fmt.Errorf("create server TLS config: %w", err)
	}
	s.tlsConfig = tlsCfg

	// Load CA cert pool for client verification
	if s.config.TLS.ClientCAFile != "" {
		caCert, err := s.config.TLS.LoadClientCAs()
		if err != nil {
			return fmt.Errorf("load client CAs: %w", err)
		}
		s.caCertPool = caCert
	}

	log.Info().Msg("TLS initialized for coordinator")
	return nil
}

// GetTLSConfig returns the TLS configuration for gRPC server.
func (s *Server) GetTLSConfig() *tls.Config {
	return s.tlsConfig
}

// Start starts the coordinator server.
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return nil
	}

	// Load data from database
	if err := s.workerRegistry.LoadWorkers(); err != nil {
		return fmt.Errorf("load workers: %w", err)
	}

	if err := s.leaseManager.LoadLeases(); err != nil {
		return fmt.Errorf("load leases: %w", err)
	}

	if err := s.taskQueue.LoadTasks(); err != nil {
		return fmt.Errorf("load tasks: %w", err)
	}

	if err := s.aggregator.LoadJobs(); err != nil {
		return fmt.Errorf("load jobs: %w", err)
	}

	// Initialize asset store
	assetRoot := filepath.Join(s.config.DataDir, "assets")
	var err error
	s.assetStore, err = NewAssetStore(assetRoot, s.db.DB, 10<<30) // 10 GB
	if err != nil {
		return fmt.Errorf("init asset store: %w", err)
	}
	s.assetStore.SetServer(s)

	// Initialize asset cache for workload runtime (shares storage root with asset store)
	assetCache, err := adapter.NewAssetCache(assetRoot)
	if err != nil {
		return fmt.Errorf("init asset cache: %w", err)
	}
	s.workloadRuntime.SetAssetCache(assetCache)

	// Repair counters and finalize jobs whose tasks finished before a crash.
	s.aggregator.ReconcileJobs()

	s.scheduler.Start()
	s.scheduler.RecoverNow()
	if s.workloadRuntime != nil {
		s.workloadRuntime.Start()
	}
	s.started = true
	s.RecordActivity("system", "info", "Coordinator started")

	if s.auditLogger != nil {
		s.auditLogger.Log(security.AuditEvent{
			Actor:     "system",
			ActorType: "system",
			Action:    "coordinator_start",
			Target:    "coordinator",
			Success:   true,
		})
	}

	// Start scheduled cleanup of old recovery events
	if s.config.RecoveryEventRetention > 0 {
		go s.cleanupRecoveryEventsLoop()
	}

	log.Info().Msg("Coordinator server started")
	return nil
}

// cleanupRecoveryEventsLoop periodically removes old recovery events.
func (s *Server) cleanupRecoveryEventsLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.cleanupRecoveryEvents(); err != nil {
				log.Error().Err(err).Msg("Failed to cleanup old recovery events")
			}
		case <-s.shutdownCh:
			return
		}
	}
}

// cleanupRecoveryEvents removes recovery events older than the retention period.
func (s *Server) cleanupRecoveryEvents() error {
	if s.db == nil {
		return fmt.Errorf("database not initialized")
	}

	cutoff := time.Now().Add(-s.config.RecoveryEventRetention).UnixMilli()
	deleted, err := s.db.CleanupOldRecoveryEvents(cutoff)
	if err != nil {
		return fmt.Errorf("cleanup old recovery events: %w", err)
	}

	if deleted > 0 {
		log.Info().
			Int64("deleted", deleted).
			Msg("Cleaned up old recovery events")
	}

	return nil
}

// Shutdown gracefully shuts down the coordinator.
func (s *Server) Shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return
	}

	// Signal shutdown to background goroutines
	close(s.shutdownCh)

	if s.workloadRuntime != nil {
		s.workloadRuntime.Stop()
	}
	s.scheduler.Stop()
	s.started = false

	if s.auditLogger != nil {
		s.auditLogger.Log(security.AuditEvent{
			Actor:     "system",
			ActorType: "system",
			Action:    "coordinator_shutdown",
			Target:    "coordinator",
			Success:   true,
		})
		s.auditLogger.Close()
	}

	log.Info().Msg("Coordinator server shut down")
}

// AuthInterceptor returns a gRPC unary interceptor for authentication.
// Supports both token-based auth (legacy) and mTLS.
func (s *Server) AuthInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// Skip auth for health checks and reflection
		if info.FullMethod == "/grpc.health.v1.Health/Check" ||
			info.FullMethod == "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo" {
			return handler(ctx, req)
		}

		// If mTLS is enabled and we have peer certificate, use it for identity
		if s.config.RequireMTLS && s.tlsConfig != nil {
			if peerAuth, ok := s.extractPeerIdentity(ctx); ok {
				// Add peer identity to context for downstream use
				ctx = context.WithValue(ctx, peerIdentityKey{}, peerAuth)
			}
		}

		// Extract auth token from metadata (legacy/compatibility)
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		tokens := md.Get("authorization")
		if len(tokens) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization token")
		}

		token := tokens[0]
		// Remove "Bearer " prefix if present
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		if !secureTokenEqual(token, s.config.AuthToken) {
			if s.auditLogger != nil {
				s.auditLogger.LogWorkerAuthFailure("unknown", "", "invalid token")
			}
			return nil, status.Error(codes.Unauthenticated, "invalid authentication token")
		}

		return handler(ctx, req)
	}
}

// peerIdentityKey is a context key for peer identity.
type peerIdentityKey struct{}

// PeerIdentity holds the authenticated peer identity from mTLS.
type PeerIdentity struct {
	WorkerID     string
	ClusterID    string
	SerialNumber string
	Subject      string
	NotAfter     time.Time
}

// extractPeerIdentity extracts the client certificate identity from the gRPC context.
// When mTLS is enabled, it extracts the peer certificate from the TLS connection
// state and maps the certificate subject to a worker identity.
func (s *Server) extractPeerIdentity(ctx context.Context) (PeerIdentity, bool) {
	peerInfo, ok := peer.FromContext(ctx)
	if !ok {
		return PeerIdentity{}, false
	}

	tlsInfo, ok := peerInfo.AuthInfo.(credentials.TLSInfo)
	if !ok {
		return PeerIdentity{}, false
	}

	if len(tlsInfo.State.PeerCertificates) == 0 {
		return PeerIdentity{}, false
	}

	// Use the leaf (first) certificate
	cert := tlsInfo.State.PeerCertificates[0]

	// Extract the worker ID from the certificate subject's Common Name
	// or from a custom OID if configured
	workerID := cert.Subject.CommonName

	// Extract serial number for additional identification
	serialNumber := cert.SerialNumber.String()

	// Extract the full subject string
	subject := cert.Subject.String()

	// Get the certificate expiry
	notAfter := cert.NotAfter

	return PeerIdentity{
		WorkerID:     workerID,
		ClusterID:    "", // ClusterID not set in server config; populated from certificate if needed
		SerialNumber: serialNumber,
		Subject:      subject,
		NotAfter:     notAfter,
	}, true
}

// GetPeerIdentity returns the peer identity from context.
func GetPeerIdentity(ctx context.Context) (PeerIdentity, bool) {
	ident, ok := ctx.Value(peerIdentityKey{}).(PeerIdentity)
	return ident, ok
}

// validateWorkerIdentity checks that the worker ID in the request matches the
// authenticated peer identity from mTLS. Returns false if there's a mismatch
// and mTLS peer identity is available.
func (s *Server) validateWorkerIdentity(ctx context.Context, workerID string) bool {
	peerID, ok := GetPeerIdentity(ctx)
	if !ok || peerID.WorkerID == "" {
		// No mTLS peer identity available; fall back to token-based auth
		return true
	}
	if peerID.WorkerID != workerID {
		log.Warn().
			Str("worker_id", workerID).
			Str("peer_id", peerID.WorkerID).
			Msg("Worker ID mismatch with mTLS peer identity")
		return false
	}
	return true
}

// RegisterWorker registers a new worker.
func (s *Server) RegisterWorker(ctx context.Context, req *v1.RegisterWorkerRequest) (*v1.RegisterWorkerResponse, error) {
	return s.workerRegistry.RegisterWorker(ctx, req)
}

// Heartbeat processes a worker heartbeat.
func (s *Server) Heartbeat(ctx context.Context, req *v1.HeartbeatRequest) (*v1.HeartbeatResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.HeartbeatResponse{
			Success:      false,
			RetryDelayMs: 5000,
		}, nil
	}
	return s.workerRegistry.Heartbeat(ctx, req)
}

// LeaseTask allows a worker to request a task.
func (s *Server) LeaseTask(ctx context.Context, req *v1.LeaseTaskRequest) (*v1.LeaseTaskResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 5000,
		}, nil
	}
	return s.scheduler.LeaseTask(ctx, req)
}

// SubmitResult accepts a task result from a worker.
func (s *Server) SubmitResult(ctx context.Context, req *v1.SubmitResultRequest) (*v1.SubmitResultResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.SubmitResultResponse{
			Accepted: false,
			Message:  "worker ID mismatch with authenticated identity",
		}, nil
	}
	return s.scheduler.SubmitResult(ctx, req)
}

// ReportTaskFailure handles a task failure report.
func (s *Server) ReportTaskFailure(ctx context.Context, req *v1.ReportTaskFailureRequest) (*v1.ReportTaskFailureResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.ReportTaskFailureResponse{
			Accepted:  false,
			Message:   "worker ID mismatch with authenticated identity",
			WillRetry: false,
		}, nil
	}
	return s.scheduler.ReportTaskFailure(ctx, req)
}

// UnregisterWorker gracefully unregisters a worker.
func (s *Server) UnregisterWorker(ctx context.Context, req *v1.UnregisterWorkerRequest) (*v1.UnregisterWorkerResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.UnregisterWorkerResponse{
			Success: false,
			Message: "worker ID mismatch with authenticated identity",
		}, nil
	}
	return s.workerRegistry.UnregisterWorker(ctx, req)
}

// SaveCheckpoint saves a task checkpoint from a worker.
func (s *Server) SaveCheckpoint(ctx context.Context, req *v1.SaveCheckpointRequest) (*v1.SaveCheckpointResponse, error) {
	if !s.validateWorkerIdentity(ctx, req.WorkerId) {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "worker ID mismatch with authenticated identity",
		}, nil
	}
	// Validate authentication is done by interceptor
	if req.WorkerId == "" || req.TaskId == "" || req.LeaseId == "" {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "missing required fields",
		}, nil
	}

	// Validate lease ownership
	lease, err := s.leaseManager.ValidateLease(req.LeaseId, req.WorkerId)
	if err != nil {
		log.Warn().Err(err).Str("worker_id", req.WorkerId).Str("lease_id", req.LeaseId).Msg("Invalid lease for checkpoint")
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  err.Error(),
		}, nil
	}

	if lease.TaskID != req.TaskId {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "task ID mismatch",
		}, nil
	}

	// Check task status
	task, ok := s.taskQueue.GetTask(req.TaskId)
	if !ok {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "task not found",
		}, nil
	}

	if task.Status != TaskStatusLeased {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "task not in leased state",
		}, nil
	}

	// Validate sequence number is monotonically increasing
	if req.Sequence <= task.CheckpointSequence {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "checkpoint sequence not increasing",
		}, nil
	}

	// Validate checkpoint size (max 1MB)
	const maxCheckpointSize = 1024 * 1024
	if len(req.Data) > maxCheckpointSize {
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "checkpoint data too large",
		}, nil
	}

	// Persist the checkpoint atomically in both memory and storage.
	if err := s.taskQueue.SaveCheckpoint(req.TaskId, req.Data, req.Version, req.Sequence); err != nil {
		log.Error().Err(err).Str("task_id", req.TaskId).Msg("Failed to persist checkpoint")
		return &v1.SaveCheckpointResponse{
			Accepted: false,
			Message:  "failed to persist checkpoint",
		}, nil
	}

	log.Debug().
		Str("task_id", req.TaskId).
		Str("lease_id", req.LeaseId).
		Int64("sequence", req.Sequence).
		Int("size_bytes", len(req.Data)).
		Msg("Checkpoint saved")

	return &v1.SaveCheckpointResponse{
		Accepted: true,
		Message:  "checkpoint saved",
	}, nil
}

// ReportRuntimeTelemetry receives runtime telemetry from a worker and persists it.
func (s *Server) ReportRuntimeTelemetry(ctx context.Context, req *v1.ReportRuntimeTelemetryRequest) (*v1.ReportRuntimeTelemetryResponse, error) {
	// Validate authentication is done by interceptor
	if req.WorkerId == "" {
		return &v1.ReportRuntimeTelemetryResponse{
			Accepted: false,
			Message:  "missing worker ID",
		}, nil
	}

	// Validate worker identity from auth context - fail closed on mismatch
	peerID, ok := GetPeerIdentity(ctx)
	if ok && peerID.WorkerID != "" && peerID.WorkerID != req.WorkerId {
		log.Warn().
			Str("worker_id", req.WorkerId).
			Str("peer_id", peerID.WorkerID).
			Msg("Worker ID mismatch in telemetry report")
		return &v1.ReportRuntimeTelemetryResponse{
			Accepted: false,
			Message:  "worker ID mismatch",
		}, nil
	}

	now := time.Now().UnixMilli()
	staleThreshold := now - 24*60*60*1000 // 24 hours

	// Collect records from either the repeated field or the legacy single record
	var records []*storage.RuntimeTelemetry

	if len(req.RuntimeTelemetryRecords) > 0 {
		for _, rec := range req.RuntimeTelemetryRecords {
			if rec.RuntimeId == "" {
				continue // skip invalid records
			}
			// Validate timestamp
			ts := rec.Timestamp
			if ts == 0 {
				ts = now
			}
			if ts > now+60*60*1000 || ts < staleThreshold {
				log.Warn().
					Str("worker_id", req.WorkerId).
					Str("runtime_id", rec.RuntimeId).
					Int64("timestamp", ts).
					Msg("Telemetry timestamp out of acceptable range")
				continue
			}

			telemetry := &storage.RuntimeTelemetry{
				RuntimeID:              rec.RuntimeId,
				WorkerID:               req.WorkerId,
				RuntimeName:            rec.RuntimeName,
				Language:               rec.Language,
				RuntimeVersion:         rec.RuntimeVersion,
				ImplementationVersion:  rec.ImplementationVersion,
				WorkerStatus:           req.WorkerStatus,
				RuntimeHealth:          rec.RuntimeHealth,
				CircuitBreakerState:    rec.CircuitBreakerState,
				SupportedWorkloadTypes: strings.Join(rec.SupportedWorkloadTypes, ","),
				LastSuccessfulExecution: func() *int64 {
					if rec.LastSuccessfulExecution != 0 {
						return &rec.LastSuccessfulExecution
					}
					return nil
				}(),
				LastFailure: func() *int64 {
					if rec.LastFailure != 0 {
						return &rec.LastFailure
					}
					return nil
				}(),
				RecentExecutionCount:   int(rec.RecentExecutionCount),
				RecentFailureCount:     int(rec.RecentFailureCount),
				AverageExecutionMs:     int(rec.AverageExecutionMs),
				Timestamp:              ts,
			}
			records = append(records, telemetry)
		}
	} else {
		// Legacy single-record path (backward compatibility)
		if req.RuntimeId == "" {
			return &v1.ReportRuntimeTelemetryResponse{
				Accepted: false,
				Message:  "missing runtime ID",
			}, nil
		}

		ts := req.Timestamp
		if ts == 0 {
			ts = now
		}
		if ts > now+60*60*1000 || ts < staleThreshold {
			log.Warn().
				Str("worker_id", req.WorkerId).
				Str("runtime_id", req.RuntimeId).
				Int64("timestamp", ts).
				Msg("Telemetry timestamp out of acceptable range")
			return &v1.ReportRuntimeTelemetryResponse{
				Accepted: false,
				Message:  "timestamp out of range",
			}, nil
		}

		telemetry := &storage.RuntimeTelemetry{
			RuntimeID:              req.RuntimeId,
			WorkerID:               req.WorkerId,
			RuntimeName:            req.RuntimeName,
			Language:               req.Language,
			RuntimeVersion:         req.RuntimeVersion,
			ImplementationVersion:  req.ImplementationVersion,
			WorkerStatus:           req.WorkerStatus,
			RuntimeHealth:          req.RuntimeHealth,
			CircuitBreakerState:    req.CircuitBreakerState,
			SupportedWorkloadTypes: strings.Join(req.SupportedWorkloadTypes, ","),
			LastSuccessfulExecution: func() *int64 {
				if req.LastSuccessfulExecution != 0 {
					return &req.LastSuccessfulExecution
				}
				return nil
			}(),
			LastFailure: func() *int64 {
				if req.LastFailure != 0 {
					return &req.LastFailure
				}
				return nil
			}(),
			RecentExecutionCount:   int(req.RecentExecutionCount),
			RecentFailureCount:     int(req.RecentFailureCount),
			AverageExecutionMs:     int(req.AverageExecutionMs),
			Timestamp:              ts,
		}
		records = append(records, telemetry)
	}

	// Persist all telemetry records
	for _, telemetry := range records {
		if err := s.db.UpsertRuntimeTelemetry(telemetry); err != nil {
			log.Error().
				Err(err).
				Str("worker_id", req.WorkerId).
				Str("runtime_id", telemetry.RuntimeID).
				Msg("Failed to persist runtime telemetry")
			return &v1.ReportRuntimeTelemetryResponse{
				Accepted: false,
				Message:  "failed to persist telemetry",
			}, nil
		}

		log.Debug().
			Str("worker_id", req.WorkerId).
			Str("runtime_id", telemetry.RuntimeID).
			Str("health", telemetry.RuntimeHealth).
			Str("circuit_breaker", telemetry.CircuitBreakerState).
			Msg("Runtime telemetry received")
	}

	return &v1.ReportRuntimeTelemetryResponse{
		Accepted: true,
		Message:  "telemetry recorded",
	}, nil
}

// CreateJob creates a new computational job (HTTP API).
func (s *Server) CreateJob(jobType string, config map[string]any, taskBatchSize int, ownerID ...string) (string, error) {
	if taskBatchSize <= 0 {
		taskBatchSize = 1_000_000
	}
	jobID := fmt.Sprintf("job-%d-%s", time.Now().UnixMilli(), randomString(8))
	err := s.scheduler.CreateJob(context.Background(), jobID, jobType, config, taskBatchSize, ownerID...)
	return jobID, err
}

// GetClusterStatus returns the current cluster status.
func (s *Server) GetClusterStatus() map[string]any {
	workers := s.workerRegistry.GetAllWorkers()
	onlineWorkers := 0
	offlineWorkers := 0
	totalSlots := int32(0)
	availableSlots := int32(0)

	for _, w := range workers {
		w.mu.RLock()
		if w.Status == WorkerStatusOnline {
			onlineWorkers++
		} else {
			offlineWorkers++
		}
		totalSlots += w.MaxConcurrentTasks
		availableSlots += w.AvailableSlots()
		w.mu.RUnlock()
	}

	jobs := s.aggregator.GetAllJobs()
	activeJobs := 0
	completedJobs := 0
	failedJobs := 0
	for _, j := range jobs {
		j.mu.Lock()
		if j.Status == JobStatusRunning || j.Status == JobStatusPending || j.Status == JobStatusQueued {
			activeJobs++
		} else if j.Status == JobStatusCompleted {
			completedJobs++
		} else if j.Status == JobStatusFailed {
			failedJobs++
		}
		j.mu.Unlock()
	}

	return map[string]any{
		"total_workers":   len(workers),
		"online_workers":  onlineWorkers,
		"offline_workers": offlineWorkers,
		"total_slots":     totalSlots,
		"available_slots": availableSlots,
		"active_jobs":     activeJobs,
		"completed_jobs":  completedJobs,
		"failed_jobs":     failedJobs,
		"queued_tasks":    s.totalQueuedTasks(),
	}
}

// totalQueuedTasks returns the cluster-wide queued task count.
func (s *Server) totalQueuedTasks() int {
	jobs := s.aggregator.GetAllJobs()
	total := 0
	for _, job := range jobs {
		total += s.taskQueue.GetQueuedTaskCount(job.JobID)
	}
	return total
}

// GetWorkers returns all workers with their status.
func (s *Server) GetWorkers() []map[string]any {
	workers := s.workerRegistry.GetAllWorkers()
	result := make([]map[string]any, 0, len(workers))

	for _, w := range workers {
		w.mu.RLock()
		activeTaskIDs := make([]string, 0, len(w.ActiveTaskIDs))
		for id := range w.ActiveTaskIDs {
			activeTaskIDs = append(activeTaskIDs, id)
		}
		sort.Strings(activeTaskIDs)

		// Convert GPUs to serializable format
		gpus := make([]map[string]any, 0, len(w.GPUs))
		for _, gpu := range w.GPUs {
			gpus = append(gpus, map[string]any{
				"device_id":          gpu.GetDeviceId(),
				"name":               gpu.GetName(),
				"vram_mb":            gpu.GetVramBytes() / (1024 * 1024),
				"compute_capability": gpu.GetComputeCapability(),
				"driver_version":     gpu.GetDriverVersion(),
				"cuda_version":       gpu.GetCudaVersion(),
			})
		}

		// Convert runtime capabilities
		runtimeCaps := make([]map[string]any, 0, len(w.RuntimeCapabilities))
		for _, rc := range w.RuntimeCapabilities {
			resources := rc.GetResources()
			var minCpuCores int32
			var minMemoryBytes int64
			var minDiskBytes int64
			var gpuRequired bool
			var minGpuVramMb int64
			if resources != nil {
				minCpuCores = resources.GetCpuCores()
				minMemoryBytes = resources.GetMemoryBytes()
				minDiskBytes = resources.GetDiskBytes()
				gpuRequired = len(resources.GetGpus()) > 0
				for _, rgpu := range resources.GetGpus() {
					vramMb := rgpu.GetVramBytes() / (1024 * 1024)
					if vramMb > minGpuVramMb {
						minGpuVramMb = vramMb
					}
				}
			}

			// Convert metadata to properties map
			properties := make(map[string]string)
			for _, md := range rc.GetMetadata() {
				properties[md.GetKey()] = md.GetValue()
			}

			runtimeCaps = append(runtimeCaps, map[string]any{
				"runtime_id":           rc.GetRuntimeId(),
				"version":              rc.GetRuntimeVersion(),
				"supported_task_types": rc.GetSupportedTaskTypes(),
				"supported_os":         rc.GetSupportedOs(),
				"supported_arch":       rc.GetSupportedArch(),
				"min_cpu_cores":        minCpuCores,
				"min_memory_bytes":     minMemoryBytes,
				"min_disk_bytes":       minDiskBytes,
				"gpu_required":         gpuRequired,
				"min_gpu_vram_mb":      minGpuVramMb,
				"properties":           properties,
			})
		}

		result = append(result, map[string]any{
			"worker_id":                w.ID,
			"hostname":                 w.Hostname,
			"cpu_cores":                w.CPUCores,
			"max_concurrent_tasks":     w.MaxConcurrentTasks,
			"status":                   w.Status,
			"last_heartbeat":           w.LastHeartbeat.UnixMilli(),
			"available_slots":          w.AvailableSlots(),
			"active_tasks":             len(w.ActiveTaskIDs),
			"active_task_ids":          activeTaskIDs,
			"cpu_utilization":          w.CPUUtilization,
			"memory_utilization":       w.MemoryUtilization,
			"registered_at":            w.RegisteredAt.UnixMilli(),
			"total_memory_bytes":       w.TotalMemoryBytes,
			"available_memory_bytes":   w.AvailableMemoryBytes,
			"total_disk_bytes":         w.TotalDiskBytes,
			"available_disk_bytes":     w.AvailableDiskBytes,
			"os":                       w.OS,
			"arch":                     w.Arch,
			"gpus":                     gpus,
			"supported_workload_types": w.SupportedWorkloadTypes,
			"runtime_capabilities":     runtimeCaps,
		})
		w.mu.RUnlock()
	}

	return result
}

// GetJobs returns all jobs.
func (s *Server) GetJobs() []map[string]any {
	jobs := s.aggregator.GetAllJobs()
	result := make([]map[string]any, 0, len(jobs))

	for _, j := range jobs {
		j.mu.Lock()
		result = append(result, jobToMap(j))
		j.mu.Unlock()
	}

	return result
}

// jobToMap converts a job into the dashboard API representation.
func jobToMap(j *Job) map[string]any {
	var completedAt any
	if !j.CompletedAt.IsZero() {
		completedAt = j.CompletedAt.UnixMilli()
	}
	var lastScheduledAt any
	if !j.LastScheduledAt.IsZero() {
		lastScheduledAt = j.LastScheduledAt.UnixMilli()
	}
	return map[string]any{
		"job_id":             j.JobID,
		"job_type":           j.JobType,
		"status":             j.Status,
		"priority":           j.Priority,
		"effective_priority": j.EffectivePriority,
		"total_tasks":        j.TotalTasks,
		"completed_tasks":    j.CompletedTasks,
		"failed_tasks":       j.FailedTasks,
		"configuration":      j.Configuration,
		"result":             j.Result,
		"last_error":         j.LastError,
		"created_at":         j.CreatedAt.UnixMilli(),
		"completed_at":       completedAt,
		"share_weight":       j.ShareWeight,
		"virtual_runtime":    j.VirtualRuntime,
		"last_scheduled_at":  lastScheduledAt,
	}
}

// GetJob returns a job by ID.
func (s *Server) GetJob(jobID string) (map[string]any, bool) {
	job, ok := s.aggregator.GetJob(jobID)
	if !ok {
		return nil, false
	}

	job.mu.Lock()
	defer job.mu.Unlock()

	return jobToMap(job), true
}

// GetJobTasks returns all tasks for a job.
func (s *Server) GetJobTasks(jobID string) []map[string]any {
	tasks := s.taskQueue.GetJobTasks(jobID)
	result := make([]map[string]any, 0, len(tasks))

	for _, task := range tasks {
		var leaseExpiresAt any
		if !task.LeaseExpiresAt.IsZero() {
			leaseExpiresAt = task.LeaseExpiresAt.UnixMilli()
		}
		result = append(result, map[string]any{
			"task_id":           task.TaskID,
			"job_id":            task.JobID,
			"task_type":         task.TaskType,
			"priority":          task.Priority,
			"status":            task.Status,
			"assigned_worker":   task.AssignedWorker,
			"lease_id":          task.LeaseID,
			"lease_expires_at":  leaseExpiresAt,
			"attempt":           task.Attempt,
			"max_attempts":      task.MaxAttempts,
			"execution_time_ms": task.ExecutionTimeMs,
			"last_error":        task.LastError,
			"created_at":        task.CreatedAt.UnixMilli(),
			"updated_at":        task.UpdatedAt.UnixMilli(),
		})
	}

	return result
}

// CancelJob cancels a job.
func (s *Server) CancelJob(jobID string) error {
	return s.aggregator.CancelJob(jobID)
}

// GetSupportedTaskTypes returns the list of supported task types.
func (s *Server) GetSupportedTaskTypes() []string {
	result := make([]string, len(s.supportedTypes))
	for i, t := range s.supportedTypes {
		result[i] = string(t)
	}
	return result
}

// HealthCheck returns the health status.
func (s *Server) HealthCheck() map[string]any {
	return map[string]any{
		"status":  "healthy",
		"started": s.started,
		"time":    time.Now().UnixMilli(),
	}
}

// WorkerRegistry returns the worker registry (for testing).
func (s *Server) WorkerRegistry() *WorkerRegistry {
	return s.workerRegistry
}

// Database returns the coordinator's persistent store.
func (s *Server) Database() *storage.DB {
	return s.db
}

// LeaseManager returns the lease manager (for testing).
func (s *Server) LeaseManager() *LeaseManager {
	return s.leaseManager
}

// TaskQueue returns the task queue (for testing).
func (s *Server) TaskQueue() *TaskQueue {
	return s.taskQueue
}

// Scheduler returns the scheduler (for testing).
func (s *Server) Scheduler() *Scheduler {
	return s.scheduler
}

// Aggregator returns the aggregator (for testing).
func (s *Server) Aggregator() *Aggregator {
	return s.aggregator
}

// PermissionManager returns the permission manager.
func (s *Server) PermissionManager() *security.PermissionManager {
	return s.permissionManager
}

// SessionManager returns the session manager.
func (s *Server) SessionManager() *security.SessionManager {
	return s.sessionManager
}

// EnrollmentManager returns the enrollment manager.
func (s *Server) EnrollmentManager() *security.EnrollmentManager {
	return s.enrollmentManager
}

// AuditLogger returns the audit logger.
func (s *Server) AuditLogger() *security.AuditLogger {
	return s.auditLogger
}

// Executor returns the executor for external processes.
func (s *Server) Executor() *execution.Executor {
	return s.executor
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Int64()%int64(len(letters))]
	}
	return string(b)
}

// RecordActivity appends a dashboard event. Messages must never contain
// secrets; they are intended for display.
func (s *Server) RecordActivity(kind, severity, message string) {
	if s == nil || s.activity == nil {
		return
	}
	s.activity.Add(kind, severity, message)
}

// GetActivity returns the most recent activity events, newest first.
func (s *Server) GetActivity(limit int) []Activity {
	if s == nil || s.activity == nil {
		return nil
	}
	return s.activity.List(limit)
}

// secureTokenEqual compares secrets without leaking length or prefix timing.
func secureTokenEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// CreateGRPCServer creates a gRPC server with TLS if configured.
func (s *Server) CreateGRPCServer(opts ...grpc.ServerOption) *grpc.Server {
	var serverOpts []grpc.ServerOption

	// Add auth interceptor
	serverOpts = append(serverOpts, grpc.UnaryInterceptor(s.AuthInterceptor()))

	// Add TLS credentials if configured
	if s.tlsConfig != nil {
		creds := credentials.NewTLS(s.tlsConfig)
		serverOpts = append(serverOpts, grpc.Creds(creds))
	}

	// Add user options
	serverOpts = append(serverOpts, opts...)

	return grpc.NewServer(serverOpts...)
}

// CreateGRPCListener creates a TLS listener if configured.
func (s *Server) CreateGRPCListener(address string) (net.Listener, error) {
	if s.tlsConfig != nil {
		return tls.Listen("tcp", address, s.tlsConfig)
	}
	return net.Listen("tcp", address)
}

// GetCACertificatePEM returns the CA certificate as PEM for worker enrollment.
func (s *Server) GetCACertificatePEM() []byte {
	if s.enrollmentManager != nil {
		return s.enrollmentManager.GetCACertificatePEM()
	}
	return nil
}

// AssetStore returns the asset store for managing task artifacts.
func (s *Server) AssetStore() *AssetStore {
	return s.assetStore
}

// VerifyWorkerIdentity verifies a worker's certificate matches its registered identity.
func (s *Server) VerifyWorkerIdentity(workerID string, cert *x509.Certificate) error {
	if s.enrollmentManager != nil {
		return s.enrollmentManager.VerifyWorkerIdentity(workerID, cert)
	}
	return nil
}

// GetJobOutputs returns all output artifacts for a job.
func (s *Server) GetJobOutputs(jobID string) ([]*AssetRecord, error) {
	if s.assetStore == nil {
		return nil, fmt.Errorf("asset store not initialized")
	}
	return s.assetStore.GetJobOutputArtifacts(jobID)
}

// GetTaskOutputs returns all output artifacts for a task.
func (s *Server) GetTaskOutputs(taskID string) ([]*AssetRecord, error) {
	if s.assetStore == nil {
		return nil, fmt.Errorf("asset store not initialized")
	}
	return s.assetStore.GetTaskOutputArtifacts(taskID)
}

// GetAllTasks returns all tasks in the queue.
func (s *Server) GetAllTasks() []*Task {
	if s.taskQueue == nil {
		return nil
	}
	return s.taskQueue.GetAllTasks()
}

// Config returns the server configuration.
func (s *Server) Config() Config {
	return s.config
}


