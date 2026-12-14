package adapter

import (
	"fmt"
	"sync"
	"time"
)

// AdapterRegistry manages registration and lookup of application adapters.
type AdapterRegistry struct {
	mu       sync.RWMutex
	adapters map[string]*RegisteredAdapter
}

// RegisteredAdapter holds a registered adapter with its metadata.
type RegisteredAdapter struct {
	Adapter      ApplicationAdapter
	Manifest     AdapterManifest
	Enabled      bool
	RegisteredAt time.Time
}

// NewAdapterRegistry creates a new adapter registry.
func NewAdapterRegistry() *AdapterRegistry {
	return &AdapterRegistry{
		adapters: make(map[string]*RegisteredAdapter),
	}
}

// Register registers an adapter in the registry.
// Returns an error if an adapter with the same ID is already registered
// with a different version, or if the manifest is invalid.
func (r *AdapterRegistry) Register(adapter ApplicationAdapter) error {
	manifest := adapter.Manifest()
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.adapters[manifest.ID]
	if exists {
		if existing.Manifest.Version != manifest.Version {
			return fmt.Errorf("adapter %s already registered with version %s, cannot register version %s",
				manifest.ID, existing.Manifest.Version, manifest.Version)
		}
		// Same version, update the adapter
		existing.Adapter = adapter
		existing.Manifest = manifest
		existing.Enabled = true
		return nil
	}

	r.adapters[manifest.ID] = &RegisteredAdapter{
		Adapter:      adapter,
		Manifest:     manifest,
		Enabled:      true,
		RegisteredAt: time.Now(),
	}
	return nil
}

// Unregister removes an adapter from the registry.
func (r *AdapterRegistry) Unregister(adapterID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.adapters[adapterID]; !exists {
		return fmt.Errorf("adapter %s not registered", adapterID)
	}
	delete(r.adapters, adapterID)
	return nil
}

// Get retrieves a registered adapter by ID.
func (r *AdapterRegistry) Get(adapterID string) (ApplicationAdapter, AdapterManifest, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return nil, AdapterManifest{}, false
	}
	if !reg.Enabled {
		return nil, AdapterManifest{}, false
	}
	return reg.Adapter, reg.Manifest, true
}

// GetManifest retrieves the manifest for a registered adapter.
func (r *AdapterRegistry) GetManifest(adapterID string) (AdapterManifest, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return AdapterManifest{}, false
	}
	return reg.Manifest, true
}

// List returns all registered adapters.
func (r *AdapterRegistry) List() []AdapterManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	manifests := make([]AdapterManifest, 0, len(r.adapters))
	for _, reg := range r.adapters {
		if reg.Enabled {
			manifests = append(manifests, reg.Manifest)
		}
	}
	return manifests
}

// ListEnabled returns all enabled registered adapters.
func (r *AdapterRegistry) ListEnabled() []AdapterManifest {
	return r.List()
}

// GetRegistration returns a registered adapter including disabled ones.
func (r *AdapterRegistry) GetRegistration(adapterID string) (RegisteredAdapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return RegisteredAdapter{}, false
	}
	return *reg, true
}

// ListAll returns every registered adapter, including disabled ones.
func (r *AdapterRegistry) ListAll() []RegisteredAdapter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	adapters := make([]RegisteredAdapter, 0, len(r.adapters))
	for _, reg := range r.adapters {
		adapters = append(adapters, *reg)
	}
	return adapters
}

// ListByCapability returns adapters that support a specific capability.
func (r *AdapterRegistry) ListByCapability(cap AdapterCapability) []AdapterManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	manifests := make([]AdapterManifest, 0)
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}
		switch cap {
		case CapabilityDiscovery:
			if reg.Manifest.SupportsDiscovery {
				manifests = append(manifests, reg.Manifest)
			}
		case CapabilityAggregation:
			if reg.Manifest.SupportsAggregation {
				manifests = append(manifests, reg.Manifest)
			}
		case CapabilityCheckpointing:
			if reg.Manifest.SupportsCheckpointing {
				manifests = append(manifests, reg.Manifest)
			}
		case CapabilityStreaming:
			// Not yet implemented in manifest
		case CapabilityDependencies:
			// Not yet implemented in manifest
		}
	}
	return manifests
}

// Enable enables a registered adapter.
func (r *AdapterRegistry) Enable(adapterID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return fmt.Errorf("adapter %s not registered", adapterID)
	}
	reg.Enabled = true
	return nil
}

// Disable disables a registered adapter without unregistering it.
func (r *AdapterRegistry) Disable(adapterID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return fmt.Errorf("adapter %s not registered", adapterID)
	}
	reg.Enabled = false
	return nil
}

