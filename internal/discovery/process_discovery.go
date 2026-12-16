package discovery

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shirou/gopsutil/v4/process"
)

// ProcessDiscovery handles process enumeration and monitoring
type ProcessDiscovery struct {
	mu              sync.RWMutex
	refreshInterval time.Duration
	lastScan        time.Time
	processes       map[int32]*DiscoveredProcess
	apps            map[string]*DiscoveredApplication
	lastScanTime    time.Time
	scanCount       int64
	stopChan        chan struct{}
	wg              sync.WaitGroup
	config          *DiscoveryConfig
}

// NewProcessDiscovery creates a new process discovery instance
func NewProcessDiscovery(config *DiscoveryConfig) *ProcessDiscovery {
	if config == nil {
		config = DefaultDiscoveryConfig()
	}
	return &ProcessDiscovery{
		processes:       make(map[int32]*DiscoveredProcess),
		apps:            make(map[string]*DiscoveredApplication),
		refreshInterval: config.RefreshInterval,
		stopChan:        make(chan struct{}),
		config:          config,
	}
}

// Start begins periodic process scanning
func (pd *ProcessDiscovery) Start(ctx context.Context) {
	pd.wg.Add(1)
	go pd.scanLoop(ctx)
	log.Info().Msg("Process discovery started")
}

// Stop stops the discovery process
func (pd *ProcessDiscovery) Stop() {
	close(pd.stopChan)
	pd.wg.Wait()
	log.Info().Msg("Process discovery stopped")
}

// GetProcesses returns a snapshot of all discovered processes
func (pd *ProcessDiscovery) GetProcesses() []*DiscoveredProcess {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	result := make([]*DiscoveredProcess, 0, len(pd.processes))
	for _, p := range pd.processes {
		result = append(result, p)
	}
	return result
}

// GetApplications returns a snapshot of all discovered applications
func (pd *ProcessDiscovery) GetApplications() []*DiscoveredApplication {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	result := make([]*DiscoveredApplication, 0, len(pd.apps))
	for _, app := range pd.apps {
		result = append(result, app)
	}
	return result
}

// GetApplication returns a specific application by ID
func (pd *ProcessDiscovery) GetApplication(id string) (*DiscoveredApplication, bool) {
	pd.mu.RLock()
	defer pd.mu.RUnlock()
	app, ok := pd.apps[id]
	return app, ok
}

// GetProcess returns a specific process by PID
func (pd *ProcessDiscovery) GetProcess(pid int32) (*DiscoveredProcess, bool) {
	pd.mu.RLock()
	defer pd.mu.RUnlock()
	proc, ok := pd.processes[pid]
	return proc, ok
}

// GetStats returns discovery statistics
func (pd *ProcessDiscovery) GetStats() map[string]any {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	return map[string]any{
		"process_count":    len(pd.processes),
		"app_count":        len(pd.apps),
		"last_scan":        pd.lastScanTime,
		"scan_count":       pd.scanCount,
		"refresh_interval": pd.refreshInterval.String(),
	}
}

// scanLoop runs the periodic process scanning
func (pd *ProcessDiscovery) scanLoop(ctx context.Context) {
	defer pd.wg.Done()

	ticker := time.NewTicker(pd.refreshInterval)
	defer ticker.Stop()

	// Initial scan
	pd.scanOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-pd.stopChan:
			return
		case <-ticker.C:
			pd.scanOnce(ctx)
		}
	}
}

// scanOnce performs a single process scan
func (pd *ProcessDiscovery) scanOnce(ctx context.Context) {
	start := time.Now()

	processes, err := pd.enumerateProcesses(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to enumerate processes")
		return
	}

	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Update processes map
	newProcesses := make(map[int32]*DiscoveredProcess)
	appGroups := make(map[string]*DiscoveredApplication)

	for _, proc := range processes {
		newProcesses[proc.PID] = proc

		// Group by application name (simplified grouping)
		appKey := pd.getApplicationKey(proc)
		if app, exists := pd.apps[appKey]; exists {
			// Update existing application
			app.Processes = append(app.Processes, proc.PID)
			app.LastSeen = time.Now()
			app.TotalCPUPercent += proc.CPUPercent
			app.TotalMemoryPercent += proc.MemoryPercent
			appGroups[appKey] = app
		} else {
			// Create new application entry
			app := pd.createApplicationEntry(proc)
			pd.apps[appKey] = app
			appGroups[appKey] = app
		}
	}

	// Remove stale applications (not seen in this scan)
	for key, app := range pd.apps {
		if _, exists := appGroups[key]; !exists {
			// Check if any processes still belong to this app
			hasProcesses := false
			for _, pid := range app.Processes {
				if _, exists := newProcesses[pid]; exists {
					hasProcesses = true
					break
				}
			}
			if !hasProcesses {
				// Application no longer running, but keep it for history
				// Could add a TTL-based cleanup here
			}
		}

		pd.processes = newProcesses
		pd.lastScanTime = time.Now()
		pd.scanCount++
		pd.lastScan = time.Now()

		log.Debug().
			Int("process_count", len(newProcesses)).
			Int("app_count", len(pd.apps)).
			Dur("duration", time.Since(start)).
			Msg("Process scan completed")
	}
}

