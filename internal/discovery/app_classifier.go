package discovery

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ClassificationRule defines a rule for classifying applications
type ClassificationRule struct {
	Name         string
	Category     ApplicationCategory
	ProcessNames []string
	ExePaths     []string
	WindowTitles []string
	Publisher    string
	Priority     int // Higher priority rules are applied first
	Enabled      bool
}

// DefaultClassificationRules returns the default classification rules
func DefaultClassificationRules() []*ClassificationRule {
	return []*ClassificationRule{
		// IDEs - High priority
		{
			Name:         "Visual Studio Code",
			Category:     CategoryIDE,
			ProcessNames: []string{"code", "code.exe", "vscode", "vscodium"},
			ExePaths:     []string{"code", "vscode"},
			Priority:     100,
			Enabled:      true,
		},
		{
			Name:         "Visual Studio",
			Category:     CategoryIDE,
			ProcessNames: []string{"devenv", "devenv.exe", "vs", "vs.exe"},
			ExePaths:     []string{"devenv", "visualstudio"},
			Priority:     100,
			Enabled:      true,
		},
		{
			Name:         "JetBrains IDEs",
			Category:     CategoryIDE,
			ProcessNames: []string{"goland", "goland.exe", "idea", "idea64.exe", "pycharm", "pycharm64.exe", "webstorm", "webstorm64.exe", "rider", "rider64.exe", "clion", "clion64.exe", "datagrip", "datagrip64.exe", "phpstorm", "phpstorm64.exe", "rubymine", "rubymine64.exe"},
			ExePaths:     []string{"goland", "idea", "pycharm", "webstorm", "rider", "clion", "datagrip", "phpstorm", "rubymine"},
			Priority:     100,
			Enabled:      true,
		},
		{
			Name:         "VS Code Insiders",
			Category:     CategoryIDE,
			ProcessNames: []string{"code-insiders", "code-insiders.exe"},
			ExePaths:     []string{"code-insiders"},
			Priority:     100,
			Enabled:      true,
		},

		// Browsers
		{
			Name:         "Google Chrome",
			Category:     CategoryBrowser,
			ProcessNames: []string{"chrome", "chrome.exe"},
			ExePaths:     []string{"chrome", "google chrome"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Microsoft Edge",
			Category:     CategoryBrowser,
			ProcessNames: []string{"msedge", "msedge.exe"},
			ExePaths:     []string{"msedge", "microsoft edge"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Mozilla Firefox",
			Category:     CategoryBrowser,
			ProcessNames: []string{"firefox", "firefox.exe"},
			ExePaths:     []string{"firefox", "mozilla firefox"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Brave Browser",
			Category:     CategoryBrowser,
			ProcessNames: []string{"brave", "brave.exe"},
			ExePaths:     []string{"brave", "brave browser"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Opera",
			Category:     CategoryBrowser,
			ProcessNames: []string{"opera", "opera.exe"},
			ExePaths:     []string{"opera", "opera browser"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Vivaldi",
			Category:     CategoryBrowser,
			ProcessNames: []string{"vivaldi", "vivaldi.exe"},
			ExePaths:     []string{"vivaldi", "vivaldi browser"},
			Priority:     90,
			Enabled:      true,
		},

		// Video Editing
		{
			Name:         "DaVinci Resolve",
			Category:     CategoryVideo,
			ProcessNames: []string{"resolve", "resolve.exe", "davinci", "davinci.exe"},
			ExePaths:     []string{"resolve", "davinci resolve"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Adobe Premiere Pro",
			Category:     CategoryVideo,
			ProcessNames: []string{"premiere", "premiere.exe"},
			ExePaths:     []string{"premiere", "adobe premiere pro"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Adobe After Effects",
			Category:     CategoryVideo,
			ProcessNames: []string{"afterfx", "afterfx.exe"},
			ExePaths:     []string{"afterfx", "adobe after effects"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Vegas Pro",
			Category:     CategoryVideo,
			ProcessNames: []string{"vegas", "vegas.exe"},
			ExePaths:     []string{"vegas", "vegas pro"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "HitFilm",
			Category:     CategoryVideo,
			ProcessNames: []string{"hitfilm", "hitfilm.exe"},
			ExePaths:     []string{"hitfilm", "hitfilm express", "hitfilm pro"},
			Priority:     90,
			Enabled:      true,
		},

		// 3D Rendering
		{
			Name:         "Blender",
			Category:     Category3D,
			ProcessNames: []string{"blender", "blender.exe"},
			ExePaths:     []string{"blender"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Autodesk Maya",
			Category:     Category3D,
			ProcessNames: []string{"maya", "maya.exe"},
			ExePaths:     []string{"maya", "autodesk maya"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "3ds Max",
			Category:     Category3D,
			ProcessNames: []string{"3dsmax", "3dsmax.exe"},
			ExePaths:     []string{"3dsmax", "3ds max"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Cinema 4D",
			Category:     Category3D,
			ProcessNames: []string{"cinema4d", "cinema4d.exe", "c4d", "c4d.exe"},
			ExePaths:     []string{"cinema4d", "c4d", "maxon cinema 4d"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Houdini",
			Category:     Category3D,
			ProcessNames: []string{"houdini", "houdini.exe", "hbatch", "hbatch.exe"},
			ExePaths:     []string{"houdini", "sidefx houdini"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Unreal Engine",
			Category:     Category3D,
			ProcessNames: []string{"unrealeditor", "unrealeditor.exe", "ue4editor", "ue4editor.exe", "ue5editor", "ue5editor.exe"},
			ExePaths:     []string{"unrealeditor", "unreal editor", "ue4", "ue5"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Unity",
			Category:     Category3D,
			ProcessNames: []string{"unity", "unity.exe", "unityhub", "unityhub.exe"},
			ExePaths:     []string{"unity", "unity hub"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Godot",
			Category:     Category3D,
			ProcessNames: []string{"godot", "godot.exe", "godot-mono", "godot-mono.exe"},
			ExePaths:     []string{"godot"},
			Priority:     90,
			Enabled:      true,
		},

		// AI/ML
		{
			Name:         "Python",
			Category:     CategoryAI,
			ProcessNames: []string{"python", "python.exe", "python3", "python3.exe", "pythonw", "pythonw.exe"},
			ExePaths:     []string{"python", "python3"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Jupyter",
			Category:     CategoryAI,
			ProcessNames: []string{"jupyter", "jupyter.exe", "jupyter-lab", "jupyter-lab.exe", "jupyter-notebook", "jupyter-notebook.exe"},
			ExePaths:     []string{"jupyter", "jupyter-lab", "jupyter-notebook"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Anaconda",
			Category:     CategoryAI,
			ProcessNames: []string{"anaconda", "anaconda.exe", "conda", "conda.exe"},
			ExePaths:     []string{"anaconda", "conda"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Ollama",
			Category:     CategoryAI,
			ProcessNames: []string{"ollama", "ollama.exe"},
			ExePaths:     []string{"ollama"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "LM Studio",
			Category:     CategoryAI,
			ProcessNames: []string{"lm-studio", "lm-studio.exe", "lmstudio", "lmstudio.exe"},
			ExePaths:     []string{"lm-studio", "lmstudio"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "LM Studio",
			Category:     CategoryAI,
			ProcessNames: []string{"llama.cpp", "llama.cpp.exe", "llama-cli", "llama-cli.exe"},
			ExePaths:     []string{"llama.cpp", "llama-cli"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "LM Studio",
			Category:     CategoryAI,
			ProcessNames: []string{"text-generation-webui", "text-generation-webui.exe"},
			ExePaths:     []string{"text-generation-webui"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "LM Studio",
			Category:     CategoryAI,
			ProcessNames: []string{"stable-diffusion-webui", "stable-diffusion-webui.exe", "webui", "webui.exe", "sd-webui", "sd-webui.exe"},
			ExePaths:     []string{"stable-diffusion-webui", "webui", "sd-webui"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "LM Studio",
			Category:     CategoryAI,
			ProcessNames: []string{"comfyui", "comfyui.exe"},
			ExePaths:     []string{"comfyui"},
			Priority:     90,
			Enabled:      true,
		},

		// Data Processing
		{
			Name:         "Microsoft Excel",
			Category:     CategoryDataProcessing,
			ProcessNames: []string{"excel", "excel.exe"},
			ExePaths:     []string{"excel", "microsoft excel"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Power BI",
			Category:     CategoryDataProcessing,
			ProcessNames: []string{"powerbi", "powerbi.exe", "pbidesktop", "pbidesktop.exe"},
			ExePaths:     []string{"powerbi", "power bi desktop", "pbi desktop"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Tableau",
			Category:     CategoryDataProcessing,
			ProcessNames: []string{"tableau", "tableau.exe"},
			ExePaths:     []string{"tableau", "tableau desktop"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Power Query",
			Category:     CategoryDataProcessing,
			ProcessNames: []string{"powerquery", "powerquery.exe"},
			ExePaths:     []string{"power query"},
			Priority:     90,
			Enabled:      true,
		},

		// Office
		{
			Name:         "Microsoft Word",
			Category:     CategoryOffice,
			ProcessNames: []string{"winword", "winword.exe"},
			ExePaths:     []string{"winword", "microsoft word"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Microsoft PowerPoint",
			Category:     CategoryOffice,
			ProcessNames: []string{"powerpnt", "powerpnt.exe"},
			ExePaths:     []string{"powerpnt", "microsoft powerpoint"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Microsoft Outlook",
			Category:     CategoryOffice,
			ProcessNames: []string{"outlook", "outlook.exe"},
			ExePaths:     []string{"outlook", "microsoft outlook"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "OneNote",
			Category:     CategoryOffice,
			ProcessNames: []string{"onenote", "onenote.exe"},
			ExePaths:     []string{"onenote", "microsoft onenote"},
			Priority:     90,
			Enabled:      true,
		},

		// Communication
		{
			Name:         "Microsoft Teams",
			Category:     CategoryCommunication,
			ProcessNames: []string{"teams", "teams.exe", "ms-teams", "ms-teams.exe"},
			ExePaths:     []string{"teams", "microsoft teams"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Slack",
			Category:     CategoryCommunication,
			ProcessNames: []string{"slack", "slack.exe"},
			ExePaths:     []string{"slack"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Discord",
			Category:     CategoryCommunication,
			ProcessNames: []string{"discord", "discord.exe"},
			ExePaths:     []string{"discord"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Zoom",
			Category:     CategoryCommunication,
			ProcessNames: []string{"zoom", "zoom.exe"},
			ExePaths:     []string{"zoom", "zoom workplace"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Skype",
			Category:     CategoryCommunication,
			ProcessNames: []string{"skype", "skype.exe"},
			ExePaths:     []string{"skype"},
			Priority:     90,
			Enabled:      true,
		},

		// Gaming
		{
			Name:         "Steam",
			Category:     CategoryGaming,
			ProcessNames: []string{"steam", "steam.exe"},
			ExePaths:     []string{"steam"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Epic Games Launcher",
			Category:     CategoryGaming,
			ProcessNames: []string{"epicgameslauncher", "epicgameslauncher.exe"},
			ExePaths:     []string{"epicgameslauncher", "epic games launcher"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Origin",
			Category:     CategoryGaming,
			ProcessNames: []string{"origin", "origin.exe"},
			ExePaths:     []string{"origin"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "EA App",
			Category:     CategoryGaming,
			ProcessNames: []string{"eaapp", "eaapp.exe", "ea desktop", "ea desktop.exe"},
			ExePaths:     []string{"eaapp", "ea desktop"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Ubisoft Connect",
			Category:     CategoryGaming,
			ProcessNames: []string{"ubisoftconnect", "ubisoftconnect.exe", "ubisoft game launcher", "ubisoft game launcher.exe"},
			ExePaths:     []string{"ubisoftconnect", "ubisoft connect"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "GOG Galaxy",
			Category:     CategoryGaming,
			ProcessNames: []string{"gog", "gog.exe", "goggalaxy", "goggalaxy.exe"},
			ExePaths:     []string{"gog", "gog galaxy"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "Battle.net",
			Category:     CategoryGaming,
			ProcessNames: []string{"battle.net", "battle.net.exe"},
			ExePaths:     []string{"battle.net"},
			Priority:     90,
			Enabled:      true,
		},

		// Communication (additional)
		{
			Name:         "Telegram",
			Category:     CategoryCommunication,
			ProcessNames: []string{"telegram", "telegram.exe"},
			ExePaths:     []string{"telegram", "telegram desktop"},
			Priority:     90,
			Enabled:      true,
		},
		{
			Name:         "WhatsApp",
			Category:     CategoryCommunication,
			ProcessNames: []string{"whatsapp", "whatsapp.exe"},
			ExePaths:     []string{"whatsapp", "whatsapp desktop"},
			Priority:     90,
			Enabled:      true,
		},

		// Development tools
		{
			Name:         "Git",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"git", "git.exe", "git-bash", "git-bash.exe", "git-cmd", "git-cmd.exe"},
			ExePaths:     []string{"git", "git-bash", "git-cmd"},
			Priority:     80,
			Enabled:      true,
		},
		{
			Name:         "GitHub Desktop",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"githubdesktop", "githubdesktop.exe", "github", "github.exe"},
			ExePaths:     []string{"githubdesktop", "github desktop"},
			Priority:     80,
			Enabled:      true,
		},
		{
			Name:         "Docker",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"docker", "docker.exe", "dockerd", "dockerd.exe", "compose", "compose.exe", "docker-compose", "docker-compose.exe"},
			ExePaths:     []string{"docker", "docker compose", "docker-compose"},
			Priority:     80,
			Enabled:      true,
		},
		{
			Name:         "Node.js",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"node", "node.exe", "npm", "npm.cmd", "yarn", "yarn.cmd", "pnpm", "pnpm.cmd"},
			ExePaths:     []string{"node", "npm", "yarn", "pnpm"},
			Priority:     80,
			Enabled:      true,
		},
		{
			Name:         "Go",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"go", "go.exe"},
			ExePaths:     []string{"go"},
			Priority:     80,
			Enabled:      true,
		},
		{
			Name:         "Rust",
			Category:     CategoryDevelopment,
			ProcessNames: []string{"cargo", "cargo.exe", "rustc", "rustc.exe"},
			ExePaths:     []string{"cargo", "rustc"},
			Priority:     80,
			Enabled:      true,
		},

		// System processes (lowest priority)
		{
			Name:         "System Processes",
			Category:     CategorySystem,
			ProcessNames: []string{"system", "system.exe", "svchost", "svchost.exe", "lsass", "lsass.exe", "csrss", "csrss.exe", "wininit", "wininit.exe", "services", "services.exe", "smss", "smss.exe", "csrss", "csrss.exe", "winlogon", "winlogon.exe", "fontdrvhost", "fontdrvhost.exe", "dwm", "dwm.exe", "explorer", "explorer.exe", "sihost", "sihost.exe", "taskhostw", "taskhostw.exe", "taskhost", "taskhost.exe", "startmenuexperiencehost", "startmenuexperiencehost.exe", "textinputhost", "textinputhost.exe", "searchindexer", "searchindexer.exe", "searchprotocolhost", "searchprotocolhost.exe", "searchfilterhost", "searchfilterhost.exe"},
			ExePaths:     []string{},
			Priority:     10,
			Enabled:      true,
		},
	}
}

// ApplicationClassifier classifies processes into applications
type AppClassifier struct {
	mu          sync.RWMutex
	rules       []*ClassificationRule
	customRules []*ClassificationRule
}

// NewAppClassifier creates a new application classifier
func NewAppClassifier() *AppClassifier {
	return &AppClassifier{
		rules: DefaultClassificationRules(),
	}
}

// AddRule adds a custom classification rule
func (ac *AppClassifier) AddRule(rule *ClassificationRule) {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	ac.customRules = append(ac.customRules, rule)
}

// RemoveRule removes a classification rule by name
func (ac *AppClassifier) RemoveRule(name string) bool {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	for i, rule := range ac.customRules {
		if rule.Name == name {
			ac.customRules = append(ac.customRules[:i], ac.customRules[i+1:]...)
			return true
		}
	}
	return false
}

// GetRules returns all classification rules
func (ac *AppClassifier) GetRules() []*ClassificationRule {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	rules := make([]*ClassificationRule, 0, len(ac.rules)+len(ac.customRules))
	rules = append(rules, ac.rules...)
	rules = append(rules, ac.customRules...)
	return rules
}

// ClassifyProcess classifies a process into an application category
func (ac *AppClassifier) ClassifyProcess(proc *DiscoveredProcess) ApplicationCategory {
	ac.mu.RLock()
	defer ac.mu.RUnlock()

	// Check custom rules first (higher priority)
	for _, rule := range ac.customRules {
		if !rule.Enabled {
			continue
		}
		if ac.matchesRule(proc, rule) {
			return rule.Category
		}
	}

	// Check default rules
	for _, rule := range ac.rules {
		if !rule.Enabled {
			continue
		}
		if ac.matchesRule(proc, rule) {
			return rule.Category
		}
	}

	return CategoryUnknown
}

// matchesRule checks if a process matches a classification rule
func (ac *AppClassifier) matchesRule(proc *DiscoveredProcess, rule *ClassificationRule) bool {
	procName := strings.ToLower(proc.Name)
	procPath := strings.ToLower(proc.ExePath)

	// Check process names
	for _, ruleName := range rule.ProcessNames {
		if strings.Contains(procName, strings.ToLower(ruleName)) {
			return true
		}
	}

	// Check executable paths
	for _, rulePath := range rule.ExePaths {
		if strings.Contains(procPath, strings.ToLower(rulePath)) {
			return true
		}
	}

	// Check window titles if available
	// (would need window enumeration integration)

	// Check publisher if available
	// (would need additional process info)

	return false
}

// ClassifyProcesses classifies multiple processes at once
func (ac *AppClassifier) ClassifyProcesses(processes []*DiscoveredProcess) map[int32]ApplicationCategory {
	result := make(map[int32]ApplicationCategory, len(processes))
	for _, proc := range processes {
		result[proc.PID] = ac.ClassifyProcess(proc)
	}
	return result
}

// GroupProcessesByApplication groups processes by application
func (ac *AppClassifier) GroupProcessesByApplication(processes []*DiscoveredProcess) map[string][]*DiscoveredProcess {
	groups := make(map[string][]*DiscoveredProcess)

	for _, proc := range processes {
		category := ac.ClassifyProcess(proc)
		key := fmt.Sprintf("%s-%s", category, proc.Name)
		groups[key] = append(groups[key], proc)
	}

	return groups
}

// ApplicationInfo holds detailed information about a discovered application
type ApplicationInfo struct {
	ID                 string
	Name               string
	DisplayName        string
	Category           ApplicationCategory
	ExecutablePath     string
	Version            string
	Publisher          string
	InstallPath        string
	FirstSeen          time.Time
	LastSeen           time.Time
	ProcessCount       int
	TotalCPUPercent    float64
	TotalMemoryPercent float64
	Processes          []*DiscoveredProcess
	AdapterMatch       *AdapterMatch
	WorkloadPotential  WorkloadPotential
}

// ApplicationClassifierService provides high-level application classification
type AppClassifierService struct {
	classifier   *AppClassifier
	discovery    *ProcessDiscovery
	mu           sync.RWMutex
	applications map[string]*ApplicationInfo
}

// NewAppClassifierService creates a new application classifier service
func NewAppClassifierService(discovery *ProcessDiscovery) *AppClassifierService {
	return &AppClassifierService{
		classifier:   NewAppClassifier(),
		discovery:    discovery,
		applications: make(map[string]*ApplicationInfo),
	}
}

// Start begins the classification service
func (acs *AppClassifierService) Start(ctx context.Context) {
	// Start background update loop
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				acs.UpdateApplications(ctx)
			}
		}
	}()
}

// Stop stops the service
func (acs *AppClassifierService) Stop() {
	// Implementation would stop the background goroutine
}

// getDisplayName returns a user-friendly display name for a process
func getDisplayName(proc *DiscoveredProcess) string {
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

// UpdateApplications updates the application list from discovered processes
func (acs *AppClassifierService) UpdateApplications(ctx context.Context) error {
	processes := acs.discovery.GetProcesses()
	if len(processes) == 0 {
		return nil
	}

	// Group processes by application
	groups := acs.classifier.GroupProcessesByApplication(
		func() []*DiscoveredProcess {
			result := make([]*DiscoveredProcess, 0)
			for _, p := range acs.discovery.GetProcesses() {
				result = append(result, p)
			}
			return result
		}())

	acs.mu.Lock()
	defer acs.mu.Unlock()

	for key := range acs.applications {
		// Mark as not seen in this scan
		acs.applications[key].LastSeen = time.Now()
	}

	for _, procs := range groups {
		if len(procs) == 0 {
			continue
		}

		// Use first process as representative
		rep := procs[0]
		category := acs.classifier.ClassifyProcess(rep)
		key := fmt.Sprintf("%s-%s", category, rep.Name)

		if app, exists := acs.applications[key]; exists {
			// Update existing
			app.Processes = procs
			app.LastSeen = time.Now()
			app.ProcessCount = len(procs)
			var cpu, mem float64
			for _, p := range procs {
				cpu += p.CPUPercent
				mem += p.MemoryPercent
			}
			app.TotalCPUPercent = cpu
			app.TotalMemoryPercent = mem
		} else {
			// New application
			acs.applications[key] = &ApplicationInfo{
				ID:                 fmt.Sprintf("app-%d", procs[0].PID),
				Name:               procs[0].Name,
				DisplayName:        getDisplayName(procs[0]),
				Category:           category,
				ExecutablePath:     procs[0].ExePath,
				FirstSeen:          time.Now(),
				LastSeen:           time.Now(),
				ProcessCount:       len(procs),
				TotalCPUPercent:    0,
				TotalMemoryPercent: 0,
				Processes:          procs,
				WorkloadPotential:  PotentialUnknown,
			}
		}
	}

	// Clean up stale applications (not seen in this scan)
	// Could add TTL-based cleanup here

	return nil
}

// GetApplications returns all discovered applications
func (acs *AppClassifierService) GetApplications() []*ApplicationInfo {
	acs.mu.RLock()
	defer acs.mu.RUnlock()

	result := make([]*ApplicationInfo, 0, len(acs.applications))
	for _, app := range acs.applications {
		result = append(result, app)
	}
	return result
}

// GetApplication returns a specific application by ID
func (acs *AppClassifierService) GetApplication(id string) (*ApplicationInfo, bool) {
	acs.mu.RLock()
	defer acs.mu.RUnlock()
	app, ok := acs.applications[id]
	return app, ok
}
