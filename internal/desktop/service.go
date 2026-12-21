package desktop

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/distribution"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
)

// Service is the desktop application service exposed to the frontend
type Service struct {
	ctx             context.Context
	cancel          context.CancelFunc
	coord           *coordinator.Server
	setupManager    *setup.SetupManager
	procManager     *process.ProcessManager
	discoverySvc    *discovery.MDNSDiscoveryService // mDNS discovery
	appDiscoverySvc *discovery.AppDiscoveryService  // Application discovery
	sessionMgr      *security.SessionManager
	config          *Config
	coordinatorProc *process.ProcessStatus
	hostWorkerProc  *process.ProcessStatus
	startTime       time.Time

	// M18 distribution components
	distributionStore    *distribution.DistributionPolicyStore
	distributionSettings *distribution.SettingsStore
	distributionEngine   *distribution.DistributionEngine
	hostProtection       *distribution.HostProtectionImpl
	networkMonitor       *distribution.NetworkMonitorImpl
	rebalancer           *coordinator.Rebalancer
	runtimeSettings      *distribution.RuntimeSettings

	runtimeMu      sync.Mutex
	runtimeCancel  context.CancelFunc
	runtimeStarted bool
	runtimeWG      sync.WaitGroup

	decisionMu    sync.Mutex
	lastDecisions map[string]distributionDecisionState
}

type distributionDecisionState struct {
	Allowed          bool
	RequiresApproval bool
	Explanation      string
}

// NewService creates a new desktop service
func NewService(
	coord *coordinator.Server,
	setupManager *setup.SetupManager,
	procManager *process.ProcessManager,
	discoverySvc *discovery.MDNSDiscoveryService,
	appDiscoverySvc *discovery.AppDiscoveryService,
	sessionMgr *security.SessionManager,
	config *Config,
) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		ctx:             ctx,
		cancel:          cancel,
		coord:           coord,
		setupManager:    setupManager,
		procManager:     procManager,
		discoverySvc:    discoverySvc,
		appDiscoverySvc: appDiscoverySvc,
		sessionMgr:      sessionMgr,
		config:          config,
		startTime:       time.Now(),
		lastDecisions:   make(map[string]distributionDecisionState),
	}
	s.initDistribution()
	return s
}

// initDistribution constructs the distribution components and wires them into
// the coordinator scheduler and rebalancer. Construction happens here (rather
// than in the coordinator package) to keep the dependency graph acyclic:
// distribution imports discovery, and discovery imports coordinator.
func (s *Service) initDistribution() {
	if s.coord == nil {
		return
	}

	defaults := distribution.DefaultRuntimeSettings()
	if s.config != nil && s.config.Distribution.GlobalMode != "" {
		d := s.config.Distribution
		defaults.GlobalMode = distribution.DistributionMode(d.GlobalMode)
		defaults.HostProtection.ReservedCPUPercent = d.ReservedCPUPercent
		defaults.HostProtection.ReservedMemoryMB = d.ReservedMemoryMB
		defaults.HostProtection.ReservedGPUMB = d.ReservedGPUMB
		defaults.HostProtection.MaxBackgroundCPUPercent = d.MaxBackgroundCPUPercent
		defaults.HostProtection.MaxBackgroundMemoryPercent = d.MaxBackgroundMemoryPercent
		defaults.RebalanceCooldownSec = d.RebalanceCooldownSec
		defaults.MinRebalanceImprovement = d.MinRebalanceImprovement
		defaults.NetworkMeasurementIntervalSec = d.NetworkMeasurementIntervalSec
		defaults.RebalanceIntervalSec = d.RebalanceIntervalSec
	}

	settingsStore := distribution.NewSettingsStore(s.coord.Database())
	runtimeSettings, err := settingsStore.LoadOrDefault(defaults)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to load distribution settings; using defaults")
		runtimeSettings = defaults
	}

	hostProtection := distribution.NewHostProtection(&runtimeSettings.HostProtection)
	networkMonitor := distribution.NewNetworkMonitor()

	var compatEngine *discovery.CompatibilityEngine
	if s.appDiscoverySvc != nil {
		procDisc := s.appDiscoverySvc.GetProcessDiscovery()
		workloadIntel := s.appDiscoverySvc.GetWorkloadIntelligence()
		if procDisc != nil && workloadIntel != nil {
			compatEngine = discovery.NewCompatibilityEngine(
				s.coord.AdapterRegistry(),
				s.coord,
				procDisc,
				workloadIntel,
				discovery.DefaultCompatibilityEngineConfig(),
			)
		}
	}
	benefitEstimator := discovery.NewBenefitEstimator(
		s.coord,
		s.coord.AdapterRegistry(),
		discovery.DefaultEstimatorConfig(),
	)

	policyStore := distribution.NewDistributionPolicyStore(s.coord.Database())
	engine := distribution.NewDistributionEngine(
		policyStore,
		compatEngine,
		benefitEstimator,
		hostProtection,
		networkMonitor,
	)
	engine.SetGlobalMode(runtimeSettings.GlobalMode)

	rebalancer := coordinator.NewRebalancer(s.coord)
	rebalancer.SetNetworkMonitor(networkMonitor)
	rebalancer.SetHostProtection(hostProtection)
	rebalancer.SetCooldownPeriod(time.Duration(runtimeSettings.RebalanceCooldownSec) * time.Second)
	rebalancer.SetMinImprovement(runtimeSettings.MinRebalanceImprovement)

	scheduler := s.coord.Scheduler()
	if scheduler != nil {
		scheduler.SetNetworkMonitor(networkMonitor)
		scheduler.SetHostProtection(hostProtection)
	}

	s.distributionStore = policyStore
	s.distributionSettings = settingsStore
	s.distributionEngine = engine
	s.hostProtection = hostProtection
	s.networkMonitor = networkMonitor
	s.rebalancer = rebalancer
	s.runtimeSettings = runtimeSettings
}

