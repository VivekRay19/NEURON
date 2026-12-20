package discovery

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
)

// AppDiscoveryService provides application and process discovery for the desktop app
type AppDiscoveryService struct {
	mu             sync.RWMutex
	processDisc    *ProcessDiscovery
	appClassifier  *AppClassifier
	appRegistry    *AppRegistry
	adapterMatcher *AdapterMatcher
	workloadIntel  *WorkloadIntelligence

	config    *DiscoveryConfig
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	started   bool
	startedAt time.Time
}

// NewAppDiscoveryService creates a new application discovery service
func NewAppDiscoveryService(config *DiscoveryConfig, coord *coordinator.Server, registry *adapter.AdapterRegistry, procManager *process.ProcessManager) (*AppDiscoveryService, error) {
	if config == nil {
		config = DefaultDiscoveryConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Create process discovery
	procDisc := NewProcessDiscovery(&DiscoveryConfig{
		RefreshInterval:    30 * time.Second,
		EnabledCategories:  []ApplicationCategory{},
		MinCPUPercent:      0.1,
		MinMemoryPercent:   0.1,
		IncludeSystemProcs: false,
		EnableAdapterMatch: true,
	})

	// Create app classifier
	appClassifier := NewAppClassifier()

	// Create app registry
	appRegistry, err := NewAppRegistry("data/discovery.db")
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create app registry: %w", err)
	}

	// Create adapter matcher
	adapterMatcher := NewAdapterMatcher(coord, registry)

	// Create workload intelligence
	workloadIntel := NewWorkloadIntelligence(coord, registry, procDisc, appClassifier)
	workloadIntel.SetMatcher(adapterMatcher)

	ds := &AppDiscoveryService{
		processDisc:    procDisc,
		appClassifier:  appClassifier,
		appRegistry:    appRegistry,
		adapterMatcher: adapterMatcher,
		workloadIntel:  workloadIntel,
		config:         config,
		ctx:            ctx,
		cancel:         cancel,
		started:        false,
	}

	return ds, nil
}

// Start starts the discovery service
func (ds *AppDiscoveryService) Start(ctx context.Context) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if ds.started {
		return nil
	}

	ds.ctx, ds.cancel = context.WithCancel(ctx)
	ds.startedAt = time.Now()
	ds.started = true

	// Start process discovery
	ds.processDisc.Start(ds.ctx)

	// Start background tasks
	ds.wg.Add(1)
	go ds.backgroundLoop()

	// Initialize workload intelligence with matcher
	if ds.workloadIntel != nil && ds.adapterMatcher != nil {
		ds.workloadIntel.SetMatcher(nil) // Will be set when coordinator is available
	}

	log.Info().Msg("Discovery service started")
	return nil
}

// Stop stops the discovery service
func (ds *AppDiscoveryService) Stop() error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if !ds.started {
		return nil
	}

	ds.cancel()
	ds.processDisc.Stop()
	ds.wg.Wait()

	if ds.appRegistry != nil {
		ds.appRegistry.Close()
	}

	ds.started = false
	log.Info().Msg("Discovery service stopped")
	return nil
}

// IsStarted returns whether the service is started
func (ds *AppDiscoveryService) IsStarted() bool {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.started
}

// GetProcessDiscovery returns the process discovery instance
func (ds *AppDiscoveryService) GetProcessDiscovery() *ProcessDiscovery {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.processDisc
}

// GetAppClassifier returns the app classifier
func (ds *AppDiscoveryService) GetAppClassifier() *AppClassifier {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.appClassifier
}

// GetAppRegistry returns the app registry
func (ds *AppDiscoveryService) GetAppRegistry() *AppRegistry {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.appRegistry
}

// GetAdapterMatcher returns the adapter matcher
func (ds *AppDiscoveryService) GetAdapterMatcher() *AdapterMatcher {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.adapterMatcher
}

// GetWorkloadIntelligence returns the workload intelligence
func (ds *AppDiscoveryService) GetWorkloadIntelligence() *WorkloadIntelligence {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.workloadIntel
}

// GetConfig returns the discovery configuration
func (ds *AppDiscoveryService) GetConfig() *DiscoveryConfig {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.config
}

// UpdateConfig updates the discovery configuration
func (ds *AppDiscoveryService) UpdateConfig(config *DiscoveryConfig) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.config = config
	ds.processDisc.config = config
}

// backgroundLoop runs background tasks
func (ds *AppDiscoveryService) backgroundLoop() {
	defer ds.wg.Done()

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ds.ctx.Done():
			return
		case <-ticker.C:
			ds.runPeriodicTasks()
		}
	}
}

// runPeriodicTasks runs periodic maintenance tasks
func (ds *AppDiscoveryService) runPeriodicTasks() {
	// Update application registry with latest processes
	if ds.appRegistry != nil && ds.processDisc != nil {
		apps := ds.processDisc.GetApplications()

		// Save applications to registry
		for _, app := range apps {
			if err := ds.appRegistry.SaveApplication(ds.ctx, app); err != nil {
				log.Error().Err(err).Str("app_id", app.ID).Msg("Failed to save application")
			}
		}

		// Save process snapshots
		for _, app := range apps {
			// Convert PIDs to DiscoveredProcess objects
			var procs []*DiscoveredProcess
			for _, pid := range app.Processes {
				if proc, ok := ds.processDisc.GetProcess(pid); ok {
					procs = append(procs, proc)
				}
			}
			if err := ds.appRegistry.SaveProcesses(ds.ctx, app.ID, procs, time.Now()); err != nil {
				log.Error().Err(err).Str("app_id", app.ID).Msg("Failed to save processes")
			}
		}
	}

	// Update workload intelligence assessments
	if ds.workloadIntel != nil {
		apps := ds.processDisc.GetApplications()
		ds.workloadIntel.AssessApplications(ds.ctx, apps)
	}

	// Cleanup old process records (older than 7 days)
	if ds.appRegistry != nil {
		ds.appRegistry.CleanupOldProcessRecords(ds.ctx, 7*24*time.Hour)
	}

	// Cleanup stale discovery cache entries
	if ds.adapterMatcher != nil {
		// Cache cleanup handled by TTL
	}
}

