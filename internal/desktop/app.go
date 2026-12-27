package desktop

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:assets
var assets embed.FS

// App is the main Wails application
type App struct {
	ctx             context.Context
	cancel          context.CancelFunc
	service         *Service
	coord           *coordinator.Server
	setupManager    *setup.SetupManager
	procManager     *process.ProcessManager
	sessionMgr      *security.SessionManager
	config          *Config
	assets          embed.FS
	coordinatorProc *process.ProcessStatus
	hostWorkerProc  *process.ProcessStatus
	startTime       time.Time
	menu            *menu.Menu
}

// NewApp creates a new Wails application
func NewApp(service *Service) *App {
	ctx, cancel := context.WithCancel(context.Background())
	app := &App{
		ctx:       ctx,
		cancel:    cancel,
		service:   service,
		assets:    assets,
		startTime: time.Now(),
	}
	return app
}

// Run runs the Wails application
func (a *App) Run(ctx context.Context) error {
	// Update context
	a.ctx = ctx

	// Start the application
	go func() {
		<-ctx.Done()
		wailsRuntime.Quit(ctx)
	}()

	return nil
}

// Startup is called when the app starts
func (a *App) Startup(ctx context.Context) {
	log.Info().Msg("4. Backend started, Wails startup callback invoked")
	a.ctx = ctx

	// Create menu
	a.createMenu()

	// Set up runtime event handlers
	wailsRuntime.EventsOn(ctx, "desktop:shutdown", func(data ...interface{}) {
		a.Shutdown(ctx)
	})

	// Set up single instance check
	a.setupSingleInstance()

	// Start M18 distribution monitoring, policy evaluation and rebalancing loops
	a.service.StartRuntime()

	// Start background tasks
	go a.backgroundTasks()

	// Check if first run
	if a.isFirstRun() {
		log.Info().Msg("First run detected, showing onboarding")
		wailsRuntime.EventsEmit(ctx, "onboarding:show", nil)
	} else {
		log.Info().Msg("Not first run, checking host worker setting")
		// Auto-start coordinator if configured
		if a.service.config.HostWorkerEnabled {
			go func() {
				time.Sleep(2 * time.Second)
				a.service.StartHostWorker()
			}()
		}
	}
	log.Info().Msg("Wails startup callback complete")
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) {
	log.Info().Msg("Shutting down NEURON desktop application")
	a.service.Shutdown()
	a.cancel()
}

// createMenu creates the application menu
func (a *App) createMenu() {
	// File menu
	fileMenu := menu.NewMenu()
	fileMenu.AddText("New Cluster", keys.CmdOrCtrl("n"), func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:new-cluster", nil)
	})
	fileMenu.AddText("Join Cluster", keys.CmdOrCtrl("j"), func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:join-cluster", nil)
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Settings", keys.CmdOrCtrl(","), func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:settings", nil)
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Quit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		wailsRuntime.Quit(a.ctx)
	})

	// Cluster menu
	clusterMenu := menu.NewMenu()
	clusterMenu.AddText("Start Coordinator", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:start-coordinator", nil)
	})
	clusterMenu.AddText("Stop Coordinator", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:stop-coordinator", nil)
	})
	clusterMenu.AddSeparator()
	clusterMenu.AddText("Start Host Worker", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:start-host-worker", nil)
	})
	clusterMenu.AddText("Stop Host Worker", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:stop-host-worker", nil)
	})
	clusterMenu.AddSeparator()
	clusterMenu.AddText("Discover Clusters", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:discover-clusters", nil)
	})

	// View menu
	viewMenu := menu.NewMenu()
	viewMenu.AddText("Overview", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:overview", nil)
	})
	viewMenu.AddText("Cluster", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:cluster", nil)
	})
	viewMenu.AddText("Computers", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:computers", nil)
	})
	viewMenu.AddText("Jobs", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:jobs", nil)
	})
	viewMenu.AddText("Adapters", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:adapters", nil)
	})
	viewMenu.AddText("Security", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:security", nil)
	})
	viewMenu.AddText("Activity", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:activity", nil)
	})
	viewMenu.AddText("Applications", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:applications", nil)
	})
	viewMenu.AddText("Settings", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:settings", nil)
	})

	// Help menu
	helpMenu := menu.NewMenu()
	helpMenu.AddText("Check for Updates", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:check-updates", nil)
	})
	helpMenu.AddSeparator()
	helpMenu.AddText("About NEURON", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:about", nil)
	})
	helpMenu.AddText("Documentation", nil, func(_ *menu.CallbackData) {
		wailsRuntime.BrowserOpenURL(a.ctx, "https://github.com/VivekRay19/NEXUS")
	})
	helpMenu.AddText("Report Issue", nil, func(_ *menu.CallbackData) {
		wailsRuntime.BrowserOpenURL(a.ctx, "https://github.com/VivekRay19/NEXUS/issues")
	})

	// Main menu
	mainMenu := menu.NewMenu()
	mainMenu.AddSubmenu("File")
	mainMenu.AddSubmenu("Cluster")
	mainMenu.AddSubmenu("View")
	mainMenu.AddSubmenu("Help")

	wailsRuntime.MenuSetApplicationMenu(a.ctx, mainMenu)
	a.menu = mainMenu
}

// setupSingleInstance ensures only one instance of the app runs
func (a *App) setupSingleInstance() {
	// Create a lock file
	dataDir := a.service.GetDataDir()
	lockFile := filepath.Join(dataDir.Value, "neuron.lock")
	if _, err := os.Stat(lockFile); err == nil {
		// Lock file exists, check if process is still running
		if _, err := os.ReadFile(lockFile); err == nil {
			// Try to connect to existing instance
			// For now, just log warning
			log.Warn().Msg("Another instance may be running")
		}
	}

	// Write our PID
	pid := os.Getpid()
	os.WriteFile(lockFile, []byte(fmt.Sprintf("%d", pid)), 0644)

	// Remove lock file on exit
	go func() {
		<-a.ctx.Done()
		os.Remove(lockFile)
	}()
}

// isFirstRun checks if this is the first run
func (a *App) isFirstRun() bool {
	configPath := a.service.GetConfigPath()
	if _, err := os.Stat(configPath.Value); os.IsNotExist(err) {
		return true
	}
	return false
}

// backgroundTasks runs periodic background tasks
func (a *App) backgroundTasks() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.updateTrayStatus()
			a.checkForUpdates()
			a.sendPeriodicUpdate()
		}
	}
}

// updateTrayStatus updates the system tray tooltip (stub - system tray not available in this Wails version)
func (a *App) updateTrayStatus() {
	// System tray functionality not available in this Wails version
	// status := a.service.GetApplicationStatus()

	// coordinatorState := "Offline"
	// if coord, ok := status["coordinator"].(map[string]any); ok {
	// 	if running, ok := coord["running"].(bool); ok && running {
	// 		coordinatorState = "Running"
	// 	}
	// }

	// workerStatus := "Offline"
	// if hw, ok := status["host_worker"].(map[string]any); ok {
	// 	if running, ok := hw["running"].(bool); ok && running {
	// 		workerStatus = "Active"
	// 	}
	// }

	// tooltip := fmt.Sprintf("NEURON - Coordinator: %s, Worker: %s", coordinatorState, workerStatus)
	// wailsRuntime.SystemTraySetTooltip(a.ctx, tooltip)
}