// StartRuntime starts the periodic distribution loops. It is safe to call more
// than once; only the first call starts goroutines.
func (s *Service) StartRuntime() {
	s.runtimeMu.Lock()
	defer s.runtimeMu.Unlock()
	if s.runtimeStarted || s.hostProtection == nil || s.networkMonitor == nil || s.rebalancer == nil {
		return
	}

	ctx, cancel := context.WithCancel(s.ctx)
	s.runtimeCancel = cancel
	s.runtimeStarted = true

	// Populate host status immediately so the UI does not show zero load for
	// the first metrics interval.
	s.hostProtection.UpdateMetrics(distribution.CollectSystemMetrics())

	s.runtimeWG.Add(2)
	go func() {
		defer s.runtimeWG.Done()
		s.hostMetricsLoop(ctx)
	}()
	go func() {
		defer s.runtimeWG.Done()
		s.policyEvaluationLoop(ctx)
	}()

	// Evaluate policies once at startup; subsequent evaluations are periodic.
	s.runtimeWG.Add(1)
	go func() {
		defer s.runtimeWG.Done()
		s.evaluateEnabledPolicies()
	}()

	networkInterval := time.Duration(s.runtimeSettings.NetworkMeasurementIntervalSec) * time.Second
	s.networkMonitor.StartPeriodicMeasurement(
		coordinator.NewWorkerProvider(s.coord.WorkerRegistry()),
		networkInterval,
	)

	rebalanceInterval := time.Duration(s.runtimeSettings.RebalanceIntervalSec) * time.Second
	s.rebalancer.StartBackgroundRebalancingWithPolicy(ctx, rebalanceInterval, s.shouldAutoExecuteRebalance)
}

// StopRuntime stops the periodic distribution loops and the network monitor.
func (s *Service) StopRuntime() {
	s.runtimeMu.Lock()
	if !s.runtimeStarted {
		s.runtimeMu.Unlock()
		return
	}
	s.runtimeStarted = false
	if s.runtimeCancel != nil {
		s.runtimeCancel()
		s.runtimeCancel = nil
	}
	s.runtimeMu.Unlock()

	if s.networkMonitor != nil {
		s.networkMonitor.StopPeriodicMeasurement()
	}
	if s.rebalancer != nil {
		s.rebalancer.StopBackgroundRebalancing()
	}
	s.runtimeWG.Wait()
}

func (s *Service) shouldAutoExecuteRebalance(plan *coordinator.RebalancePlan) bool {
	mode := interfaces.ModeManual
	if s.distributionEngine != nil {
		mode = s.distributionEngine.GetGlobalMode()
	}
	switch mode {
	case interfaces.ModeAutomatic:
		return true
	case interfaces.ModeHybrid:
		return !plan.RequiresApproval
	default:
		return false
	}
}

func (s *Service) hostMetricsLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.hostProtection != nil {
				s.hostProtection.UpdateMetrics(distribution.CollectSystemMetrics())
			}
		}
	}
}

// policyEvaluationLoop periodically re-evaluates every enabled application
// policy. Decisions are advisory; no process is injected or offloaded
// transparently. Only state changes are written to the activity feed to keep
// it readable.
func (s *Service) policyEvaluationLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.evaluateEnabledPolicies()
		}
	}
}

func (s *Service) evaluateEnabledPolicies() {
	if s.distributionStore == nil || s.distributionEngine == nil || s.appDiscoverySvc == nil {
		return
	}
	policies, err := s.distributionStore.ListPolicies()
	if err != nil {
		log.Warn().Err(err).Msg("Failed to list distribution policies")
		return
	}
	for _, policy := range policies {
		if policy == nil || !policy.Enabled {
			continue
		}
		_, err := s.EvaluateDistributionPolicy(policy.ApplicationID)
		if err != nil {
			log.Debug().Err(err).Str("application_id", policy.ApplicationID).Msg("Policy evaluation skipped")
		}
	}
}

// GetApplicationStatus returns the overall application status
func (s *Service) GetApplicationStatus() ClusterStatusDTO {
	clusterStatus := s.coord.GetClusterStatus()
	workers := s.coord.GetWorkers()
	jobs := s.coord.GetJobs()

	coordState := "unknown"
	if state, ok := clusterStatus["state"].(string); ok {
		coordState = state
	}
	return toClusterStatusDTO(coordState, workers, jobs, s.config, s.coordinatorProc, s.hostWorkerProc, s.startTime.Format(time.RFC3339))
}

// GetClusterStatus returns the cluster status
func (s *Service) GetClusterStatus() ClusterStatusDTO {
	clusterStatus := s.coord.GetClusterStatus()
	workers := s.coord.GetWorkers()
	jobs := s.coord.GetJobs()

	coordState := "unknown"
	if state, ok := clusterStatus["state"].(string); ok {
		coordState = state
	}
	return toClusterStatusDTO(coordState, workers, jobs, s.config, s.coordinatorProc, s.hostWorkerProc, s.startTime.Format(time.RFC3339))
}

// GetWorkers returns all registered workers
func (s *Service) GetWorkers() []WorkerDTO {
	workers := s.coord.GetWorkers()
	return toWorkerDTOs(workers)
}

// GetJobs returns all jobs
func (s *Service) GetJobs() []JobDTO {
	jobs := s.coord.GetJobs()
	return toJobDTOs(jobs)
}