// IsEnabled checks if an adapter is registered and enabled.
func (r *AdapterRegistry) IsEnabled(adapterID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reg, exists := r.adapters[adapterID]
	return exists && reg.Enabled
}

// FindByWorkloadType finds adapters that support a workload type.
func (r *AdapterRegistry) FindByWorkloadType(workloadType string) []AdapterManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	manifests := make([]AdapterManifest, 0)
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}
		for _, wt := range reg.Manifest.SupportedWorkloadTypes {
			if wt == workloadType {
				manifests = append(manifests, reg.Manifest)
				break
			}
		}
	}
	return manifests
}

// FindByApplication finds adapters that support an application.
func (r *AdapterRegistry) FindByApplication(appID string) []AdapterManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	manifests := make([]AdapterManifest, 0)
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}
		for _, app := range reg.Manifest.SupportedApplications {
			if app.ID == appID {
				manifests = append(manifests, reg.Manifest)
				break
			}
		}
	}
	return manifests
}

// ValidateManifest validates an adapter manifest without registering.
func ValidateManifest(manifest AdapterManifest) error {
	return manifest.Validate()
}

// RegistryStats returns statistics about the registry.
type RegistryStats struct {
	TotalAdapters    int
	EnabledAdapters  int
	DisabledAdapters int
	Capabilities     map[AdapterCapability]int
}

// Stats returns registry statistics.
func (r *AdapterRegistry) Stats() RegistryStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := RegistryStats{
		TotalAdapters: len(r.adapters),
		Capabilities:  make(map[AdapterCapability]int),
	}

	for _, reg := range r.adapters {
		if reg.Enabled {
			stats.EnabledAdapters++
		} else {
			stats.DisabledAdapters++
		}
		if reg.Manifest.SupportsDiscovery {
			stats.Capabilities[CapabilityDiscovery]++
		}
		if reg.Manifest.SupportsAggregation {
			stats.Capabilities[CapabilityAggregation]++
		}
		if reg.Manifest.SupportsCheckpointing {
			stats.Capabilities[CapabilityCheckpointing]++
		}
		if len(reg.Manifest.RequiredCapabilities) > 0 {
			stats.Capabilities[CapabilityResourceRequirements]++
		}
	}
	return stats
}

// AdapterRegistration is a convenience function for registering an adapter with default options.
func RegisterAdapter(registry *AdapterRegistry, adapter ApplicationAdapter) error {
	return registry.Register(adapter)
}

// MustRegisterAdapter registers an adapter and panics on error.
// Useful for initialization code where failure is fatal.
func MustRegisterAdapter(registry *AdapterRegistry, adapter ApplicationAdapter) {
	if err := registry.Register(adapter); err != nil {
		panic(fmt.Sprintf("failed to register adapter: %v", err))
	}
}

// AdapterBuilder helps build and register adapters with a fluent API.
type AdapterBuilder struct {
	registry *AdapterRegistry
	adapter  ApplicationAdapter
}

// NewAdapterBuilder creates a new adapter builder.
func NewAdapterBuilder(registry *AdapterRegistry, adapter ApplicationAdapter) *AdapterBuilder {
	return &AdapterBuilder{
		registry: registry,
		adapter:  adapter,
	}
}

// Register registers the adapter.
func (b *AdapterBuilder) Register() error {
	return b.registry.Register(b.adapter)
}

// WithEnabled sets the initial enabled state.
func (b *AdapterBuilder) WithEnabled(enabled bool) *AdapterBuilder {
	// This would require access to the registry's internal state
	// For now, register then enable/disable
	return b
}

// Build registers the adapter and returns the manifest.
func (b *AdapterBuilder) Build() (AdapterManifest, error) {
	if err := b.registry.Register(b.adapter); err != nil {
		return AdapterManifest{}, err
	}
	return b.adapter.Manifest(), nil
}

// DefaultRegistry is a package-level default registry for convenience.
// In production, create your own registry instance.
var DefaultRegistry = NewAdapterRegistry()

// RegisterDefault registers an adapter in the default registry.
func RegisterDefault(adapter ApplicationAdapter) error {
	return DefaultRegistry.Register(adapter)
}

// GetDefault retrieves an adapter from the default registry.
func GetDefault(adapterID string) (ApplicationAdapter, AdapterManifest, bool) {
	return DefaultRegistry.Get(adapterID)
}

// ListDefault lists all adapters in the default registry.
func ListDefault() []AdapterManifest {
	return DefaultRegistry.List()
}