// GetStatus returns the current status of the discovery service
func (ds *AppDiscoveryService) GetStatus() map[string]any {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	status := map[string]any{
		"started":    ds.started,
		"started_at": ds.startedAt,
		"uptime":     time.Since(ds.startedAt).String(),
		"config":     ds.config,
	}

	if ds.processDisc != nil {
		status["process_discovery"] = ds.processDisc.GetStats()
	}

	if ds.appRegistry != nil {
		stats, _ := ds.appRegistry.GetApplicationStats(ds.ctx)
		status["app_registry"] = stats
	}

	if ds.workloadIntel != nil {
		assessments := ds.workloadIntel.GetAllAssessments()
		ready := ds.workloadIntel.GetReadyToOffload(nil)
		potential := ds.workloadIntel.GetPotentialOffload(nil)
		status["workload_intelligence"] = map[string]any{
			"total_assessments": len(assessments),
			"ready_to_offload":  len(ready),
			"potential_offload": len(potential),
		}
	}

	return status
}

// Shutdown shuts down the discovery service
func (ds *AppDiscoveryService) Shutdown() error {
	return ds.Stop()
}

// GetApplications returns all discovered applications with their assessments
func (ds *AppDiscoveryService) GetApplicationsWithAssessments() []map[string]any {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var result []map[string]any

	if ds.processDisc != nil {
		apps := ds.processDisc.GetApplications()
		for _, app := range apps {
			appInfo := map[string]any{
				"id":                 app.ID,
				"name":               app.Name,
				"display_name":       app.DisplayName,
				"category":           app.Category,
				"executable_path":    app.ExecutablePath,
				"category_label":     app.Category.String(),
				"workload_potential": app.WorkloadPotential,
				"adapter_match":      app.AdapterMatch,
				"process_count":      len(app.Processes),
				"cpu_percent":        app.TotalCPUPercent,
				"memory_percent":     app.TotalMemoryPercent,
				"last_seen":          app.LastSeen,
			}

			// Add workload assessment if available
			if ds.workloadIntel != nil {
				if assessment, ok := ds.workloadIntel.GetAssessment(app.ExecutablePath); ok {
					appInfo["assessment"] = map[string]any{
						"workload_potential":   assessment.WorkloadPotential,
						"confidence":           assessment.Confidence,
						"recommended_adapters": assessment.RecommendedAdapters,
						"resource_estimate":    assessment.ResourceEstimate,
						"offload_benefits":     assessment.OffloadBenefits,
						"constraints":          assessment.Constraints,
						"assessed_at":          assessment.AssessedAt,
					}
				}
			}

			result = append(result, appInfo)
		}
	}

	return result
}

// GetApplicationDetail returns detailed information about an application
func (ds *AppDiscoveryService) GetApplicationDetail(exePath string) map[string]any {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	if ds.processDisc == nil {
		return nil
	}

	app, ok := ds.processDisc.GetApplication(exePath)
	if !ok {
		return nil
	}

	detail := map[string]any{
		"id":                 app.ID,
		"name":               app.Name,
		"display_name":       app.DisplayName,
		"category":           app.Category,
		"executable_path":    app.ExecutablePath,
		"category_label":     app.Category.String(),
		"workload_potential": app.WorkloadPotential,
		"adapter_match":      app.AdapterMatch,
		"process_count":      len(app.Processes),
		"cpu_percent":        app.TotalCPUPercent,
		"memory_percent":     app.TotalMemoryPercent,
		"first_seen":         app.FirstSeen,
		"last_seen":          app.LastSeen,
		"processes":          app.Processes,
	}

	// Add workload assessment if available
	if ds.workloadIntel != nil {
		if assessment, ok := ds.workloadIntel.GetAssessment(app.ExecutablePath); ok {
			detail["assessment"] = map[string]any{
				"workload_potential":   assessment.WorkloadPotential,
				"confidence":           assessment.Confidence,
				"recommended_adapters": assessment.RecommendedAdapters,
				"resource_estimate":    assessment.ResourceEstimate,
				"offload_benefits":     assessment.OffloadBenefits,
				"constraints":          assessment.Constraints,
				"assessed_at":          assessment.AssessedAt,
			}
		}
	}

	// Add adapter compatibility info
	if ds.adapterMatcher != nil {
		detail["compatible_adapters"] = ds.adapterMatcher.ListCompatibleAdapters(ds.processDisc.GetApplications()[0])
	}

	// Add process details
	processes := make([]map[string]any, 0)
	for _, pid := range app.Processes {
		if proc, ok := ds.processDisc.GetProcess(pid); ok {
			processes = append(processes, map[string]any{
				"pid":            proc.PID,
				"name":           proc.Name,
				"exe_path":       proc.ExePath,
				"cmd_line":       proc.CmdLine,
				"ppid":           proc.PPID,
				"cpu_percent":    proc.CPUPercent,
				"memory_percent": proc.MemoryPercent,
				"create_time":    proc.CreateTime,
				"status":         proc.Status,
				"username":       proc.Username,
				"priority":       proc.Priority,
				"num_threads":    proc.NumThreads,
			})
		}
	}
	detail["processes"] = processes

	return detail
}

