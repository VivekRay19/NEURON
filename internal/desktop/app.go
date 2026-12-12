package desktop

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/discovery"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/security"
	"github.com/nexus/internal/setup"
	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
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
	discoverySvc    *discovery.DiscoveryService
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
	a.ctx = ctx

	// Create menu
	a.createMenu()

	// Set up runtime event handlers
	wailsRuntime.EventsOn(ctx, "desktop:shutdown", func(data ...interface{}) {
		a.Shutdown(ctx)
	})

	// Set up single instance check
	a.setupSingleInstance()

	// Start background tasks
	go a.backgroundTasks()

	// Check if first run
	if a.isFirstRun() {
		wailsRuntime.EventsEmit(ctx, "onboarding:show", nil)
	} else {
		// Auto-start coordinator if configured
		if a.service.config.HostWorkerEnabled {
			go func() {
				time.Sleep(2 * time.Second)
				a.service.StartHostWorker()
			}()
		}
	}
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) {
	log.Info().Msg("Shutting down NEXUS desktop application")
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
	viewMenu.AddText("Settings", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "view:settings", nil)
	})

	// Help menu
	helpMenu := menu.NewMenu()
	helpMenu.AddText("Check for Updates", nil, func(_ *menu.CallbackData) {
		wailsRuntime.EventsEmit(a.ctx, "menu:check-updates", nil)
	})
	helpMenu.AddSeparator()
	helpMenu.AddText("About NEXUS", nil, func(_ *menu.CallbackData) {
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
	lockFile := filepath.Join(a.service.GetDataDir(), "nexus.lock")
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
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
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

	// tooltip := fmt.Sprintf("NEXUS - Coordinator: %s, Worker: %s", coordinatorState, workerStatus)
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
	// Initial state
	status := a.service.GetApplicationStatus()
	wailsRuntime.EventsEmit(ctx, "state:initial", status)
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
func (a *App) GetApplicationStatus() map[string]any {
	return a.service.GetApplicationStatus()
}

func (a *App) GetClusterStatus() map[string]any {
	return a.service.GetClusterStatus()
}

func (a *App) GetWorkers() []map[string]any {
	return a.service.GetWorkers()
}

func (a *App) GetJobs() []map[string]any {
	return a.service.GetJobs()
}

func (a *App) GetJob(jobID string) (map[string]any, bool) {
	return a.service.GetJob(jobID)
}

func (a *App) GetJobTasks(jobID string) []map[string]any {
	return a.service.GetJobTasks(jobID)
}

func (a *App) SubmitJob(jobType string, config map[string]any, taskBatchSize int) (string, error) {
	return a.service.SubmitJob(jobType, config, taskBatchSize)
}

func (a *App) CancelJob(jobID string) error {
	return a.service.CancelJob(jobID)
}

func (a *App) GetAdapters() []map[string]any {
	return a.service.GetAdapters()
}

func (a *App) GetSecurityStatus() map[string]any {
	return a.service.GetSecurityStatus()
}

func (a *App) GetAuditEvents(limit int) []map[string]any {
	return a.service.GetAuditEvents(limit)
}

func (a *App) GetActivity(limit int) []map[string]any {
	return a.service.GetActivity(limit)
}

func (a *App) StartCoordinator(config map[string]string) (map[string]any, error) {
	return a.service.StartCoordinator(config)
}

func (a *App) StopCoordinator() error {
	return a.service.StopCoordinator()
}

func (a *App) StartHostWorker() (map[string]any, error) {
	return a.service.StartHostWorker()
}

func (a *App) StopHostWorker() error {
	return a.service.StopHostWorker()
}

func (a *App) GetSettings() map[string]any {
	return a.service.GetSettings()
}

func (a *App) SaveSettings(settings map[string]any) error {
	return a.service.SaveSettings(settings)
}

func (a *App) CheckForUpdates() (map[string]any, error) {
	return a.service.CheckForUpdates()
}

func (a *App) GetDiscoveredCoordinators() []map[string]any {
	return a.service.GetDiscoveredCoordinators()
}

func (a *App) JoinCluster(address string, pairingCode string) error {
	return a.service.JoinCluster(address, pairingCode)
}

func (a *App) CreateCluster(name string) error {
	return a.service.CreateCluster(name)
}

func (a *App) GetDataDir() string {
	return a.service.GetDataDir()
}

func (a *App) GetConfigPath() string {
	return a.service.GetConfigPath()
}

func (a *App) GetRuntimeDir() string {
	return a.service.GetRuntimeDir()
}

func (a *App) GetVersion() string {
	return a.service.GetVersion()
}

func (a *App) GetPlatform() string {
	return a.service.GetPlatform()
}

// ShowNotification shows a native notification
func (a *App) ShowNotification(title, message string) {
	wailsRuntime.EventsEmit(a.ctx, "notification:show", map[string]string{
		"title":   title,
		"message": message,
	})
}

// RunDesktop runs the NEXUS desktop application
func RunDesktop(service *Service) error {
	app := NewApp(service)
	opts := &options.App{
		Title:             "NEXUS Desktop",
		Width:             1280,
		Height:            800,
		MinWidth:          800,
		MinHeight:         600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Menu:              app.menu,
		OnStartup:         app.Startup,
		OnDomReady:        app.OnDomReady,
		OnShutdown:        app.Shutdown,
		OnBeforeClose:     app.OnWindowClose,
		Bind: []interface{}{
			app,
		},
		DisableResize: false,
		Fullscreen:    false,
		Frameless:     false,
	}
	return wails.Run(opts)
}