// FindCompatibleAdapters finds adapters compatible with a workload type and requirements.
func (r *AdapterRegistry) FindCompatibleAdapters(workloadType string, requiredCaps []string) []RegisteredAdapter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var compatible []RegisteredAdapter
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}

		// Check workload type match
		workloadMatch := false
		for _, wt := range reg.Manifest.SupportedWorkloadTypes {
			if wt == workloadType {
				workloadMatch = true
				break
			}
		}
		if !workloadMatch {
			continue
		}

		// Check required capabilities
		capsMatch := true
		for _, reqCap := range requiredCaps {
			found := false
			for _, cap := range reg.Manifest.RequiredCapabilities {
				if cap == reqCap {
					found = true
					break
				}
			}
			if !found {
				capsMatch = false
				break
			}
		}

		if capsMatch {
			compatible = append(compatible, *reg)
		}
	}

	return compatible
}

// GetAdapterCapabilities returns detailed capabilities for an adapter.
func (r *AdapterRegistry) GetAdapterCapabilities(adapterID string) (AdapterCapabilities, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reg, exists := r.adapters[adapterID]
	if !exists {
		return AdapterCapabilities{}, false
	}

	return AdapterCapabilities{
		AdapterID:              reg.Manifest.ID,
		AdapterName:            reg.Manifest.Name,
		AdapterVersion:         reg.Manifest.Version,
		SupportedWorkloadTypes: reg.Manifest.SupportedWorkloadTypes,
		SupportedApplications:  reg.Manifest.SupportedApplications,
		RequiredCapabilities:   reg.Manifest.RequiredCapabilities,
		RequiredPermissions:    reg.Manifest.RequiredPermissions,
		SupportsDiscovery:      reg.Manifest.SupportsDiscovery,
		SupportsAggregation:    reg.Manifest.SupportsAggregation,
		SupportsCheckpointing:  reg.Manifest.SupportsCheckpointing,
		SupportedOS:            reg.Manifest.SupportedOS,
		SupportedArch:          reg.Manifest.SupportedArch,
		Enabled:                reg.Enabled,
		Trusted:                reg.Enabled, // Simplified: enabled = trusted
	}, true
}

// AdapterCapabilities represents detailed adapter capabilities for compatibility queries.
type AdapterCapabilities struct {
	AdapterID              string
	AdapterName            string
	AdapterVersion         string
	SupportedWorkloadTypes []string
	SupportedApplications  []ApplicationIdentity
	RequiredCapabilities   []string
	RequiredPermissions    []string
	SupportsDiscovery      bool
	SupportsAggregation    bool
	SupportsCheckpointing  bool
	SupportedOS            []string
	SupportedArch          []string
	Enabled                bool
	Trusted                bool
}

// ValidateWorkloadCompatibility validates a workload against all registered adapters.
func (r *AdapterRegistry) ValidateWorkloadCompatibility(workloadType string, requiredCaps []string) []AdapterCompatibilityResult {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []AdapterCompatibilityResult
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}

		// Check workload type
		workloadMatch := false
		for _, wt := range reg.Manifest.SupportedWorkloadTypes {
			if wt == workloadType {
				workloadMatch = true
				break
			}
		}

		result := AdapterCompatibilityResult{
			AdapterID:      reg.Manifest.ID,
			AdapterName:    reg.Manifest.Name,
			AdapterVersion: reg.Manifest.Version,
			Outcome:        OutcomeIncompatible,
			EvaluatedAt:    time.Now(),
		}

		if !workloadMatch {
			result.Outcome = OutcomeIncompatible
			result.Constraints = append(result.Constraints, "Workload type not supported")
			results = append(results, result)
			continue
		}

		// Check capabilities
		var checks []RequirementValidation
		capsMatch := true
		for _, reqCap := range requiredCaps {
			found := false
			for _, cap := range reg.Manifest.RequiredCapabilities {
				if cap == reqCap {
					found = true
					break
				}
			}
			checks = append(checks, RequirementValidation{
				Requirement: reqCap,
				Category:    "capability",
				Satisfied:   found,
				Required:    reqCap,
				Available:   "",
				Severity:    SeverityError,
			})
			if !found {
				capsMatch = false
			}
		}
		result.RequirementChecks = checks

		if !capsMatch {
			result.Outcome = OutcomeIncompatible
			result.Constraints = append(result.Constraints, "Missing required capabilities")
		} else {
			result.Outcome = OutcomeCompatible
		}

		// Check if adapter supports compatibility validation
		if _, ok := reg.Adapter.(OptionalCapabilityAdapter); ok {
			// Would call validator.ValidateWorkloadCompatibility here with context
			// For now, use manifest-based validation
		}

		results = append(results, result)
	}

	return results
}
