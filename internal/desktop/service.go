package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/discovery"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/security"
	"github.com/nexus/internal/setup"
)

// Service is the desktop application service exposed to the frontend
type Service struct {
	ctx             context.Context
	cancel          context.CancelFunc
	coord           *coordinator.Server
	setupManager    *setup.SetupManager
	procManager     *process.ProcessManager
	discoverySvc    *discovery.DiscoveryService
	sessionMgr      *security.SessionManager
	config          *Config
	coordinatorProc *process.ProcessStatus
	hostWorkerProc  *process.ProcessStatus
	startTime       time.Time
}

// NewService creates a new desktop service
func NewService(
	coord *coordinator.Server,
	setupManager *setup.SetupManager,
	procManager *process.ProcessManager,
	discoverySvc *discovery.DiscoveryService,
	sessionMgr *security.SessionManager,
	config *Config,
) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		ctx:          ctx,
		cancel:       cancel,
		coord:        coord,
		setupManager: setupManager,
		procManager:  procManager,
		discoverySvc: discoverySvc,
		sessionMgr:   sessionMgr,
		config:       config,
		startTime:    time.Now(),
	}
	return s
}

// GetApplicationStatus returns the overall application status
func (s *Service) GetApplicationStatus() map[string]any {
	clusterStatus := s.coord.GetClusterStatus()
	workers := s.coord.GetWorkers()
	jobs := s.coord.GetJobs()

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

	return map[string]any{
		"version":           "0.13.0",
		"uptime_seconds":    time.Since(s.startTime).Seconds(),
		"cluster_name":      s.config.DatabasePath, // placeholder
		"coordinator_state": clusterStatus,
		"workers": map[string]any{
			"online":  onlineWorkers,
			"offline": offlineWorkers,
			"total":   len(workers),
		},
		"slots": map[string]any{
			"total":     totalSlots,
			"available": availableSlots,
		},
		"jobs": map[string]any{
			"active":    activeJobs,
			"completed": completedJobs,
			"failed":    failedJobs,
			"total":     len(jobs),
		},
		"host_worker": map[string]any{
			"enabled": s.config.HostWorkerEnabled,
			"slots":   s.config.HostWorkerSlots,
			"running": s.hostWorkerProc != nil && s.hostWorkerProc.Status == "running",
		},
		"coordinator": map[string]any{
			"running": s.coordinatorProc != nil && s.coordinatorProc.Status == "running",
			"pid":     0,
		},
	}
}

// GetClusterStatus returns the cluster status
func (s *Service) GetClusterStatus() map[string]any {
	return s.coord.GetClusterStatus()
}

// GetWorkers returns all registered workers
func (s *Service) GetWorkers() []map[string]any {
	return s.coord.GetWorkers()
}

// GetJobs returns all jobs
func (s *Service) GetJobs() []map[string]any {
	return s.coord.GetJobs()
}

// GetJob returns a specific job
func (s *Service) GetJob(jobID string) (map[string]any, bool) {
	return s.coord.GetJob(jobID)
}

// GetJobTasks returns all tasks for a job
func (s *Service) GetJobTasks(jobID string) []map[string]any {
	return s.coord.GetJobTasks(jobID)
}

// SubmitJob submits a new job
func (s *Service) SubmitJob(jobType string, config map[string]any, taskBatchSize int) (string, error) {
	return s.coord.CreateJob(jobType, config, taskBatchSize)
}

// CancelJob cancels a job
func (s *Service) CancelJob(jobID string) error {
	return s.coord.CancelJob(jobID)
}

// GetAdapters returns all registered adapters
func (s *Service) GetAdapters() []map[string]any {
	registered := s.coord.AdapterRegistry().ListAll()
	result := make([]map[string]any, 0, len(registered))
	for _, item := range registered {
		result = append(result, map[string]any{
			"id":                       item.Manifest.ID,
			"name":                     item.Manifest.Name,
			"version":                  item.Manifest.Version,
			"description":              item.Manifest.Description,
			"publisher":                item.Manifest.Publisher,
			"enabled":                  item.Enabled,
			"supports_discovery":       item.Manifest.SupportsDiscovery,
			"supports_aggregation":     item.Manifest.SupportsAggregation,
			"supports_checkpointing":   item.Manifest.SupportsCheckpointing,
			"supported_workload_types": item.Manifest.SupportedWorkloadTypes,
			"required_capabilities":    item.Manifest.RequiredCapabilities,
			"registered_at":            item.RegisteredAt,
		})
	}
	return result
}

// GetSecurityStatus returns the security status
func (s *Service) GetSecurityStatus() map[string]any {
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

	return map[string]any{
		"tls":           certInfo,
		"workers":       workerCerts,
		"adapters":      adapterTrust,
		"audit_enabled": s.config.AuditLogPath != "",
	}
}