// checkForUpdates checks for application updates
func (a *App) checkForUpdates() {
	if !a.service.config.CheckUpdates {
		return
	}

	// Only check once per day
	// TODO: Implement actual update checking
}

// sendPeriodicUpdate sends periodic state updates to the frontend
func (a *App) sendPeriodicUpdate() {
	status := a.service.GetApplicationStatus()
	wailsRuntime.EventsEmit(a.ctx, "state:update", status)
}

// OnDomReady is called when the frontend DOM is ready
func (a *App) OnDomReady(ctx context.Context) {
	log.Info().Msg("6. Frontend DOM ready")
	// Initial state
	status := a.service.GetApplicationStatus()
	wailsRuntime.EventsEmit(ctx, "state:initial", status)
	log.Info().Msg("7. Application ready - initial state emitted")
}

// OnWindowClose is called when the window is about to close
func (a *App) OnWindowClose(ctx context.Context) bool {
	if a.service.config.CloseToTray {
		// Hide window instead of closing
		wailsRuntime.WindowHide(ctx)
		return false // Prevent close
	}
	return true // Allow close
}

// OnSecondInstanceLaunch is called when a second instance is launched
func (a *App) OnSecondInstanceLaunch(ctx context.Context) {
	// Focus existing window
	wailsRuntime.WindowShow(ctx)
	wailsRuntime.WindowCenter(ctx)
}

// Getters for frontend
func (a *App) GetApplicationStatus() ClusterStatusDTO {
	return a.service.GetApplicationStatus()
}

func (a *App) GetClusterStatus() ClusterStatusDTO {
	return a.service.GetClusterStatus()
}

func (a *App) GetWorkers() []WorkerDTO {
	return a.service.GetWorkers()
}

func (a *App) GetJobs() []JobDTO {
	return a.service.GetJobs()
}

func (a *App) GetJob(jobID string) (JobDTO, bool) {
	return a.service.GetJob(jobID)
}

func (a *App) GetJobTasks(jobID string) []TaskDTO {
	return a.service.GetJobTasks(jobID)
}

func (a *App) SubmitJob(jobType string, config SubmitJobConfig, taskBatchSize int) (string, error) {
	return a.service.SubmitJob(jobType, config, taskBatchSize)
}

func (a *App) SubmitWorkload(request SubmitWorkloadRequest) (string, error) {
	return a.service.SubmitWorkload(request)
}

func (a *App) CancelJob(jobID string) error {
	return a.service.CancelJob(jobID)
}

func (a *App) GetAdapters() []AdapterDTO {
	return a.service.GetAdapters()
}

func (a *App) GetSecurityStatus() SecurityStatusDTO {
	return a.service.GetSecurityStatus()
}

func (a *App) GetAuditEvents(limit int) []AuditEventDTO {
	return a.service.GetAuditEvents(limit)
}

func (a *App) GetActivity(limit int) []ActivityEventDTO {
	return a.service.GetActivity(limit)
}

func (a *App) StartCoordinator(config map[string]string) (ProcessStatusDTO, error) {
	return a.service.StartCoordinator(config)
}

func (a *App) StopCoordinator() error {
	return a.service.StopCoordinator()
}

func (a *App) StartHostWorker() (ProcessStatusDTO, error) {
	return a.service.StartHostWorker()
}

func (a *App) StopHostWorker() error {
	return a.service.StopHostWorker()
}

func (a *App) GetSettings() AppSettingsDTO {
	return a.service.GetSettings()
}

func (a *App) SaveSettings(settings AppSettingsDTO) error {
	return a.service.SaveSettings(settings)
}

func (a *App) CheckForUpdates() (VersionInfoDTO, error) {
	return a.service.CheckForUpdates()
}

func (a *App) GetDiscoveredCoordinators() []DiscoveredCoordinatorDTO {
	return a.service.GetDiscoveredCoordinators()
}

// Discovery service methods
func (a *App) GetDiscoveredApplications() []DiscoveredApplicationDTO {
	if a.service.appDiscoverySvc == nil {
		return []DiscoveredApplicationDTO{}
	}
	return a.toDiscoveredApplicationDTOs(a.service.appDiscoverySvc.GetApplicationsWithAssessments())
}

func (a *App) GetApplicationDetail(exePath string) *DiscoveredApplicationDTO {
	if a.service.appDiscoverySvc == nil {
		return nil
	}
	detail := a.service.appDiscoverySvc.GetApplicationDetail(exePath)
	return a.toDiscoveredApplicationDetailDTO(detail)
}

func (a *App) GetDiscoveryStatus() DiscoveryStatusDTO {
	if a.service.appDiscoverySvc == nil {
		return DiscoveryStatusDTO{Started: false}
	}
	return a.toDiscoveryStatusDTO(a.service.appDiscoverySvc.GetStatus())
}

func (a *App) StartDiscovery() error {
	if a.service.appDiscoverySvc == nil {
		return nil
	}
	return a.service.appDiscoverySvc.Start(a.ctx)
}

func (a *App) StopDiscovery() error {
	if a.service.appDiscoverySvc == nil {
		return nil
	}
	return a.service.appDiscoverySvc.Stop()
}

func (a *App) GetOffloadRecommendations() []OffloadRecommendationDTO {
	if a.service.appDiscoverySvc == nil {
		return []OffloadRecommendationDTO{}
	}
	wi := a.service.appDiscoverySvc.GetWorkloadIntelligence()
	if wi == nil {
		return []OffloadRecommendationDTO{}
	}
	assessments := wi.GetOffloadRecommendations(a.ctx)
	result := make([]OffloadRecommendationDTO, 0, len(assessments))
	for _, assessment := range assessments {
		result = append(result, OffloadRecommendationDTO{
			ApplicationID:       assessment.ApplicationID,
			ApplicationName:     assessment.ApplicationName,
			Category:            string(assessment.Category),
			WorkloadPotential:   WorkloadPotential(assessment.WorkloadPotential),
			Confidence:          assessment.Confidence,
			RecommendedAdapters: a.toAdapterInfoDTOs(assessment.RecommendedAdapters),
			ResourceEstimate:    a.toResourceEstimateDTO(assessment.ResourceEstimate),
			OffloadBenefits:     a.toOffloadBenefitsDTO(assessment.OffloadBenefits),
			Constraints:         assessment.Constraints,
			AssessedAt:          assessment.AssessedAt.Format(time.RFC3339),
		})
	}
	return result
}

// M17: Workload Compatibility & Offloading Intelligence Methods

