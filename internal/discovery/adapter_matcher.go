package discovery

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// AdapterMatcher matches discovered applications to registered adapters
type AdapterMatcher struct {
	mu          sync.RWMutex
	coord       *coordinator.Server
	registry    *adapter.AdapterRegistry
	cache       map[string]*AdapterMatch
	cacheExpiry time.Duration
	lastRefresh time.Time
}

// NewAdapterMatcher creates a new adapter matcher
func NewAdapterMatcher(coord *coordinator.Server, registry *adapter.AdapterRegistry) *AdapterMatcher {
	return &AdapterMatcher{
		coord:       coord,
		registry:    registry,
		cache:       make(map[string]*AdapterMatch),
		cacheExpiry: 5 * time.Minute,
	}
}

// MatchApplication matches a discovered application to available adapters
func (am *AdapterMatcher) MatchApplication(ctx context.Context, app *DiscoveredApplication) *AdapterMatch {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Check cache first
	if cached, ok := am.cache[app.ExecutablePath]; ok && time.Since(am.lastRefresh) < am.cacheExpiry {
		return cached
	}

	// Refresh cache if needed
	if time.Since(am.lastRefresh) > am.cacheExpiry {
		am.refreshCache()
	}

	// Try to match by executable path
	if match, ok := am.cache[app.ExecutablePath]; ok {
		return match
	}

	// Try matching by application name
	for _, match := range am.cache {
		if strings.EqualFold(match.AdapterName, match.AdapterName) {
			return match
		}
	}

	// Try matching by category
	if match := am.matchByCategory(app); match != nil {
		am.cache[app.ExecutablePath] = match
		return match
	}

	return &AdapterMatch{
		Compatible:      false,
		MatchConfidence: 0,
		MatchReason:     "no matching adapter found",
	}
}

// MatchApplications matches multiple applications
func (am *AdapterMatcher) MatchApplications(ctx context.Context, apps []*DiscoveredApplication) map[string]*AdapterMatch {
	result := make(map[string]*AdapterMatch)
	for _, app := range apps {
		result[app.ExecutablePath] = am.MatchApplication(nil, app)
	}
	return result
}

// refreshCache refreshes the adapter cache
func (am *AdapterMatcher) refreshCache() {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.cache = make(map[string]*AdapterMatch)
	am.lastRefresh = time.Now()

	adapters := am.registry.ListAll()
	for _, reg := range adapters {
		for _, workloadType := range reg.Manifest.SupportedWorkloadTypes {
			match := &AdapterMatch{
				AdapterID:       reg.Manifest.ID,
				AdapterName:     reg.Manifest.Name,
				AdapterVersion:  reg.Manifest.Version,
				Trusted:         reg.Enabled,
				Compatible:      reg.Enabled,
				RequiredCaps:    reg.Manifest.RequiredCapabilities,
				AvailableCaps:   reg.Manifest.RequiredCapabilities,
				MatchConfidence: 0.8,
				MatchReason:     fmt.Sprintf("Matches workload type: %s", workloadType),
			}
			am.cache[strings.ToLower(workloadType)] = match
		}
	}
}

// matchByCategory matches an application by its category
func (am *AdapterMatcher) matchByCategory(app *DiscoveredApplication) *AdapterMatch {
	// Map categories to workload types
	categoryToWorkload := map[ApplicationCategory]string{
		CategoryIDE:            "code_execution",
		CategoryDevelopment:    "code_execution",
		CategoryBrowser:        "web_browsing",
		CategoryVideo:          "video_rendering",
		Category3D:             "3d_rendering",
		CategoryAI:             "ai_inference",
		CategoryDataProcessing: "data_processing",
		CategoryOffice:         "document_processing",
		CategoryCommunication:  "communication",
		CategoryGaming:         "gaming",
		CategorySystem:         "system",
	}

	workloadType, ok := categoryToWorkload[app.Category]
	if !ok {
		return nil
	}

	adapters := am.registry.ListAll()
	for _, reg := range adapters {
		for _, wt := range reg.Manifest.SupportedWorkloadTypes {
			if strings.EqualFold(wt, workloadType) {
				return &AdapterMatch{
					AdapterID:       reg.Manifest.ID,
					AdapterName:     reg.Manifest.Name,
					AdapterVersion:  reg.Manifest.Version,
					Trusted:         reg.Enabled,
					Compatible:      reg.Enabled,
					RequiredCaps:    reg.Manifest.RequiredCapabilities,
					AvailableCaps:   reg.Manifest.RequiredCapabilities,
					MatchConfidence: 0.7,
					MatchReason:     fmt.Sprintf("Category %s matches workload type %s", app.Category, workloadType),
				}
			}
		}
	}

	return nil
}