// GetJob returns a specific job
func (s *Service) GetJob(jobID string) (JobDTO, bool) {
	job, ok := s.coord.GetJob(jobID)
	if !ok {
		return JobDTO{}, false
	}
	return toJobDTOs([]map[string]any{job})[0], true
}

// GetJobTasks returns all tasks for a job
func (s *Service) GetJobTasks(jobID string) []TaskDTO {
	tasks := s.coord.GetJobTasks(jobID)
	return toTaskDTOs(tasks)
}

// SubmitJob submits a new job (legacy Go compute workloads)
func (s *Service) SubmitJob(jobType string, config SubmitJobConfig, taskBatchSize int) (string, error) {
	// Convert typed config to map for coordinator
	configMap := map[string]any{
		"priority":              config.Priority,
		"share_weight":          config.ShareWeight,
		"execution_constraints": config.ExecutionConstraints,
		"metadata":              config.Metadata,
	}

	// Include any additional workload-specific configuration
	if config.AdditionalConfig != nil {
		for k, v := range config.AdditionalConfig {
			configMap[k] = v
		}
	}

	return s.coord.CreateJob(jobType, configMap, taskBatchSize)
}

// SubmitWorkload submits a workload through the adapter runtime
func (s *Service) SubmitWorkload(request SubmitWorkloadRequest) (string, error) {
	if s.coord == nil || s.coord.WorkloadRuntime() == nil {
		return "", fmt.Errorf("workload runtime not available")
	}

	wr := s.coord.WorkloadRuntime()

	// Convert to adapter WorkloadRequest
	var execConstraints adapter.ExecutionConstraints
	if request.ExecutionConstraints != nil {
		execConstraints = adapter.ExecutionConstraints{
			AllowedWorkers: request.ExecutionConstraints.AllowedWorkers,
			RequiredTags:   request.ExecutionConstraints.RequiredTags,
		}
	}

	// Prepare config with input assets if provided
	config := request.Config
	if config == nil {
		config = make(map[string]any)
	}
	if len(request.InputAssets) > 0 {
		// Convert input assets to a format the adapter can use
		inputAssets := make([]map[string]any, len(request.InputAssets))
		for i, asset := range request.InputAssets {
			inputAssets[i] = map[string]any{
				"asset_id":      asset.AssetID,
				"sha256":        asset.SHA256,
				"size_bytes":    asset.SizeBytes,
				"content_type":  asset.ContentType,
				"original_name": asset.OriginalName,
				"name":          asset.Name,
			}
		}
		config["_input_assets"] = inputAssets
	}

	adapterReq := adapter.WorkloadRequest{
		WorkloadID:           request.WorkloadID,
		AdapterID:            request.AdapterID,
		WorkloadType:         request.WorkloadType,
		Priority:             request.Priority,
		ShareWeight:          request.ShareWeight,
		Config:               config,
		ExecutionConstraints: execConstraints,
		Metadata:             request.Metadata,
		CreatedAt:            time.Now(),
		OwnerID:              request.OwnerID,
	}

	if adapterReq.WorkloadID == "" {
		adapterReq.WorkloadID = fmt.Sprintf("wl-%d-%s", time.Now().UnixMilli(), randomString(8))
	}

	return wr.SubmitWorkload(context.Background(), adapterReq)
}

// CancelJob cancels a job
func (s *Service) CancelJob(jobID string) error {
	return s.coord.CancelJob(jobID)
}

// GetAdapters returns all registered adapters
func (s *Service) GetAdapters() []AdapterDTO {
	registered := s.coord.AdapterRegistry().ListAll()
	result := make([]AdapterDTO, 0, len(registered))
	for _, item := range registered {
		result = append(result, AdapterDTO{
			ID:                     item.Manifest.ID,
			Name:                   item.Manifest.Name,
			Version:                item.Manifest.Version,
			Description:            item.Manifest.Description,
			Publisher:              item.Manifest.Publisher,
			Enabled:                item.Enabled,
			SupportsDiscovery:      item.Manifest.SupportsDiscovery,
			SupportsAggregation:    item.Manifest.SupportsAggregation,
			SupportsCheckpointing:  item.Manifest.SupportsCheckpointing,
			SupportedWorkloadTypes: item.Manifest.SupportedWorkloadTypes,
			RequiredCapabilities:   item.Manifest.RequiredCapabilities,
			RegisteredAt:           item.RegisteredAt.UnixMilli(),
			Trusted:                item.Enabled,
			Permissions:            item.Manifest.RequiredCapabilities,
		})
	}
	return result
}

// GetSecurityStatus returns the security status
func (s *Service) GetSecurityStatus() SecurityStatusDTO {
	tlsEnabled := s.coord.GetTLSConfig() != nil
	mtlsEnabled := s.config.RequireMTLS

	// Get certificate info if TLS is enabled
	var certInfo map[string]any
	if tlsEnabled && s.config.TLS != nil {
		certInfo = map[string]any{
			"enabled":   true,
			"mtls":      mtlsEnabled,
			"dev_mode":  s.config.InsecureDevMode,
			"cert_file": s.config.TLS.CertFile,
			"ca_file":   s.config.TLS.ClientCAFile,
		}
	} else {
		certInfo = map[string]any{
			"enabled":  false,
			"mtls":     mtlsEnabled,
			"dev_mode": s.config.InsecureDevMode,
		}
	}

	// Get worker certificate status
	workers := s.coord.GetWorkers()
	workerCerts := make([]map[string]any, 0)
	for _, w := range workers {
		workerCerts = append(workerCerts, map[string]any{
			"worker_id":     w["worker_id"],
			"status":        w["status"],
			"cert_verified": w["status"] == "ONLINE",
		})
	}

	// Get adapter trust status
	adapters := s.coord.AdapterRegistry().ListAll()
	adapterTrust := make([]map[string]any, 0)
	for _, a := range adapters {
		adapterTrust = append(adapterTrust, map[string]any{
			"id":          a.Manifest.ID,
			"version":     a.Manifest.Version,
			"trusted":     a.Enabled,
			"permissions": a.Manifest.RequiredCapabilities,
		})
	}

	return toSecurityStatusDTO(certInfo, workerCerts, adapterTrust, s.config.AuditLogPath != "")
}