// GetWorkloadCompatibility returns detailed compatibility analysis for an application
func (a *App) GetWorkloadCompatibility(appID string) *WorkloadCompatibilityDTO {
	if a.service.appDiscoverySvc == nil {
		return nil
	}

	// Find the application
	apps := a.service.appDiscoverySvc.GetApplicationsWithAssessments()
	var targetApp map[string]any
	for _, app := range apps {
		if app["id"] == appID || app["executable_path"] == appID {
			targetApp = app
			break
		}
	}

	if targetApp == nil {
		return nil
	}

	// Get the discovered application detail
	exePath := getString(targetApp, "executable_path")
	detail := a.service.appDiscoverySvc.GetApplicationDetail(exePath)
	if detail == nil {
		return nil
	}

	// Use the compatibility engine if available
	wi := a.service.appDiscoverySvc.GetWorkloadIntelligence()
	if wi == nil {
		return nil
	}

	// Get the matcher for adapter compatibility
	matcher := a.service.appDiscoverySvc.GetAdapterMatcher()
	if matcher == nil {
		return nil
	}

	// Get the application from process discovery
	procDisc := a.service.appDiscoverySvc.GetProcessDiscovery()
	if procDisc == nil {
		return nil
	}

	appDetail, ok := procDisc.GetApplication(exePath)
	if !ok {
		return nil
	}

	// Evaluate compatibility
	ce := discovery.NewCompatibilityEngine(
		a.service.coord.AdapterRegistry(),
		a.service.coord,
		procDisc,
		wi,
		discovery.DefaultCompatibilityEngineConfig(),
	)

	compat, err := ce.EvaluateCompatibility(a.ctx, appDetail)
	if err != nil {
		return nil
	}

	return a.toWorkloadCompatibilityDTO(compat)
}

// GetDecompositionPlan returns the decomposition plan for an application
func (a *App) GetDecompositionPlan(appID string) *DecompositionPlanDTO {
	if a.service.appDiscoverySvc == nil {
		return nil
	}

	// Find the application
	apps := a.service.appDiscoverySvc.GetApplicationsWithAssessments()
	var targetApp map[string]any
	for _, app := range apps {
		if app["id"] == appID || app["executable_path"] == appID {
			targetApp = app
			break
		}
	}

	if targetApp == nil {
		return nil
	}

	exePath := getString(targetApp, "executable_path")
	procDisc := a.service.appDiscoverySvc.GetProcessDiscovery()
	if procDisc == nil {
		return nil
	}

	appDetail, ok := procDisc.GetApplication(exePath)
	if !ok {
		return nil
	}

	// Get the best matching adapter
	matcher := a.service.appDiscoverySvc.GetAdapterMatcher()
	if matcher == nil {
		return nil
	}

	match := matcher.MatchApplication(a.ctx, appDetail)
	if match == nil || match.Compatible == false {
		return nil
	}

	// Get adapter registration
	registry := a.service.coord.AdapterRegistry()
	reg, ok := registry.GetRegistration(match.AdapterID)
	if !ok {
		return nil
	}

	// Generate decomposition plan
	de := discovery.NewDecompositionEngine()
	plan := de.GetDecompositionPlan(a.ctx, appDetail, &reg)

	return a.toDecompositionPlanDTO(plan)
}

// GetOffloadBenefitEstimate returns the benefit estimate for offloading an application
func (a *App) GetOffloadBenefitEstimate(appID string) *OffloadBenefitEstimateDTO {
	if a.service.appDiscoverySvc == nil {
		return nil
	}

	// Find the application
	apps := a.service.appDiscoverySvc.GetApplicationsWithAssessments()
	var targetApp map[string]any
	for _, app := range apps {
		if app["id"] == appID || app["executable_path"] == appID {
			targetApp = app
			break
		}
	}

	if targetApp == nil {
		return nil
	}

	exePath := getString(targetApp, "executable_path")
	procDisc := a.service.appDiscoverySvc.GetProcessDiscovery()
	if procDisc == nil {
		return nil
	}

	appDetail, ok := procDisc.GetApplication(exePath)
	if !ok {
		return nil
	}

	// Get compatibility first
	wi := a.service.appDiscoverySvc.GetWorkloadIntelligence()
	if wi == nil {
		return nil
	}

	matcher := a.service.appDiscoverySvc.GetAdapterMatcher()
	if matcher == nil {
		return nil
	}

	match := matcher.MatchApplication(a.ctx, appDetail)
	if match == nil || match.Compatible == false {
		return nil
	}

	registry := a.service.coord.AdapterRegistry()
	_, ok = registry.GetRegistration(match.AdapterID)
	if !ok {
		return nil
	}

	ce := discovery.NewCompatibilityEngine(
		a.service.coord.AdapterRegistry(),
		a.service.coord,
		procDisc,
		wi,
		discovery.DefaultCompatibilityEngineConfig(),
	)

	compat, err := ce.EvaluateCompatibility(a.ctx, appDetail)
	if err != nil {
		return nil
	}

	// Generate benefit estimate
	be := discovery.NewBenefitEstimator(a.service.coord, a.service.coord.AdapterRegistry(), discovery.DefaultEstimatorConfig())
	estimate := be.EstimateOffloadBenefits(a.ctx, appDetail, compat)

	return a.toOffloadBenefitEstimateDTO(estimate)
}

// GetClusterCapacity returns the cluster capacity for workload scheduling
func (a *App) GetClusterCapacity() *ClusterCapacityDTO {
	if a.service.coord == nil {
		return nil
	}

	wcm := coordinator.NewWorkerCapabilityMatcher(a.service.coord)
	capacity := wcm.GetClusterCapacity(a.ctx)

	return a.toClusterCapacityDTO(capacity)
}

// GetCompatibleWorkers returns workers compatible with a workload
func (a *App) GetCompatibleWorkers(appID string) []WorkerCapabilitiesDTO {
	if a.service.appDiscoverySvc == nil || a.service.coord == nil {
		return []WorkerCapabilitiesDTO{}
	}

	// Find the application
	apps := a.service.appDiscoverySvc.GetApplicationsWithAssessments()
	var targetApp map[string]any
	for _, app := range apps {
		if app["id"] == appID || app["executable_path"] == appID {
			targetApp = app
			break
		}
	}

	if targetApp == nil {
		return []WorkerCapabilitiesDTO{}
	}

	exePath := getString(targetApp, "executable_path")
	procDisc := a.service.appDiscoverySvc.GetProcessDiscovery()
	if procDisc == nil {
		return []WorkerCapabilitiesDTO{}
	}

	appDetail, ok := procDisc.GetApplication(exePath)
	if !ok {
		return []WorkerCapabilitiesDTO{}
	}

	matcher := a.service.appDiscoverySvc.GetAdapterMatcher()
	if matcher == nil {
		return []WorkerCapabilitiesDTO{}
	}

	match := matcher.MatchApplication(a.ctx, appDetail)
	if match == nil || match.Compatible == false {
		return []WorkerCapabilitiesDTO{}
	}

	registry := a.service.coord.AdapterRegistry()
	_, ok = registry.GetRegistration(match.AdapterID)
	if !ok {
		return []WorkerCapabilitiesDTO{}
	}

	ce := discovery.NewCompatibilityEngine(
		a.service.coord.AdapterRegistry(),
		a.service.coord,
		procDisc,
		a.service.appDiscoverySvc.GetWorkloadIntelligence(),
		discovery.DefaultCompatibilityEngineConfig(),
	)

	compat, err := ce.EvaluateCompatibility(a.ctx, appDetail)
	if err != nil {
		return []WorkerCapabilitiesDTO{}
	}

	wcm := coordinator.NewWorkerCapabilityMatcher(a.service.coord)
	requirements := a.toAdapterResourceRequirements(compat.ResourceCompatibility.Required)
	workers := wcm.GetCompatibleWorkers(a.ctx, compat.WorkloadType, requirements)

	result := make([]WorkerCapabilitiesDTO, 0, len(workers))
	for _, w := range workers {
		result = append(result, a.toWorkerCapabilitiesDTO(w))
	}

	return result
}