// MatchByExecutable matches an application by its executable path
func (am *AdapterMatcher) MatchByExecutable(exePath string) *AdapterMatch {
	am.mu.RLock()
	defer am.mu.RUnlock()

	if match, ok := am.cache[strings.ToLower(exePath)]; ok {
		return match
	}

	return nil
}

// MatchByName matches an application by name
func (am *AdapterMatcher) MatchByName(name string) *AdapterMatch {
	am.mu.RLock()
	defer am.mu.RUnlock()

	nameLower := strings.ToLower(name)
	for _, match := range am.cache {
		if strings.EqualFold(match.AdapterName, nameLower) {
			return match
		}
	}
	return nil
}

// GetAdapterDetails returns detailed information about an adapter
func (am *AdapterMatcher) GetAdapterDetails(adapterID string) (*AdapterInfo, bool) {
	_, manifest, ok := am.registry.Get(adapterID)
	if !ok {
		return nil, false
	}

	reg, ok := am.registry.GetRegistration(adapterID)
	if !ok {
		return nil, false
	}

	return &AdapterInfo{
		ID:                     manifest.ID,
		Name:                   manifest.Name,
		Version:                manifest.Version,
		Description:            manifest.Description,
		Publisher:              manifest.Publisher,
		Enabled:                reg.Enabled,
		SupportsDiscovery:      manifest.SupportsDiscovery,
		SupportsAggregation:    manifest.SupportsAggregation,
		SupportsCheckpointing:  manifest.SupportsCheckpointing,
		SupportedWorkloadTypes: manifest.SupportedWorkloadTypes,
		RequiredCapabilities:   manifest.RequiredCapabilities,
		Trusted:                reg.Enabled,
	}, true
}

// ListCompatibleAdapters returns all adapters compatible with an application
func (am *AdapterMatcher) ListCompatibleAdapters(app *DiscoveredApplication) []*AdapterInfo {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var result []*AdapterInfo
	adapters := am.registry.ListAll()

	for _, reg := range adapters {
		if !reg.Enabled {
			continue
		}

		// Check if adapter supports this application's category
		if am.isAdapterCompatible(app, reg) {
			result = append(result, &AdapterInfo{
				ID:                     reg.Manifest.ID,
				Name:                   reg.Manifest.Name,
				Version:                reg.Manifest.Version,
				Description:            reg.Manifest.Description,
				Publisher:              reg.Manifest.Publisher,
				Enabled:                reg.Enabled,
				SupportsDiscovery:      reg.Manifest.SupportsDiscovery,
				SupportsAggregation:    reg.Manifest.SupportsAggregation,
				SupportsCheckpointing:  reg.Manifest.SupportsCheckpointing,
				SupportedWorkloadTypes: reg.Manifest.SupportedWorkloadTypes,
				RequiredCapabilities:   reg.Manifest.RequiredCapabilities,
				Trusted:                reg.Enabled,
			})
		}
	}

	return result
}

// isAdapterCompatible checks if an adapter is compatible with an application
func (am *AdapterMatcher) isAdapterCompatible(app *DiscoveredApplication, reg adapter.RegisteredAdapter) bool {
	// Check if adapter supports the application's category
	categoryToWorkload := map[ApplicationCategory]string{
		CategoryIDE:            "code_execution",
		CategoryDevelopment:    "code_execution",
		CategoryBrowser:        "web_browsing",
		CategoryVideo:          "video_rendering",
		Category3D:             "3d_rendering",
		CategoryAI:             "ai_inference",
		CategoryDataProcessing: "data_processing",
		CategoryOffice:         "document_processing",
		CategoryCommunication:  "communication",
		CategoryGaming:         "gaming",
		CategorySystem:         "system",
	}

	workloadType, ok := categoryToWorkload[app.Category]
	if !ok {
		return false
	}

	for _, wt := range reg.Manifest.SupportedWorkloadTypes {
		if strings.EqualFold(wt, workloadType) {
			return true
		}
	}

	return false
}

// GetCacheStats returns cache statistics
func (am *AdapterMatcher) GetCacheStats() map[string]any {
	am.mu.RLock()
	defer am.mu.RUnlock()

	return map[string]any{
		"cache_size":    len(am.cache),
		"last_refresh":  am.lastRefresh,
		"cache_expiry":  am.cacheExpiry.String(),
		"adapter_count": len(am.registry.ListAll()),
	}
}

// ClearCache clears the adapter match cache
func (am *AdapterMatcher) ClearCache() {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.cache = make(map[string]*AdapterMatch)
	am.lastRefresh = time.Time{}
}