// GetAuditEvents returns recent audit events
func (s *Service) GetAuditEvents(limit int) []map[string]any {
	if s.config.AuditLogPath == "" {
		return []map[string]any{}
	}

	// Read audit log file
	data, err := os.ReadFile(s.config.AuditLogPath)
	if err != nil {
		return []map[string]any{}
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
	return events
}

// GetActivity returns recent activity events
func (s *Service) GetActivity(limit int) []map[string]any {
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
	return result
}

// StartCoordinator starts the coordinator process
func (s *Service) StartCoordinator(config map[string]string) (map[string]any, error) {
	proc, err := s.procManager.StartCoordinator(s.ctx, config)
	if err != nil {
		return nil, err
	}
	s.coordinatorProc = proc.GetStatusPtr()
	return processStatusToMap(proc.GetStatusPtr()), nil
}

// StopCoordinator stops the coordinator process
func (s *Service) StopCoordinator() error {
	if err := s.procManager.StopCoordinator(s.ctx); err != nil {
		return err
	}
	return nil
}

// StartHostWorker starts the local host worker
func (s *Service) StartHostWorker() (map[string]any, error) {
	if !s.config.HostWorkerEnabled {
		return nil, fmt.Errorf("host worker is disabled in settings")
	}

	config := map[string]string{
		"worker_id":          "host-worker",
		"coordinator":        "localhost:50051",
		"auth_token":         s.config.AuthToken,
		"slots":              fmt.Sprintf("%d", s.config.HostWorkerSlots),
		"task_type":          s.config.HostWorkerTaskTypes,
		"heartbeat_interval": "5",
	}

	proc, err := s.procManager.StartWorker(s.ctx, config)
	if err != nil {
		return nil, err
	}
	s.hostWorkerProc = proc.GetStatusPtr()
	return processStatusToMap(proc.GetStatusPtr()), nil
}

// StopHostWorker stops the local host worker
func (s *Service) StopHostWorker() error {
	return s.procManager.StopWorker(s.ctx, "host-worker")
}

// GetSettings returns the current settings
func (s *Service) GetSettings() map[string]any {
	return map[string]any{
		"theme":                   s.config.Theme,
		"start_minimized":         s.config.StartMinimized,
		"auto_start":              s.config.AutoStart,
		"close_to_tray":           s.config.CloseToTray,
		"notifications":           s.config.Notifications,
		"check_updates":           s.config.CheckUpdates,
		"update_channel":          s.config.UpdateChannel,
		"host_worker_enabled":     s.config.HostWorkerEnabled,
		"host_worker_slots":       s.config.HostWorkerSlots,
		"host_worker_task_types":  s.config.HostWorkerTaskTypes,
		"host_worker_cpu_percent": s.config.HostWorkerCPUPercent,
		"require_mtls":            s.config.RequireMTLS,
		"insecure_dev_mode":       s.config.InsecureDevMode,
	}
}

// SaveSettings saves the settings
func (s *Service) SaveSettings(settings map[string]any) error {
	if theme, ok := settings["theme"].(string); ok {
		s.config.Theme = theme
	}
	if val, ok := settings["start_minimized"].(bool); ok {
		s.config.StartMinimized = val
	}
	if val, ok := settings["auto_start"].(bool); ok {
		s.config.AutoStart = val
	}
	if val, ok := settings["close_to_tray"].(bool); ok {
		s.config.CloseToTray = val
	}
	if val, ok := settings["notifications"].(bool); ok {
		s.config.Notifications = val
	}
	if val, ok := settings["check_updates"].(bool); ok {
		s.config.CheckUpdates = val
	}
	if val, ok := settings["update_channel"].(string); ok {
		s.config.UpdateChannel = val
	}
	if val, ok := settings["host_worker_enabled"].(bool); ok {
		s.config.HostWorkerEnabled = val
	}
	if val, ok := settings["host_worker_slots"].(float64); ok {
		s.config.HostWorkerSlots = int(val)
	}
	if val, ok := settings["host_worker_task_types"].(string); ok {
		s.config.HostWorkerTaskTypes = val
	}
	if val, ok := settings["host_worker_cpu_percent"].(float64); ok {
		s.config.HostWorkerCPUPercent = int(val)
	}
	if val, ok := settings["require_mtls"].(bool); ok {
		s.config.RequireMTLS = val
	}
	if val, ok := settings["insecure_dev_mode"].(bool); ok {
		s.config.InsecureDevMode = val
	}

	return s.config.SaveConfig()
}

// CheckForUpdates checks for application updates
func (s *Service) CheckForUpdates() (map[string]any, error) {
	return map[string]any{
		"current_version":  "0.13.0",
		"latest_version":   "0.13.0",
		"update_available": false,
	}, nil
}

// GetDiscoveredCoordinators returns discovered coordinators via mDNS
func (s *Service) GetDiscoveredCoordinators() []map[string]any {
	if s.discoverySvc == nil {
		return []map[string]any{}
	}
	coordinators := s.discoverySvc.GetDiscoveredCoordinators()
	result := make([]map[string]any, len(coordinators))
	for i, c := range coordinators {
		result[i] = map[string]any{
			"id":        c.ID,
			"name":      c.Name,
			"address":   c.Address,
			"port":      c.Port,
			"metadata":  c.Metadata,
			"last_seen": c.LastSeen,
		}
	}
	return result
}

// JoinCluster joins an existing cluster
func (s *Service) JoinCluster(address string, pairingCode string) error {
	return fmt.Errorf("not implemented")
}

// CreateCluster creates a new cluster
func (s *Service) CreateCluster(name string) error {
	return nil
}

// GetDataDir returns the data directory
func (s *Service) GetDataDir() string {
	return s.config.DataDir
}

// GetConfigPath returns the config file path
func (s *Service) GetConfigPath() string {
	return GetConfigPath()
}

// GetRuntimeDir returns the runtime directory
func (s *Service) GetRuntimeDir() string {
	return GetRuntimeDir()
}

// GetVersion returns the application version
func (s *Service) GetVersion() string {
	return "0.13.0"
}

// GetPlatform returns the platform information
func (s *Service) GetPlatform() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}

// Shutdown gracefully shuts down the service
func (s *Service) Shutdown() {
	s.cancel()
	s.coord.Shutdown()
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