// Conversion methods for M17 types

func (a *App) toWorkloadCompatibilityDTO(compat *discovery.WorkloadCompatibility) *WorkloadCompatibilityDTO {
	dto := &WorkloadCompatibilityDTO{
		ApplicationID:     compat.ApplicationID,
		ApplicationName:   compat.ApplicationName,
		AdapterID:         compat.AdapterID,
		AdapterName:       compat.AdapterName,
		WorkloadType:      compat.WorkloadType,
		Outcome:           CompatibilityOutcomeDTO(compat.Outcome),
		OverallConfidence: compat.OverallConfidence,
		AssessedAt:        compat.AssessedAt.Format(time.RFC3339),
		Constraints:       compat.Constraints,
		Recommendations:   compat.Recommendations,
	}

	// Requirement checks
	dto.RequirementChecks = make([]RequirementValidationDTO, 0, len(compat.RequirementChecks))
	for _, check := range compat.RequirementChecks {
		dto.RequirementChecks = append(dto.RequirementChecks, RequirementValidationDTO{
			Requirement: check.Requirement,
			Category:    check.Category,
			Satisfied:   check.Satisfied,
			Required:    check.Required,
			Available:   check.Available,
			Details:     check.Details,
			Severity:    string(check.Severity),
		})
	}

	// Decomposition
	if compat.Decomposition != nil {
		dto.Decomposition = a.toDecompositionPlanDTO(compat.Decomposition)
	}

	// Resource compatibility
	dto.ResourceCompatibility = a.toResourceCompatibilityDTO(&compat.ResourceCompatibility)

	// Security compatibility
	dto.SecurityCompatibility = a.toSecurityCompatibilityDTO(&compat.SecurityCompatibility)

	// Version compatibility
	dto.VersionCompatibility = a.toVersionCompatibilityDTO(&compat.VersionCompatibility)

	// Runtime compatibility
	dto.RuntimeCompatibility = a.toRuntimeCompatibilityDTO(&compat.RuntimeCompatibility)

	return dto
}

func (a *App) toDecompositionPlanDTO(plan *discovery.DecompositionPlan) *DecompositionPlanDTO {
	if plan == nil {
		return nil
	}

	dto := &DecompositionPlanDTO{
		Supported:                plan.Supported,
		SelectedStrategy:         DecompositionStrategyDTO(plan.SelectedStrategy),
		TaskCount:                plan.TaskCount,
		IndependenceLevel:        plan.IndependenceLevel,
		InputPartitioning:        PartitioningSchemeDTO(plan.InputPartitioning),
		OutputAggregation:        AggregationSchemeDTO(plan.OutputAggregation),
		RetrySafe:                plan.RetrySafe,
		Checkpointable:           plan.Checkpointable,
		DeterministicAggregation: plan.DeterministicAggregation,
		EstimatedOverhead:        plan.EstimatedOverhead,
		EstimatedTaskCount:       plan.EstimatedTaskCount,
		Constraints:              plan.Constraints,
		Assumptions:              plan.Assumptions,
		GeneratedAt:              plan.GeneratedAt.Format(time.RFC3339),
	}

	// Strategies
	dto.Strategies = make([]DecompositionStrategyDTO, 0, len(plan.Strategies))
	for _, s := range plan.Strategies {
		dto.Strategies = append(dto.Strategies, DecompositionStrategyDTO(s))
	}

	// Tasks
	dto.Tasks = make([]DecompositionTaskDTO, 0, len(plan.Tasks))
	for _, t := range plan.Tasks {
		dto.Tasks = append(dto.Tasks, DecompositionTaskDTO{
			TaskID:               t.TaskID,
			InputPartition:       a.toPartitionInfoDTO(&t.InputPartition),
			OutputExpectation:    a.toOutputInfoDTO(&t.OutputExpectation),
			RequiredResources:    a.toResourceRequirementsDTO(&t.RequiredResources),
			Dependencies:         t.Dependencies,
			Retryable:            t.Retryable,
			Checkpointable:       t.Checkpointable,
			EstimatedDurationSec: int64(t.EstimatedDuration.Seconds()),
			Priority:             t.Priority,
		})
	}

	// Partitioning details
	dto.InputPartitioningDetails = PartitioningDetailsDTO{
		Scheme:              PartitioningSchemeDTO(plan.InputPartitioningDetails.Scheme),
		PartitionCount:      plan.InputPartitioningDetails.PartitionCount,
		PartitionSizeBytes:  plan.InputPartitioningDetails.PartitionSizeBytes,
		PartitionOverheadMs: plan.InputPartitioningDetails.PartitionOverheadMs,
		Dependencies:        plan.InputPartitioningDetails.Dependencies,
		RequiresShuffle:     plan.InputPartitioningDetails.RequiresShuffle,
	}

	// Aggregation details
	dto.OutputAggregationDetails = AggregationDetailsDTO{
		Scheme:              AggregationSchemeDTO(plan.OutputAggregationDetails.Scheme),
		AggregationTimeMs:   plan.OutputAggregationDetails.AggregationTimeMs,
		IntermediateSizeMB:  plan.OutputAggregationDetails.IntermediateSizeMB,
		FinalOutputSizeMB:   plan.OutputAggregationDetails.FinalOutputSizeMB,
		RequiresCoordinator: plan.OutputAggregationDetails.RequiresCoordinator,
	}

	return dto
}

func (a *App) toPartitionInfoDTO(p *discovery.PartitionInfo) PartitionInfoDTO {
	return PartitionInfoDTO{
		PartitionID:     p.PartitionID,
		Scheme:          PartitioningSchemeDTO(p.Scheme),
		StartOffset:     p.StartOffset,
		EndOffset:       p.EndOffset,
		SizeBytes:       p.SizeBytes,
		Metadata:        p.Metadata,
		RequiresShuffle: p.RequiresShuffle,
	}
}

func (a *App) toOutputInfoDTO(o *discovery.OutputInfo) OutputInfoDTO {
	return OutputInfoDTO{
		PartitionID:    o.PartitionID,
		Scheme:         AggregationSchemeDTO(o.Scheme),
		ExpectedSizeMB: o.ExpectedSizeMB,
		Format:         o.Format,
		RequiresMerge:  o.RequiresMerge,
	}
}

func (a *App) toResourceRequirementsDTO(r *discovery.ResourceRequirements) ResourceRequirementsDTO {
	return ResourceRequirementsDTO{
		CPUCores:             r.CPUCores,
		MemoryBytes:          r.MemoryBytes,
		DiskBytes:            r.DiskBytes,
		GPUCount:             r.GPUCount,
		PreferredCPUCores:    r.PreferredCPUCores,
		PreferredMemoryBytes: r.PreferredMemoryBytes,
		PreferredDiskBytes:   r.PreferredDiskBytes,
		OS:                   r.OS,
		Arch:                 r.Arch,
		Tags:                 r.Tags,
	}
}