// enumerateProcesses enumerates all processes using gopsutil
func (pd *ProcessDiscovery) enumerateProcesses(ctx context.Context) ([]*DiscoveredProcess, error) {
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to enumerate processes: %w", err)
	}

	var result []*DiscoveredProcess
	for _, p := range processes {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		proc, err := pd.getProcessInfo(p)
		if err != nil {
			// Skip processes we can't access
			log.Debug().Err(err).Int32("pid", p.Pid).Msg("Failed to get process info")
			continue
		}
		result = append(result, proc)
	}

	return result, nil
}

// getProcessInfo gets detailed information about a process
func (pd *ProcessDiscovery) getProcessInfo(p *process.Process) (*DiscoveredProcess, error) {
	name, err := p.Name()
	if err != nil {
		name = "unknown"
	}

	exePath, err := p.Exe()
	if err != nil {
		exePath = ""
	}

	cmdLine, err := p.Cmdline()
	if err != nil {
		cmdLine = ""
	}

	ppid, err := p.Ppid()
	if err != nil {
		ppid = 0
	}

	cpuPercent, err := p.CPUPercent()
	if err != nil {
		cpuPercent = 0
	}

	memPercent32, err := p.MemoryPercent()
	if err != nil {
		memPercent32 = 0
	}
	memPercent := float64(memPercent32)

	createTime, err := p.CreateTime()
	if err != nil {
		createTime = 0
	}

	statusSlice, err := p.Status()
	var status string
	if err != nil || len(statusSlice) == 0 {
		status = "unknown"
	} else {
		status = statusSlice[0]
	}

	username, err := p.Username()
	if err != nil {
		username = ""
	}

	// Windows-specific
	var priority int32
	var numThreads int32
	if runtime.GOOS == "windows" {
		if nt, err := p.NumThreads(); err == nil {
			numThreads = int32(nt)
		}
	}

	return &DiscoveredProcess{
		PID:           p.Pid,
		Name:          name,
		ExePath:       exePath,
		CmdLine:       cmdLine,
		PPID:          ppid,
		CPUPercent:    cpuPercent,
		MemoryPercent: memPercent,
		CreateTime:    createTime,
		Status:        status,
		Username:      username,
		Priority:      priority,
		NumThreads:    numThreads,
	}, nil
}

// getApplicationKey generates a key for grouping processes into applications
func (pd *ProcessDiscovery) getApplicationKey(proc *DiscoveredProcess) string {
	// Use executable path as primary key, fallback to name
	if proc.ExePath != "" {
		return proc.ExePath
	}
	return proc.Name
}

// createApplicationEntry creates a new application entry from a process
func (pd *ProcessDiscovery) createApplicationEntry(proc *DiscoveredProcess) *DiscoveredApplication {
	category := pd.classifyApplication(proc)

	return &DiscoveredApplication{
		ID:                 fmt.Sprintf("app-%d", proc.PID),
		Name:               proc.Name,
		DisplayName:        pd.getDisplayName(proc),
		ExecutablePath:     proc.ExePath,
		Category:           category,
		Processes:          []int32{proc.PID},
		TotalCPUPercent:    proc.CPUPercent,
		TotalMemoryPercent: proc.MemoryPercent,
		FirstSeen:          time.Now(),
		LastSeen:           time.Now(),
		WorkloadPotential:  PotentialUnknown,
	}
}