// GetAuditEvents returns recent audit events
func (s *Service) GetAuditEvents(limit int) []AuditEventDTO {
	if s.config.AuditLogPath == "" {
		return []AuditEventDTO{}
	}

	// Read audit log file
	data, err := os.ReadFile(s.config.AuditLogPath)
	if err != nil {
		return []AuditEventDTO{}
	}

	var events []map[string]any
	lines := splitLines(string(data))
	for i := len(lines) - 1; i >= 0 && len(events) < limit; i-- {
		line := lines[i]
		if line == "" {
			continue
		}
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue
		}
		events = append(events, event)
	}
	return toAuditEventDTOs(events)
}

// GetActivity returns recent activity events
func (s *Service) GetActivity(limit int) []ActivityEventDTO {
	activities := s.coord.GetActivity(limit)
	result := make([]map[string]any, len(activities))
	for i, a := range activities {
		result[i] = map[string]any{
			"kind":      a.Type,
			"severity":  a.Severity,
			"message":   a.Message,
			"timestamp": a.Timestamp,
		}
	}
	return toActivityEventDTOs(result)
}

// ProcessStatusDTO represents a process status for the frontend
type ProcessStatusDTO struct {
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	PID       int               `json:"pid"`
	Status    string            `json:"status"`
	StartedAt string            `json:"started_at,omitempty"`
	StoppedAt string            `json:"stopped_at,omitempty"`
	Error     string            `json:"error,omitempty"`
	Config    map[string]string `json:"config,omitempty"`
}

// processStatusToDTO converts a process.ProcessStatus to DTO
func processStatusToDTO(status *process.ProcessStatus) ProcessStatusDTO {
	if status == nil {
		return ProcessStatusDTO{}
	}
	var startedAt string
	if status.StartedAt != nil {
		startedAt = status.StartedAt.Format(time.RFC3339)
	}
	var stoppedAt string
	if status.StoppedAt != nil {
		stoppedAt = status.StoppedAt.Format(time.RFC3339)
	}

	return ProcessStatusDTO{
		Name:      status.Name,
		Type:      string(status.Type),
		PID:       status.PID,
		Status:    status.Status,
		StartedAt: startedAt,
		StoppedAt: stoppedAt,
		Error:     status.Error,
		Config:    status.Config,
	}
}

// StartCoordinator starts the coordinator process
func (s *Service) StartCoordinator(config map[string]string) (ProcessStatusDTO, error) {
	proc, err := s.procManager.StartCoordinator(s.ctx, config)
	if err != nil {
		return ProcessStatusDTO{}, err
	}
	s.coordinatorProc = proc.GetStatusPtr()
	return processStatusToDTO(proc.GetStatusPtr()), nil
}

// StopCoordinator stops the coordinator process
func (s *Service) StopCoordinator() error {
	if err := s.procManager.StopCoordinator(s.ctx); err != nil {
		return err
	}
	return nil
}

// StartHostWorker starts the local host worker
func (s *Service) StartHostWorker() (ProcessStatusDTO, error) {
	if !s.config.HostWorkerEnabled {
		return ProcessStatusDTO{}, fmt.Errorf("host worker is disabled in settings")
	}

	// Build worker configuration with mTLS certificate paths
	config := map[string]string{
		"worker_id":          "host-worker",
		"coordinator":        "localhost:50051",
		"slots":              fmt.Sprintf("%d", s.config.HostWorkerSlots),
		"task_type":          s.config.HostWorkerTaskTypes,
		"heartbeat_interval": "5",
		// TLS configuration for mTLS
		"tls_enabled":         "true",
		"tls_cert_file":       filepath.Join(s.config.DataDir, "certs", "host-worker.crt"),
		"tls_key_file":        filepath.Join(s.config.DataDir, "certs", "host-worker.key"),
		"tls_client_ca_file":  s.config.TLS.ClientCAFile,
		"tls_cert_dir":        s.config.TLS.CertDirectory,
		"tls_require_mtls":    "true",
		"tls_min_version":     "1.2",
		"insecure_dev_mode":   "false",
	}

	proc, err := s.procManager.StartWorker(s.ctx, config)
	if err != nil {
		return ProcessStatusDTO{}, err
	}
	s.hostWorkerProc = proc.GetStatusPtr()
	return processStatusToDTO(proc.GetStatusPtr()), nil
}

// StopHostWorker stops the local host worker
func (s *Service) StopHostWorker() error {
	return s.procManager.StopWorker(s.ctx, "host-worker")
}