func (a *App) toResourceCompatibilityDTO(rc *discovery.ResourceCompatibility) ResourceCompatibilityDTO {
	dto := ResourceCompatibilityDTO{
		Compatible:     rc.Compatible,
		TotalAvailable: a.toResourceRequirementsDTO(&rc.TotalAvailable),
		Required:       a.toResourceRequirementsDTO(&rc.Required),
		Shortfall:      a.toResourceRequirementsDTO(&rc.Shortfall),
		UtilizationPct: rc.UtilizationPct,
		Bottleneck:     rc.Bottleneck,
	}

	dto.WorkerMatches = make([]WorkerResourceMatchDTO, 0, len(rc.WorkerMatches))
	for _, wm := range rc.WorkerMatches {
		dto.WorkerMatches = append(dto.WorkerMatches, WorkerResourceMatchDTO{
			WorkerID:         wm.WorkerID,
			Hostname:         wm.Hostname,
			Available:        a.toResourceRequirementsDTO(&wm.Available),
			Matched:          wm.Matched,
			UtilizationPct:   wm.UtilizationPct,
			MissingResources: wm.MissingResources,
			GPUAvailable:     wm.GPUAvailable,
		})
	}

	return dto
}

func (a *App) toSecurityCompatibilityDTO(sc *discovery.SecurityCompatibility) SecurityCompatibilityDTO {
	return SecurityCompatibilityDTO{
		Compatible:       sc.Compatible,
		RequiredTrust:    string(sc.RequiredTrust),
		AdapterTrust:     string(sc.AdapterTrust),
		PermissionGaps:   sc.PermissionGaps,
		PolicyViolations: sc.PolicyViolations,
		IsolationGap:     sc.IsolationGap,
		Details:          sc.Details,
	}
}

func (a *App) toVersionCompatibilityDTO(vc *discovery.VersionCompatibility) VersionCompatibilityDTO {
	return VersionCompatibilityDTO{
		Compatible:     vc.Compatible,
		ApplicationVer: vc.ApplicationVer,
		AdapterVer:     vc.AdapterVer,
		MinAdapterVer:  vc.MinAdapterVer,
		MaxAdapterVer:  vc.MaxAdapterVer,
		Details:        vc.Details,
	}
}

func (a *App) toRuntimeCompatibilityDTO(rc *discovery.RuntimeCompatibility) RuntimeCompatibilityDTO {
	return RuntimeCompatibilityDTO{
		Compatible:       rc.Compatible,
		ApplicationOS:    rc.ApplicationOS,
		WorkerOS:         rc.WorkerOS,
		ApplicationArch:  rc.ApplicationArch,
		WorkerArch:       rc.WorkerArch,
		RuntimeVersion:   rc.RuntimeVersion,
		RequiredRuntime:  rc.RequiredRuntime,
		MissingRuntimes:  rc.MissingRuntimes,
		ContainerSupport: rc.ContainerSupport,
		Details:          rc.Details,
	}
}

func (a *App) toOffloadBenefitEstimateDTO(est *discovery.OffloadBenefitEstimate) *OffloadBenefitEstimateDTO {
	dto := &OffloadBenefitEstimateDTO{
		ApplicationID:   est.ApplicationID,
		ApplicationName: est.ApplicationName,
		WorkloadType:    est.WorkloadType,

		LocalExecutionTimeSec:     est.LocalExecutionTimeSec,
		LocalExecutionUncertainty: a.toUncertaintyDTO(&est.LocalExecutionUncertainty),
		LocalExecutionSource:      EstimateSourceDTO(est.LocalExecutionSource),

		DistributedExecutionTimeSec: est.DistributedExecutionTimeSec,
		DistributedUncertainty:      a.toUncertaintyDTO(&est.DistributedUncertainty),
		DistributedSource:           EstimateSourceDTO(est.DistributedSource),

		EstimatedSpeedup:      est.EstimatedSpeedup,
		SpeedupUncertainty:    a.toUncertaintyDTO(&est.SpeedupUncertainty),
		EstimatedTimeSavedSec: est.EstimatedTimeSavedSec,
		TimeSavedUncertainty:  a.toUncertaintyDTO(&est.TimeSavedUncertainty),

		CommunicationOverheadSec: est.CommunicationOverheadSec,
		SchedulingOverheadSec:    est.SchedulingOverheadSec,
		SerializationOverheadSec: est.SerializationOverheadSec,
		TotalOverheadSec:         est.TotalOverheadSec,
		OverheadUncertainty:      a.toUncertaintyDTO(&est.OverheadUncertainty),

		BreakEvenTaskCount:  est.BreakEvenTaskCount,
		BreakEvenDataSizeMB: est.BreakEvenDataSizeMB,
		BreakEvenConfidence: est.BreakEvenConfidence,

		LocalCPUFreedPercent:    est.LocalCPUFreedPercent,
		LocalMemoryFreedPercent: est.LocalMemoryFreedPercent,
		LocalGPUFreedPercent:    est.LocalGPUFreedPercent,

		EstimatedCostUSD: est.EstimatedCostUSD,
		CostUncertainty:  a.toUncertaintyDTO(&est.CostUncertainty),

		OverallConfidence:     est.OverallConfidence,
		GeneratedAt:           est.GeneratedAt.Format(time.RFC3339),
		ValidUntil:            est.ValidUntil.Format(time.RFC3339),
		EstimatorVersion:      est.EstimatorVersion,
		BenefitClassification: discovery.NewBenefitEstimator(nil, nil, nil).GetBenefitClassification(est),
	}

	dto.ConfidenceFactors = make([]ConfidenceFactorDTO, 0, len(est.ConfidenceFactors))
	for _, f := range est.ConfidenceFactors {
		dto.ConfidenceFactors = append(dto.ConfidenceFactors, ConfidenceFactorDTO{
			Name:        f.Name,
			Value:       f.Value,
			Weight:      f.Weight,
			Description: f.Description,
		})
	}

	return dto
}

func (a *App) toUncertaintyDTO(u *discovery.Uncertainty) UncertaintyDTO {
	if u == nil {
		return UncertaintyDTO{}
	}
	dto := UncertaintyDTO{
		LowerBound:   u.LowerBound,
		UpperBound:   u.UpperBound,
		Confidence:   u.Confidence,
		Distribution: u.Distribution,
	}
	dto.Factors = make([]UncertaintyFactorDTO, 0, len(u.Factors))
	for _, f := range u.Factors {
		dto.Factors = append(dto.Factors, UncertaintyFactorDTO{
			Name:        f.Name,
			Impact:      f.Impact,
			Description: f.Description,
		})
	}
	return dto
}

func (a *App) toAdapterResourceRequirements(r discovery.ResourceRequirements) adapter.ResourceRequirements {
	return adapter.ResourceRequirements{
		CPUCores:             r.CPUCores,
		MemoryBytes:          r.MemoryBytes,
		DiskBytes:            r.DiskBytes,
		GPUCount:             r.GPUCount,
		PreferredCPUCores:    r.PreferredCPUCores,
		PreferredMemoryBytes: r.PreferredMemoryBytes,
		PreferredDiskBytes:   r.PreferredDiskBytes,
		OS:                   r.OS,
		Arch:                 r.Arch,
		Tags:                 r.Tags,
	}
}