// classifyApplication categorizes an application based on process info
func (pd *ProcessDiscovery) classifyApplication(proc *DiscoveredProcess) ApplicationCategory {
	name := strings.ToLower(proc.Name)
	path := strings.ToLower(proc.ExePath)

	// Development tools
	if pd.matchesAny(name, []string{"code", "code.exe", "vscode", "vscodium"}) ||
		pd.matchesAny(path, []string{"vscode", "code", "visual studio code"}) {
		return CategoryIDE
	}
	if pd.matchesAny(name, []string{"goland", "goland.exe", "idea", "idea64.exe", "pycharm", "pycharm64.exe", "webstorm", "webstorm64.exe", "rider", "rider64.exe", "clion", "clion64.exe"}) {
		return CategoryIDE
	}
	if pd.matchesAny(name, []string{"git", "git.exe", "github-desktop", "github-desktop.exe"}) {
		return CategoryDevelopment
	}
	if pd.matchesAny(name, []string{"node", "node.exe", "npm", "npm.cmd", "yarn", "yarn.cmd", "pnpm", "pnpm.cmd"}) {
		return CategoryDevelopment
	}
	if pd.matchesAny(name, []string{"go", "go.exe", "cargo", "cargo.exe", "rustc", "rustc.exe"}) {
		return CategoryDevelopment
	}

	// Browsers
	if pd.matchesAny(name, []string{"chrome", "chrome.exe", "msedge", "msedge.exe", "firefox", "firefox.exe", "brave", "brave.exe", "opera", "opera.exe", "vivaldi", "vivaldi.exe"}) {
		return CategoryBrowser
	}

	// Video editing
	if pd.matchesAny(name, []string{"premiere", "premiere.exe", "afterfx", "afterfx.exe", "davinci", "davinci.exe", "resolve", "resolve.exe", "vegas", "vegas.exe", "hitfilm", "hitfilm.exe"}) {
		return CategoryVideo
	}

	// 3D rendering
	if pd.matchesAny(name, []string{"blender", "blender.exe", "maya", "maya.exe", "3dsmax", "3dsmax.exe", "cinema4d", "cinema4d.exe", "houdini", "houdini.exe", "unreal", "unrealengine", "ue4", "ue5"}) {
		return Category3D
	}

	// AI/ML
	if pd.matchesAny(name, []string{"python", "python.exe", "python3", "python3.exe", "jupyter", "jupyter.exe", "anaconda", "anaconda.exe", "conda", "conda.exe"}) {
		return CategoryAI
	}

	// Data processing
	if pd.matchesAny(name, []string{"excel", "excel.exe", "powerbi", "powerbi.exe", "tableau", "tableau.exe", "powerquery", "powerquery.exe"}) {
		return CategoryDataProcessing
	}

	// Office
	if pd.matchesAny(name, []string{"winword", "winword.exe", "excel", "excel.exe", "powerpnt", "powerpnt.exe", "outlook", "outlook.exe", "onenote", "onenote.exe", "teams", "teams.exe", "slack", "slack.exe", "discord", "discord.exe"}) {
		return CategoryOffice
	}

	// Communication
	if pd.matchesAny(name, []string{"teams", "teams.exe", "skype", "skype.exe", "zoom", "zoom.exe", "discord", "discord.exe", "slack", "slack.exe"}) {
		return CategoryCommunication
	}

	// Gaming
	if pd.matchesAny(name, []string{"steam", "steam.exe", "epicgameslauncher", "epicgameslauncher.exe", "origin", "origin.exe", "uplay", "uplay.exe", "gog", "gog.exe", "battle.net", "battle.net.exe"}) {
		return CategoryGaming
	}

	// System processes
	if pd.matchesAny(name, []string{"system", "system.exe", "svchost", "svchost.exe", "lsass", "lsass.exe", "csrss", "csrss.exe", "wininit", "wininit.exe", "services", "services.exe", "smss", "smss.exe"}) {
		return CategorySystem
	}

	// Check path for additional hints
	if strings.Contains(path, "program files") || strings.Contains(path, "program files (x86)") {
		if strings.Contains(path, "microsoft visual studio") || strings.Contains(path, "vs") {
			return CategoryIDE
		}
		if strings.Contains(path, "microsoft office") || strings.Contains(path, "office") {
			return CategoryOffice
		}
	}

	return CategoryUnknown
}

// getDisplayName returns a user-friendly display name for a process
func (pd *ProcessDiscovery) getDisplayName(proc *DiscoveredProcess) string {
	if proc.ExePath != "" {
		// Extract filename without extension
		parts := strings.Split(proc.ExePath, "\\")
		if len(parts) > 0 {
			name := parts[len(parts)-1]
			name = strings.TrimSuffix(name, ".exe")
			return name
		}
	}
	return proc.Name
}

// matchesAny checks if a string matches any of the given patterns
func (pd *ProcessDiscovery) matchesAny(s string, patterns []string) bool {
	s = strings.ToLower(s)
	for _, pattern := range patterns {
		if strings.Contains(s, strings.ToLower(pattern)) {
			return true
		}
	}
	return false
}