// StartWorker starts a worker connected to a remote coordinator.
// Used when joining an existing cluster from the desktop.
func (s *Service) StartWorker(coordinatorAddress string, pairingCode string) (ProcessStatusDTO, error) {
	if coordinatorAddress == "" {
		return ProcessStatusDTO{}, fmt.Errorf("coordinator address is required")
	}
	if pairingCode == "" {
		return ProcessStatusDTO{}, fmt.Errorf("pairing code is required")
	}

	// Validate pairing code format
	if !isValidPairingCode(pairingCode) {
		return ProcessStatusDTO{}, fmt.Errorf("invalid pairing code format")
	}

	// Verify coordinator is reachable
	host, portStr, err := net.SplitHostPort(coordinatorAddress)
	if err != nil {
		return ProcessStatusDTO{}, fmt.Errorf("invalid coordinator address: %w", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return ProcessStatusDTO{}, fmt.Errorf("invalid coordinator port: %w", err)
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(s.ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return ProcessStatusDTO{}, fmt.Errorf("coordinator not reachable at %s: %w", coordinatorAddress, err)
	}
	conn.Close()

	// Build worker config with mTLS
	workerID := fmt.Sprintf("worker-%d", time.Now().UnixNano()%1000000)
	config := map[string]string{
		"worker_id":          workerID,
		"coordinator":        coordinatorAddress,
		"auth_token":         pairingCode,
		"slots":              fmt.Sprintf("%d", s.config.HostWorkerSlots),
		"task_type":          s.config.HostWorkerTaskTypes,
		"heartbeat_interval": "5",
		// TLS configuration for mTLS
		"tls_enabled":         "true",
		"tls_cert_file":       filepath.Join(s.config.DataDir, "certs", workerID+".crt"),
		"tls_key_file":        filepath.Join(s.config.DataDir, "certs", workerID+".key"),
		"tls_client_ca_file":  s.config.TLS.ClientCAFile,
		"tls_cert_dir":        s.config.TLS.CertDirectory,
		"tls_require_mtls":    "true",
		"tls_min_version":     "1.2",
		"insecure_dev_mode":   "false",
	}

	proc, err := s.procManager.StartWorker(s.ctx, config)
	if err != nil {
		return ProcessStatusDTO{}, err
	}

	s.hostWorkerProc = proc.GetStatusPtr()

	log.Info().
		Str("worker_id", workerID).
		Str("coordinator", coordinatorAddress).
		Msg("Worker started and joined cluster")
	return processStatusToDTO(proc.GetStatusPtr()), nil
}

// StopWorker stops a started worker
func (s *Service) StopWorker(workerID string) error {
	return s.procManager.StopWorker(s.ctx, workerID)
}

// GetSettings returns the current settings
func (s *Service) GetSettings() AppSettingsDTO {
	return toAppSettingsDTO(s.config)
}

// SaveSettings saves the settings
func (s *Service) SaveSettings(settings AppSettingsDTO) error {
	// Update config from settings
	s.config.Theme = settings.Theme
	s.config.StartMinimized = settings.StartMinimized
	s.config.AutoStart = settings.AutoStart
	s.config.CloseToTray = settings.CloseToTray
	s.config.Notifications = settings.Notifications
	s.config.CheckUpdates = settings.CheckUpdates
	s.config.UpdateChannel = settings.UpdateChannel
	s.config.HostWorkerEnabled = settings.HostWorkerEnabled
	s.config.HostWorkerSlots = settings.HostWorkerSlots
	s.config.HostWorkerTaskTypes = settings.HostWorkerTaskTypes
	s.config.HostWorkerCPUPercent = settings.HostWorkerCpuPercent
	s.config.RequireMTLS = settings.RequireMTLS
	s.config.InsecureDevMode = settings.InsecureDevMode

	return s.config.SaveConfig()
}

// CheckForUpdates checks for application updates
func (s *Service) CheckForUpdates() (VersionInfoDTO, error) {
	return toVersionInfoDTO(), nil
}

// GetDiscoveredCoordinators returns discovered coordinators via mDNS
func (s *Service) GetDiscoveredCoordinators() []DiscoveredCoordinatorDTO {
	if s.discoverySvc == nil {
		return []DiscoveredCoordinatorDTO{}
	}
	coordinators := s.discoverySvc.GetDiscoveredCoordinators()
	return toDiscoveredCoordinatorDTOs(coordinators)
}

// JoinCluster joins an existing cluster
func (s *Service) JoinCluster(address string, pairingCode string) error {
	if address == "" {
		return fmt.Errorf("coordinator address is required")
	}
	if pairingCode == "" {
		return fmt.Errorf("pairing code is required")
	}

	// Validate pairing code format (128-bit random code, e.g., A1B2-C3D4-E5F6-G7H8)
	if !isValidPairingCode(pairingCode) {
		return fmt.Errorf("invalid pairing code format")
	}

	// Verify the coordinator is reachable
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid coordinator address: %w", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid coordinator port: %w", err)
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(s.ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("coordinator not reachable at %s: %w", address, err)
	}
	conn.Close()

	// Store pairing info for worker enrollment
	s.config.AuthToken = pairingCode
	s.config.CoordinatorHTTPAddr = address

	// Save the configuration
	if err := s.config.SaveConfig(); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	log.Info().Str("address", address).Msg("Joined cluster successfully")
	return nil
}

// CreateCluster creates a new cluster.
// The desktop runs the coordinator in-process, so cluster creation persists
// the configuration and marks the cluster as ready. The coordinator is already
// running as part of the desktop application.
func (s *Service) CreateCluster(name string) error {
	if name == "" {
		return fmt.Errorf("cluster name is required")
	}

	// Generate a secure auth token for the cluster
	token, err := generateSecureToken()
	if err != nil {
		return fmt.Errorf("failed to generate auth token: %w", err)
	}

	// Configure TLS
	tlsConfig, err := LoadOrCreateTLSConfig()
	if err != nil {
		return fmt.Errorf("failed to create TLS config: %w", err)
	}

	// Update configuration
	s.config.DatabasePath = filepath.Join(s.config.DataDir, "neuron.db")
	s.config.AuthToken = token
	s.config.TLS = tlsConfig
	s.config.RequireMTLS = true
	s.config.CoordinatorHTTPAddr = "0.0.0.0:8080"

	// Ensure data directory exists
	if err := os.MkdirAll(s.config.DataDir, 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	// Save the configuration
	if err := s.config.SaveConfig(); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	log.Info().Str("cluster", name).Msg("Cluster created successfully")
	return nil
}

// isValidPairingCode validates a 128-bit pairing code format.
// Format: XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX (8 groups of 4 hex chars, 39 chars total).
func isValidPairingCode(code string) bool {
	if len(code) != 39 {
		return false
	}
	parts := strings.Split(code, "-")
	if len(parts) != 8 {
		return false
	}
	for _, part := range parts {
		if len(part) != 4 {
			return false
		}
		for _, c := range part {
			if !isHexDigit(c) {
				return false
			}
		}
	}
	return true
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := crand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GetDataDir returns the data directory
func (s *Service) GetDataDir() StringResponse {
	return StringResponse{Value: s.config.DataDir}
}

// GetConfigPath returns the config file path
func (s *Service) GetConfigPath() StringResponse {
	return StringResponse{Value: GetConfigPath()}
}

// GetRuntimeDir returns the runtime directory
func (s *Service) GetRuntimeDir() StringResponse {
	return StringResponse{Value: GetRuntimeDir()}
}

// GetVersion returns the application version
func (s *Service) GetVersion() VersionInfoDTO {
	return toVersionInfoDTO()
}

// GetPlatform returns the platform information
func (s *Service) GetPlatform() StringResponse {
	return StringResponse{Value: runtime.GOOS + "/" + runtime.GOARCH}
}

// Shutdown gracefully shuts down the service
func (s *Service) Shutdown() BoolResponse {
	s.StopRuntime()
	s.cancel()
	s.coord.Shutdown()
	return BoolResponse{Value: true}
}

// Helper function to split lines
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// processStatusToMap converts a process.ProcessStatus to a map for frontend serialization
func processStatusToMap(status *process.ProcessStatus) map[string]any {
	if status == nil {
		return nil
	}
	return map[string]any{
		"name":       status.Name,
		"type":       string(status.Type),
		"pid":        status.PID,
		"status":     status.Status,
		"started_at": status.StartedAt,
		"stopped_at": status.StoppedAt,
		"error":      status.Error,
		"config":     status.Config,
	}
}

// toClusterStatusDTO converts cluster status to DTO
func toClusterStatusDTO(status string, workers []map[string]any, jobs []map[string]any, config *Config, coordinatorProc, hostWorkerProc *process.ProcessStatus, startTime string) ClusterStatusDTO {
	onlineWorkers := 0
	offlineWorkers := 0
	totalSlots := int32(0)
	availableSlots := int32(0)

	for _, w := range workers {
		if w["status"] == "ONLINE" {
			onlineWorkers++
		} else {
			offlineWorkers++
		}
		if slots, ok := w["max_concurrent_tasks"].(int32); ok {
			totalSlots += slots
		}
		if slots, ok := w["available_slots"].(int32); ok {
			availableSlots += slots
		}
	}

	activeJobs := 0
	completedJobs := 0
	failedJobs := 0
	for _, j := range jobs {
		if status, ok := j["status"].(string); ok {
			switch status {
			case "RUNNING", "PENDING", "QUEUED":
				activeJobs++
			case "COMPLETED":
				completedJobs++
			case "FAILED":
				failedJobs++
			}
		}
	}

	var uptimeSeconds float64
	if t, err := time.Parse(time.RFC3339, startTime); err == nil {
		uptimeSeconds = time.Since(t).Seconds()
	}

	return ClusterStatusDTO{
		ClusterName:       config.DatabasePath,
		CoordinatorState:  status,
		OnlineWorkers:     onlineWorkers,
		OfflineWorkers:    offlineWorkers,
		TotalSlots:        totalSlots,
		AvailableSlots:    availableSlots,
		ActiveJobs:        activeJobs,
		CompletedJobs:     completedJobs,
		FailedJobs:        failedJobs,
		Version:           "0.16.0",
		UptimeSeconds:     uptimeSeconds,
		SecurityEnabled:   coordinatorProc != nil && coordinatorProc.Status == "running",
		HostWorkerRunning: hostWorkerProc != nil && hostWorkerProc.Status == "running",
	}
}

// toWorkerDTOs converts worker maps to DTOs
func toWorkerDTOs(workers []map[string]any) []WorkerDTO {
	result := make([]WorkerDTO, 0, len(workers))
	for _, w := range workers {
		// Parse GPUs
		var gpus []GPUInfoDTO
		if gpusRaw, ok := w["gpus"].([]any); ok {
			for _, gpuRaw := range gpusRaw {
				if gpuMap, ok := gpuRaw.(map[string]any); ok {
					gpus = append(gpus, GPUInfoDTO{
						DeviceID:          getInt(gpuMap, "device_id"),
						Name:              getString(gpuMap, "name"),
						VRAMMB:            getInt64(gpuMap, "vram_mb"),
						ComputeCapability: getString(gpuMap, "compute_capability"),
						DriverVersion:     getString(gpuMap, "driver_version"),
						CUDAVersion:       getString(gpuMap, "cuda_version"),
						UtilizationPct:    getFloat64(gpuMap, "utilization_pct"),
					})
				}
			}
		}

		// Parse runtime capabilities
		var runtimeCaps []RuntimeCapabilityDTO
		if capsRaw, ok := w["runtime_capabilities"].([]any); ok {
			for _, capRaw := range capsRaw {
				if capMap, ok := capRaw.(map[string]any); ok {
					// Parse supported devices
					var supportedDevices []string
					if sdRaw, ok := capMap["supported_devices"].([]any); ok {
						for _, d := range sdRaw {
							if ds, ok := d.(string); ok {
								supportedDevices = append(supportedDevices, ds)
							}
						}
					}

					// Parse supported workloads
					var supportedWorkloads []string
					if swRaw, ok := capMap["supported_workloads"].([]any); ok {
						for _, s := range swRaw {
							if ss, ok := s.(string); ok {
								supportedWorkloads = append(supportedWorkloads, ss)
							}
						}
					}

					// Parse properties
					properties := make(map[string]string)
					if propsRaw, ok := capMap["properties"].(map[string]any); ok {
						for k, v := range propsRaw {
							if vs, ok := v.(string); ok {
								properties[k] = vs
							}
						}
					}

					runtimeCaps = append(runtimeCaps, RuntimeCapabilityDTO{
						RuntimeID:          getString(capMap, "runtime_id"),
						Version:            getString(capMap, "version"),
						ExecutablePath:     getString(capMap, "executable_path"),
						SupportedDevices:   supportedDevices,
						SupportedWorkloads: supportedWorkloads,
						MinCPUCores:        getInt(capMap, "min_cpu_cores"),
						MinMemoryBytes:     getInt64(capMap, "min_memory_bytes"),
						MinDiskBytes:       getInt64(capMap, "min_disk_bytes"),
						GPURequired:        getBool(capMap, "gpu_required"),
						MinGPUVRAMMB:       getInt64(capMap, "min_gpu_vram_mb"),
						Properties:         properties,
					})
				}
			}
		}

		// Parse supported workload types
		var supportedWorkloadTypes []string
		if swtRaw, ok := w["supported_workload_types"].([]any); ok {
			for _, s := range swtRaw {
				if ss, ok := s.(string); ok {
					supportedWorkloadTypes = append(supportedWorkloadTypes, ss)
				}
			}
		}

		dto := WorkerDTO{
			WorkerID:               getString(w, "worker_id"),
			Hostname:               getString(w, "hostname"),
			CPUCores:               getInt(w, "cpu_cores"),
			MaxConcurrentTasks:     getInt32(w, "max_concurrent_tasks"),
			Status:                 getString(w, "status"),
			LastHeartbeat:          getInt64(w, "last_heartbeat"),
			AvailableSlots:         getInt32(w, "available_slots"),
			ActiveTasks:            getInt32(w, "active_tasks"),
			CPUUtilization:         getFloat64(w, "cpu_utilization"),
			MemoryUtilization:      getFloat64(w, "memory_utilization"),
			RegisteredAt:           getInt64(w, "registered_at"),
			TotalMemoryBytes:       getInt64(w, "total_memory_bytes"),
			AvailableMemoryBytes:   getInt64(w, "available_memory_bytes"),
			TotalDiskBytes:         getInt64(w, "total_disk_bytes"),
			AvailableDiskBytes:     getInt64(w, "available_disk_bytes"),
			OS:                     getString(w, "os"),
			Arch:                   getString(w, "arch"),
			GPUs:                   gpus,
			SupportedWorkloadTypes: supportedWorkloadTypes,
			RuntimeCapabilities:    runtimeCaps,
		}
		result = append(result, dto)
	}
	return result
}

// toJobDTOs converts job maps to DTOs
func toJobDTOs(jobs []map[string]any) []JobDTO {
	result := make([]JobDTO, 0, len(jobs))
	for _, j := range jobs {
		dto := JobDTO{
			JobID:          getString(j, "job_id"),
			JobType:        getString(j, "job_type"),
			Status:         getString(j, "status"),
			Priority:       getInt(j, "priority"),
			TotalTasks:     getInt(j, "total_tasks"),
			CompletedTasks: getInt(j, "completed_tasks"),
			FailedTasks:    getInt(j, "failed_tasks"),
			CreatedAt:      getInt64(j, "created_at"),
			CompletedAt:    getInt64Ptr(j, "completed_at"),
		}
		result = append(result, dto)
	}
	return result
}

// toTaskDTOs converts task maps to DTOs
func toTaskDTOs(tasks []map[string]any) []TaskDTO {
	result := make([]TaskDTO, 0, len(tasks))
	for _, t := range tasks {
		dto := TaskDTO{
			TaskID:      getString(t, "task_id"),
			JobID:       getString(t, "job_id"),
			WorkerID:    getString(t, "worker_id"),
			Status:      getString(t, "status"),
			CreatedAt:   getInt64(t, "created_at"),
			StartedAt:   getInt64Ptr(t, "started_at"),
			CompletedAt: getInt64Ptr(t, "completed_at"),
			Retries:     getInt(t, "retries"),
			Error:       getString(t, "error"),
		}
		result = append(result, dto)
	}
	return result
}

// toAdapterDTOs converts adapter maps to DTOs
func toAdapterDTOs(adapters []map[string]any) []AdapterDTO {
	result := make([]AdapterDTO, 0, len(adapters))
	for _, a := range adapters {
		dto := AdapterDTO{
			ID:                     getString(a, "id"),
			Name:                   getString(a, "name"),
			Version:                getString(a, "version"),
			Description:            getString(a, "description"),
			Publisher:              getString(a, "publisher"),
			Enabled:                getBool(a, "enabled"),
			SupportsDiscovery:      getBool(a, "supports_discovery"),
			SupportsAggregation:    getBool(a, "supports_aggregation"),
			SupportsCheckpointing:  getBool(a, "supports_checkpointing"),
			SupportedWorkloadTypes: getStringSlice(a, "supported_workload_types"),
			RequiredCapabilities:   getStringSlice(a, "required_capabilities"),
			RegisteredAt:           getInt64(a, "registered_at"),
			Trusted:                getBool(a, "trusted"),
			Permissions:            getStringSlice(a, "permissions"),
		}
		result = append(result, dto)
	}
	return result
}

// toSecurityStatusDTO converts security status to DTO
func toSecurityStatusDTO(certInfo map[string]any, workers []map[string]any, adapters []map[string]any, auditEnabled bool) SecurityStatusDTO {
	dto := SecurityStatusDTO{
		TLS: SecurityTLSConfigDTO{
			Enabled: getBool(certInfo, "enabled"),
			MTLS:    getBool(certInfo, "mtls"),
			DevMode: getBool(certInfo, "dev_mode"),
		},
		AuditEnabled: auditEnabled,
	}

	for _, w := range workers {
		dto.Workers = append(dto.Workers, SecurityWorkerInfoDTO{
			WorkerID:     getString(w, "worker_id"),
			Status:       getString(w, "status"),
			CertVerified: getBool(w, "cert_verified"),
		})
	}

	for _, a := range adapters {
		dto.Adapters = append(dto.Adapters, SecurityAdapterInfoDTO{
			ID:          getString(a, "id"),
			Version:     getString(a, "version"),
			Trusted:     getBool(a, "trusted"),
			Permissions: getStringSlice(a, "permissions"),
		})
	}

	return dto
}

// toAuditEventDTOs converts audit events to DTOs
func toAuditEventDTOs(events []map[string]any) []AuditEventDTO {
	result := make([]AuditEventDTO, 0, len(events))
	for _, e := range events {
		dto := AuditEventDTO{
			Timestamp: getInt64(e, "timestamp"),
			Level:     getString(e, "level"),
			Component: getString(e, "component"),
			Action:    getString(e, "action"),
			Actor:     getString(e, "actor"),
			Target:    getString(e, "target"),
			Result:    getString(e, "result"),
			Details:   getString(e, "details"),
		}
		result = append(result, dto)
	}
	return result
}

// toActivityEventDTOs converts activity events to DTOs
func toActivityEventDTOs(activities []map[string]any) []ActivityEventDTO {
	result := make([]ActivityEventDTO, 0, len(activities))
	for _, a := range activities {
		dto := ActivityEventDTO{
			Timestamp: getInt64(a, "timestamp"),
			Type:      getString(a, "kind"),
			Title:     getString(a, "kind"),
			Message:   getString(a, "message"),
			Metadata:  getStringStringMap(a, "metadata"),
		}
		result = append(result, dto)
	}
	return result
}

// toDiscoveredCoordinatorDTOs converts discovered coordinators to DTOs
func toDiscoveredCoordinatorDTOs(coordinators []*discovery.DiscoveredCoordinator) []DiscoveredCoordinatorDTO {
	result := make([]DiscoveredCoordinatorDTO, 0, len(coordinators))
	for _, c := range coordinators {
		dto := DiscoveredCoordinatorDTO{
			ID:       c.ID,
			Name:     c.Name,
			Address:  c.Address,
			Port:     c.Port,
			Metadata: c.Metadata,
			LastSeen: c.LastSeen.Format(time.RFC3339),
		}
		result = append(result, dto)
	}
	return result
}

// toAppSettingsDTO converts config to settings DTO
func toAppSettingsDTO(config *Config) AppSettingsDTO {
	return AppSettingsDTO{
		Theme:                config.Theme,
		StartMinimized:       config.StartMinimized,
		AutoStart:            config.AutoStart,
		CloseToTray:          config.CloseToTray,
		Notifications:        config.Notifications,
		CheckUpdates:         config.CheckUpdates,
		UpdateChannel:        config.UpdateChannel,
		HostWorkerEnabled:    config.HostWorkerEnabled,
		HostWorkerSlots:      config.HostWorkerSlots,
		HostWorkerTaskTypes:  config.HostWorkerTaskTypes,
		HostWorkerCpuPercent: config.HostWorkerCPUPercent,
		RequireMTLS:          config.RequireMTLS,
		InsecureDevMode:      config.InsecureDevMode,
	}
}

// toAppConfigDTO returns config DTO
func toAppConfigDTO(config *Config) AppConfigDTO {
	return AppConfigDTO{
		DataDir: config.DataDir,
	}
}

func getInt32(m map[string]any, key string) int32 {
	if v, ok := m[key].(int32); ok {
		return v
	}
	if v, ok := m[key].(int); ok {
		return int32(v)
	}
	if v, ok := m[key].(int64); ok {
		return int32(v)
	}
	if v, ok := m[key].(float64); ok {
		return int32(v)
	}
	return 0
}

func getInt64Ptr(m map[string]any, key string) *int64 {
	if v, ok := m[key]; ok && v != nil {
		val := getInt64(m, key)
		return &val
	}
	return nil
}

func getStringMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	if v, ok := m[key].(map[string]string); ok {
		result := make(map[string]any, len(v))
		for k, val := range v {
			result[k] = val
		}
		return result
	}
	return nil
}

func getStringStringMap(m map[string]any, key string) map[string]string {
	if v, ok := m[key].(map[string]string); ok {
		return v
	}
	if v, ok := m[key].(map[string]any); ok {
		result := make(map[string]string, len(v))
		for k, val := range v {
			if s, ok := val.(string); ok {
				result[k] = s
			}
		}
		return result
	}
	return nil
}

// toVersionInfoDTO returns version info DTO
func toVersionInfoDTO() VersionInfoDTO {
	return VersionInfoDTO{
		Version:  "0.16.0",
		Platform: "windows/amd64",
	}
}

// randomString generates a random string of length n
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Int64()%int64(len(letters))]
	}
	return string(b)
}