func (a *App) toClusterCapacityDTO(cc *coordinator.ClusterCapacity) *ClusterCapacityDTO {
	return &ClusterCapacityDTO{
		TotalWorkers:         cc.TotalWorkers,
		OnlineWorkers:        cc.OnlineWorkers,
		TotalCPUCores:        cc.TotalCPUCores,
		AvailableCPUCores:    cc.AvailableCPUCores,
		TotalMemoryMB:        cc.TotalMemoryMB,
		AvailableMemoryMB:    cc.AvailableMemoryMB,
		TotalDiskMB:          cc.TotalDiskMB,
		AvailableDiskMB:      cc.AvailableDiskMB,
		TotalGPUs:            cc.TotalGPUs,
		TotalGPUVRAMMB:       cc.TotalGPUVRAMMB,
		AvailableGPUVRAMMB:   cc.AvailableGPUVRAMMB,
		TotalSlots:           cc.TotalSlots,
		AvailableSlots:       cc.AvailableSlots,
		WorkloadTypeCapacity: cc.WorkloadTypeCapacity,
		ByOS:                 cc.ByOS,
		ByArch:               cc.ByArch,
		LastUpdated:          cc.LastUpdated.Format(time.RFC3339),
	}
}

func (a *App) toWorkerCapabilitiesDTO(wc *coordinator.WorkerCapabilities) WorkerCapabilitiesDTO {
	dto := WorkerCapabilitiesDTO{
		WorkerID:               wc.WorkerID,
		Hostname:               wc.Hostname,
		CPUCores:               int(wc.CPUCores),
		AvailableCPU:           wc.AvailableCPU,
		TotalMemoryMB:          wc.TotalMemoryMB,
		AvailableMemoryMB:      wc.AvailableMemoryMB,
		TotalDiskMB:            wc.TotalDiskMB,
		AvailableDiskMB:        wc.AvailableDiskMB,
		OS:                     wc.OS,
		Arch:                   wc.Arch,
		MaxConcurrentTasks:     int(wc.MaxConcurrentTasks),
		AvailableSlots:         int(wc.AvailableSlots),
		CurrentLoad:            wc.CurrentLoad,
		SupportedWorkloadTypes: wc.SupportedWorkloadTypes,
		LastUpdated:            wc.LastUpdated.Format(time.RFC3339),
	}

	dto.GPUInfo = make([]GPUInfoDTO, 0, len(wc.GPUInfo))
	for _, gpu := range wc.GPUInfo {
		dto.GPUInfo = append(dto.GPUInfo, GPUInfoDTO{
			DeviceID:          gpu.DeviceID,
			Name:              gpu.Name,
			VRAMMB:            gpu.VRAMMB,
			ComputeCapability: gpu.ComputeCapability,
			DriverVersion:     gpu.DriverVersion,
			CUDAVersion:       gpu.CUDAVersion,
			UtilizationPct:    gpu.UtilizationPct,
		})
	}

	return dto
}

// Conversion methods for discovery types to DTOs
func (a *App) toAdapterInfoDTOs(adapters []*discovery.AdapterInfo) []AdapterInfoDTO {
	result := make([]AdapterInfoDTO, 0, len(adapters))
	for _, ad := range adapters {
		result = append(result, AdapterInfoDTO{
			ID:                     ad.ID,
			Name:                   ad.Name,
			Version:                ad.Version,
			Description:            ad.Description,
			Publisher:              ad.Publisher,
			Enabled:                ad.Enabled,
			SupportsDiscovery:      ad.SupportsDiscovery,
			SupportsAggregation:    ad.SupportsAggregation,
			SupportsCheckpointing:  ad.SupportsCheckpointing,
			SupportedWorkloadTypes: ad.SupportedWorkloadTypes,
			RequiredCapabilities:   ad.RequiredCapabilities,
			Trusted:                ad.Trusted,
		})
	}
	return result
}

func (a *App) toResourceEstimateDTO(re *discovery.ResourceEstimate) ResourceEstimateDTO {
	if re == nil {
		return ResourceEstimateDTO{}
	}
	return ResourceEstimateDTO{
		EstimatedCPUPercent:  re.EstimatedCPUPercent,
		EstimatedMemoryMB:    re.EstimatedMemoryMB,
		EstimatedGPUMemoryMB: re.EstimatedGPUMemoryMB,
		EstimatedDiskMB:      re.EstimatedDiskMB,
		EstimatedNetworkMBps: re.EstimatedNetworkMBps,
		EstimatedDurationSec: re.EstimatedDurationSec,
		Parallelizability:    re.Parallelizability,
		Checkpointable:       re.Checkpointable,
		PreferredWorkerCount: re.PreferredWorkerCount,
	}
}

func (a *App) toOffloadBenefitsDTO(ob *discovery.OffloadBenefits) OffloadBenefitsDTO {
	if ob == nil {
		return OffloadBenefitsDTO{}
	}
	return OffloadBenefitsDTO{
		EstimatedSpeedup:      ob.EstimatedSpeedup,
		EstimatedTimeSavedSec: ob.EstimatedTimeSavedSec,
		LocalResourceFreed:    ob.LocalResourceFreed,
		CostEstimate:          ob.CostEstimate,
		Confidence:            ob.Confidence,
	}
}

// Conversion helper methods for discovery service
func (a *App) toDiscoveredApplicationDTOs(apps []map[string]any) []DiscoveredApplicationDTO {
	result := make([]DiscoveredApplicationDTO, 0, len(apps))
	for _, app := range apps {
		dto := a.toDiscoveredApplicationDTO(app)
		result = append(result, dto)
	}
	return result
}

func (a *App) toDiscoveredApplicationDTO(app map[string]any) DiscoveredApplicationDTO {
	dto := DiscoveredApplicationDTO{
		ID:                getString(app, "id"),
		Name:              getString(app, "name"),
		DisplayName:       getString(app, "display_name"),
		Category:          getString(app, "category"),
		ExecutablePath:    getString(app, "executable_path"),
		CategoryLabel:     getString(app, "category_label"),
		WorkloadPotential: WorkloadPotential(getString(app, "workload_potential")),
		ProcessCount:      getInt(app, "process_count"),
		CPUPercent:        getFloat64(app, "cpu_percent"),
		MemoryPercent:     getFloat64(app, "memory_percent"),
		LastSeen:          getString(app, "last_seen"),
	}

	if am, ok := app["adapter_match"].(map[string]any); ok {
		dto.AdapterMatch = AdapterMatchDTO{
			AdapterID:       getString(am, "adapter_id"),
			AdapterName:     getString(am, "adapter_name"),
			AdapterVersion:  getString(am, "adapter_version"),
			Trusted:         getBool(am, "trusted"),
			Compatible:      getBool(am, "compatible"),
			RequiredCaps:    getStringSlice(am, "required_caps"),
			AvailableCaps:   getStringSlice(am, "available_caps"),
			MatchConfidence: getFloat64(am, "match_confidence"),
			MatchReason:     getString(am, "match_reason"),
		}
	}

	if assessment, ok := app["assessment"].(map[string]any); ok {
		dto.Assessment = a.toWorkloadAssessmentDTO(assessment)
	}

	if processes, ok := app["processes"].([]any); ok {
		dto.Processes = make([]DiscoveredProcessDTO, 0, len(processes))
		for _, p := range processes {
			if proc, ok := p.(map[string]any); ok {
				dto.Processes = append(dto.Processes, DiscoveredProcessDTO{
					PID:           int32(getInt(proc, "pid")),
					Name:          getString(proc, "name"),
					ExePath:       getString(proc, "exe_path"),
					CmdLine:       getString(proc, "cmd_line"),
					PPID:          int32(getInt(proc, "ppid")),
					CPUPercent:    getFloat64(proc, "cpu_percent"),
					MemoryPercent: getFloat64(proc, "memory_percent"),
					CreateTime:    getInt64(proc, "create_time"),
					Status:        getString(proc, "status"),
					Username:      getString(proc, "username"),
					Priority:      int32(getInt(proc, "priority")),
					NumThreads:    int32(getInt(proc, "num_threads")),
				})
			}
		}
	}

	if adapters, ok := app["compatible_adapters"].([]any); ok {
		dto.CompatibleAdapters = make([]AdapterInfoDTO, 0, len(adapters))
		for _, ad := range adapters {
			if adapter, ok := ad.(map[string]any); ok {
				dto.CompatibleAdapters = append(dto.CompatibleAdapters, AdapterInfoDTO{
					ID:                     getString(adapter, "id"),
					Name:                   getString(adapter, "name"),
					Version:                getString(adapter, "version"),
					Description:            getString(adapter, "description"),
					Publisher:              getString(adapter, "publisher"),
					Enabled:                getBool(adapter, "enabled"),
					SupportsDiscovery:      getBool(adapter, "supports_discovery"),
					SupportsAggregation:    getBool(adapter, "supports_aggregation"),
					SupportsCheckpointing:  getBool(adapter, "supports_checkpointing"),
					SupportedWorkloadTypes: getStringSlice(adapter, "supported_workload_types"),
					RequiredCapabilities:   getStringSlice(adapter, "required_capabilities"),
					Trusted:                getBool(adapter, "trusted"),
				})
			}
		}
	}

	return dto
}

func (a *App) toWorkloadAssessmentDTO(assessment map[string]any) WorkloadAssessmentDTO {
	dto := WorkloadAssessmentDTO{
		ApplicationID:     getString(assessment, "application_id"),
		ApplicationName:   getString(assessment, "application_name"),
		Category:          getString(assessment, "category"),
		WorkloadPotential: WorkloadPotential(getString(assessment, "workload_potential")),
		Confidence:        getFloat64(assessment, "confidence"),
		Constraints:       getStringSlice(assessment, "constraints"),
		AssessedAt:        getString(assessment, "assessed_at"),
	}

	if recAdapters, ok := assessment["recommended_adapters"].([]any); ok {
		dto.RecommendedAdapters = make([]AdapterInfoDTO, 0, len(recAdapters))
		for _, ad := range recAdapters {
			if adapter, ok := ad.(map[string]any); ok {
				dto.RecommendedAdapters = append(dto.RecommendedAdapters, AdapterInfoDTO{
					ID:                     getString(adapter, "id"),
					Name:                   getString(adapter, "name"),
					Version:                getString(adapter, "version"),
					Description:            getString(adapter, "description"),
					Publisher:              getString(adapter, "publisher"),
					Enabled:                getBool(adapter, "enabled"),
					SupportsDiscovery:      getBool(adapter, "supports_discovery"),
					SupportsAggregation:    getBool(adapter, "supports_aggregation"),
					SupportsCheckpointing:  getBool(adapter, "supports_checkpointing"),
					SupportedWorkloadTypes: getStringSlice(adapter, "supported_workload_types"),
					RequiredCapabilities:   getStringSlice(adapter, "required_capabilities"),
					Trusted:                getBool(adapter, "trusted"),
				})
			}
		}
	}

	if re, ok := assessment["resource_estimate"].(map[string]any); ok {
		dto.ResourceEstimate = ResourceEstimateDTO{
			EstimatedCPUPercent:  getFloat64(re, "estimated_cpu_percent"),
			EstimatedMemoryMB:    getInt64(re, "estimated_memory_mb"),
			EstimatedGPUMemoryMB: getInt64(re, "estimated_gpu_memory_mb"),
			EstimatedDiskMB:      getInt64(re, "estimated_disk_mb"),
			EstimatedNetworkMBps: getFloat64(re, "estimated_network_mbps"),
			EstimatedDurationSec: getInt64(re, "estimated_duration_sec"),
			Parallelizability:    getFloat64(re, "parallelizability"),
			Checkpointable:       getBool(re, "checkpointable"),
			PreferredWorkerCount: getInt(re, "preferred_worker_count"),
		}
	}

	if ob, ok := assessment["offload_benefits"].(map[string]any); ok {
		dto.OffloadBenefits = OffloadBenefitsDTO{
			EstimatedSpeedup:      getFloat64(ob, "estimated_speedup"),
			EstimatedTimeSavedSec: getInt64(ob, "estimated_time_saved_sec"),
			LocalResourceFreed:    getString(ob, "local_resource_freed"),
			CostEstimate:          getFloat64(ob, "cost_estimate"),
			Confidence:            getFloat64(ob, "confidence"),
		}
	}

	return dto
}

func (a *App) toDiscoveredApplicationDetailDTO(detail map[string]any) *DiscoveredApplicationDTO {
	if detail == nil {
		return nil
	}
	dto := a.toDiscoveredApplicationDTO(detail)
	return &dto
}

func (a *App) toDiscoveryStatusDTO(status map[string]any) DiscoveryStatusDTO {
	dto := DiscoveryStatusDTO{
		Started:   getBool(status, "started"),
		StartedAt: getString(status, "started_at"),
		Uptime:    getString(status, "uptime"),
		Config: DiscoveryConfigDTO{
			RefreshInterval:    getString(status, "refresh_interval"),
			EnabledCategories:  getStringSlice(status, "enabled_categories"),
			MinCPUPercent:      getFloat64(status, "min_cpu_percent"),
			MinMemoryPercent:   getFloat64(status, "min_memory_percent"),
			IncludeSystemProcs: getBool(status, "include_system_procs"),
			EnableAdapterMatch: getBool(status, "enable_adapter_match"),
		},
	}

	if pd, ok := status["process_discovery"].(map[string]any); ok {
		dto.ProcessDiscovery.ProcessCount = getInt(pd, "process_count")
		dto.ProcessDiscovery.AppCount = getInt(pd, "app_count")
		dto.ProcessDiscovery.LastScan = getString(pd, "last_scan")
		dto.ProcessDiscovery.ScanCount = int64(getInt(pd, "scan_count"))
	}

	if ar, ok := status["app_registry"].(map[string]any); ok {
		dto.AppRegistry.TotalApplications = getInt(ar, "total_applications")
		dto.AppRegistry.WithAdapters = getInt(ar, "with_adapters")
		if byCat, ok := ar["by_category"].(map[string]any); ok {
			dto.AppRegistry.ByCategory = make(map[string]int)
			for k := range byCat {
				dto.AppRegistry.ByCategory[k] = getInt(byCat, k)
			}
		}
		dto.AppRegistry.TotalProcessRecords = getInt(ar, "total_process_records")
		dto.AppRegistry.LastScan = getString(ar, "last_scan")
	}

	if wi, ok := status["workload_intelligence"].(map[string]any); ok {
		dto.WorkloadIntelligence.TotalAssessments = getInt(wi, "total_assessments")
		dto.WorkloadIntelligence.ReadyToOffload = getInt(wi, "ready_to_offload")
		dto.WorkloadIntelligence.PotentialOffload = getInt(wi, "potential_offload")
	}

	return dto
}

// Helper functions for type-safe extraction from map[string]any
func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	if v, ok := m[key].(int); ok {
		return v
	}
	if v, ok := m[key].(int64); ok {
		return int(v)
	}
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func getInt64(m map[string]any, key string) int64 {
	if v, ok := m[key].(int64); ok {
		return v
	}
	if v, ok := m[key].(int); ok {
		return int64(v)
	}
	if v, ok := m[key].(float64); ok {
		return int64(v)
	}
	return 0
}

func getFloat64(m map[string]any, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	if v, ok := m[key].(int); ok {
		return float64(v)
	}
	if v, ok := m[key].(int64); ok {
		return float64(v)
	}
	return 0
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

func getStringSlice(m map[string]any, key string) []string {
	if v, ok := m[key].([]string); ok {
		return v
	}
	if v, ok := m[key].([]any); ok {
		result := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

func getTime(m map[string]any, key string) string {
	if v, ok := m[key].(time.Time); ok {
		return v.Format(time.RFC3339)
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func (a *App) JoinCluster(address string, pairingCode string) error {
	return a.service.JoinCluster(address, pairingCode)
}

func (a *App) CreateCluster(name string) error {
	return a.service.CreateCluster(name)
}

func (a *App) GetDataDir() StringResponse {
	return a.service.GetDataDir()
}

func (a *App) GetConfigPath() StringResponse {
	return a.service.GetConfigPath()
}

func (a *App) GetRuntimeDir() StringResponse {
	return a.service.GetRuntimeDir()
}

func (a *App) GetVersion() VersionInfoDTO {
	return a.service.GetVersion()
}

func (a *App) GetPlatform() StringResponse {
	return a.service.GetPlatform()
}

// M18: Distribution Control Centre methods

// GetDistributionMode returns the global distribution mode.
func (a *App) GetDistributionMode() string {
	return a.service.GetDistributionMode()
}

// SetDistributionMode updates the global distribution mode.
func (a *App) SetDistributionMode(mode string) error {
	return a.service.SetDistributionMode(mode)
}

// GetDistributionPolicies returns per-application distribution policies.
func (a *App) GetDistributionPolicies() []DistributionPolicyDTO {
	return a.service.GetDistributionPolicies()
}

// UpdateDistributionPolicy creates or updates an application policy.
func (a *App) UpdateDistributionPolicy(policy DistributionPolicyDTO) error {
	return a.service.UpdateDistributionPolicy(policy)
}

// DeleteDistributionPolicy removes an application policy.
func (a *App) DeleteDistributionPolicy(appID string) error {
	return a.service.DeleteDistributionPolicy(appID)
}

// EvaluateDistributionPolicy evaluates one application and returns the
// decision together with the M17 compatibility and benefit details.
func (a *App) EvaluateDistributionPolicy(appID string) (*DistributionDecisionDTO, error) {
	decision, err := a.service.evaluateDistributionDecision(appID)
	if err != nil {
		return nil, err
	}
	dto := toDistributionDecisionDTO(decision)
	if compat, ok := decision.CompatResult.(*discovery.WorkloadCompatibility); ok && compat != nil {
		dto.CompatResult = a.toWorkloadCompatibilityDTO(compat)
	}
	if estimate, ok := decision.BenefitEstimate.(*discovery.OffloadBenefitEstimate); ok && estimate != nil {
		dto.BenefitEstimate = a.toOffloadBenefitEstimateDTO(estimate)
	}
	return dto, nil
}

// GetHostResourceProtection returns host reservation settings and live status.
func (a *App) GetHostResourceProtection() *HostResourceProtectionDTO {
	return a.service.GetHostResourceProtection()
}

// UpdateHostResourceProtection applies host reservation settings.
func (a *App) UpdateHostResourceProtection(settings HostResourceProtectionDTO) error {
	return a.service.UpdateHostResourceProtection(settings)
}

// GetNetworkHealth returns connectivity information for workers.
func (a *App) GetNetworkHealth() []NetworkHealthDTO {
	return a.service.GetNetworkHealth()
}

// GetRebalanceStatus returns the pending rebalance plan, if any.
func (a *App) GetRebalanceStatus() *RebalancerPlanDTO {
	return a.service.GetRebalanceStatus()
}

// GetRebalancePlan returns the pending rebalance plan, if any.
func (a *App) GetRebalancePlan() *RebalancerPlanDTO {
	return a.service.GetRebalancePlan()
}

// EvaluateRebalance runs one rebalance evaluation.
func (a *App) EvaluateRebalance() (*RebalancerPlanDTO, error) {
	return a.service.EvaluateRebalance()
}

// ApproveRebalancePlan executes the pending rebalance plan.
func (a *App) ApproveRebalancePlan(planID string) error {
	return a.service.ApproveRebalancePlan(planID)
}

// CancelRebalancePlan cancels the pending rebalance plan.
func (a *App) CancelRebalancePlan(planID string) error {
	return a.service.CancelRebalancePlan(planID)
}

// GetDistributionActivity returns distribution and rebalance activity events.
func (a *App) GetDistributionActivity() []DistributionActivityDTO {
	return a.service.GetDistributionActivity()
}

// ShowNotification shows a native notification
func (a *App) ShowNotification(title, message string) {
	wailsRuntime.EventsEmit(a.ctx, "notification:show", map[string]string{
		"title":   title,
		"message": message,
	})
}

// RunDesktop runs the NEURON desktop application
func RunDesktop(service *Service) error {
	log.Info().Msg("Initializing Wails application")
	app := NewApp(service)

	// Use minimal startup/shutdown for binding generation mode
	var onStartup func(ctx context.Context) = app.Startup
	var onShutdown func(ctx context.Context) = app.Shutdown

	if BuildMode == "bindings" {
		onStartup = app.StartupBindings
		onShutdown = app.ShutdownBindings
	}

	opts := &options.App{
		Title:     "NEURON Desktop",
		Width:     1280,
		Height:    800,
		MinWidth:  800,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Menu:          app.menu,
		OnStartup:     onStartup,
		OnDomReady:    app.OnDomReady,
		OnShutdown:    onShutdown,
		OnBeforeClose: app.OnWindowClose,
		Bind: []interface{}{
			app,
		},
		DisableResize: false,
		Fullscreen:    false,
		Frameless:     false,
	}

	log.Info().Msg("Calling wails.Run() - window creation starting")
	err := wails.Run(opts)
	if err != nil {
		log.Error().Err(err).Msg("wails.Run() returned error")
	} else {
		log.Info().Msg("wails.Run() returned - application exited")
	}
	return err
}

// StartupBindings is a minimal startup for binding generation mode
func (a *App) StartupBindings(ctx context.Context) {
	a.ctx = ctx
	// Minimal startup for binding generation - no background tasks, no services
}

// ShutdownBindings is a minimal shutdown for binding generation mode
func (a *App) ShutdownBindings(ctx context.Context) {
	// Minimal shutdown for binding generation
}

