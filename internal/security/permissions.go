package security

import (
	"fmt"
	"sync"
	"time"
)

// AdapterPermission represents a permission that can be granted to an adapter.
type AdapterPermission string

const (
	// PermissionSubmitWorkloads allows the adapter to submit workloads.
	PermissionSubmitWorkloads AdapterPermission = "submit_workloads"
	// PermissionReadAppMetadata allows reading application metadata.
	PermissionReadAppMetadata AdapterPermission = "read_app_metadata"
	// PermissionReadInputAssets allows reading approved input assets.
	PermissionReadInputAssets AdapterPermission = "read_input_assets"
	// PermissionWriteOutputArtifacts allows writing approved output artifacts.
	PermissionWriteOutputArtifacts AdapterPermission = "write_output_artifacts"
	// PermissionRemoteExecution allows requesting remote worker execution.
	PermissionRemoteExecution AdapterPermission = "remote_execution"
	// PermissionRequestCPU allows requesting CPU resources.
	PermissionRequestCPU AdapterPermission = "request_cpu"
	// PermissionRequestMemory allows requesting memory resources.
	PermissionRequestMemory AdapterPermission = "request_memory"
	// PermissionRequestGPU allows requesting GPU resources.
	PermissionRequestGPU AdapterPermission = "request_gpu"
	// PermissionExecuteExternalProcess allows launching approved external processes.
	PermissionExecuteExternalProcess AdapterPermission = "execute_external_process"
	// PermissionNetworkAccess allows requesting network access.
	PermissionNetworkAccess AdapterPermission = "network_access"
	// PermissionAdminOperations allows administrative operations (for internal adapters only).
	PermissionAdminOperations AdapterPermission = "admin_operations"
)

// AllAdapterPermissions is the list of all defined permissions.
var AllAdapterPermissions = []AdapterPermission{
	PermissionSubmitWorkloads,
	PermissionReadAppMetadata,
	PermissionReadInputAssets,
	PermissionWriteOutputArtifacts,
	PermissionRemoteExecution,
	PermissionRequestCPU,
	PermissionRequestMemory,
	PermissionRequestGPU,
	PermissionExecuteExternalProcess,
	PermissionNetworkAccess,
	PermissionAdminOperations,
}

// PermissionSet is a set of permissions.
type PermissionSet map[AdapterPermission]bool

// NewPermissionSet creates a new permission set with the given permissions.
func NewPermissionSet(perms ...AdapterPermission) PermissionSet {
	set := make(PermissionSet)
	for _, p := range perms {
		set[p] = true
	}
	return set
}

// Has checks if the permission set contains a permission.
func (ps PermissionSet) Has(perm AdapterPermission) bool {
	return ps[perm]
}

// Add adds a permission to the set.
func (ps PermissionSet) Add(perm AdapterPermission) {
	ps[perm] = true
}

// Remove removes a permission from the set.
func (ps PermissionSet) Remove(perm AdapterPermission) {
	delete(ps, perm)
}

// Union returns a new set with permissions from both sets.
func (ps PermissionSet) Union(other PermissionSet) PermissionSet {
	result := NewPermissionSet()
	for p := range ps {
		result.Add(p)
	}
	for p := range other {
		result.Add(p)
	}
	return result
}

// Intersection returns a new set with permissions common to both sets.
func (ps PermissionSet) Intersection(other PermissionSet) PermissionSet {
	result := NewPermissionSet()
	for p := range ps {
		if other.Has(p) {
			result.Add(p)
		}
	}
	return result
}

// String returns a string representation of the permission set.
func (ps PermissionSet) String() string {
	var perms []string
	for p := range ps {
		perms = append(perms, string(p))
	}
	return fmt.Sprintf("PermissionSet{%v}", perms)
}

// AdapterTrustLevel represents the trust level of an adapter.
type AdapterTrustLevel string

const (
	// TrustLevelUntrusted - Adapter is registered but not trusted.
	// Cannot submit workloads or access any resources.
	TrustLevelUntrusted AdapterTrustLevel = "untrusted"

	// TrustLevelTrusted - Adapter is explicitly trusted by an administrator.
	// Can submit workloads with granted permissions.
	TrustLevelTrusted AdapterTrustLevel = "trusted"

	// TrustLevelSystem - Built-in adapter that ships with NEURON.
	// Has full permissions but still subject to enforcement.
	TrustLevelSystem AdapterTrustLevel = "system"
)

// AdapterTrustRecord tracks the trust status and permissions of an adapter.
type AdapterTrustRecord struct {
	AdapterID    string
	Version      string
	TrustLevel   AdapterTrustLevel
	Permissions  PermissionSet
	Enabled      bool
	RegisteredAt time.Time
	ApprovedBy   string // Admin who approved
	ApprovedAt   *time.Time
}

// PermissionManager manages adapter permissions and trust.
type PermissionManager struct {
	mu           sync.RWMutex
	adapterTrust map[string]*AdapterTrustRecord
	defaultPerms PermissionSet
	systemPerms  PermissionSet
}

func NewPermissionManager() *PermissionManager {
	pm := &PermissionManager{
		adapterTrust: make(map[string]*AdapterTrustRecord),
		// Default permissions for newly registered adapters (minimal)
		defaultPerms: NewPermissionSet(),
		// System adapters get all permissions
		systemPerms: NewPermissionSet(AllAdapterPermissions...),
	}
	return pm
}

// RegisterAdapter records a new adapter with untrusted status.
func (pm *PermissionManager) RegisterAdapter(adapterID, version string) *AdapterTrustRecord {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record := &AdapterTrustRecord{
		AdapterID:    adapterID,
		Version:      version,
		TrustLevel:   TrustLevelUntrusted,
		Permissions:  NewPermissionSet(),
		Enabled:      false,
		RegisteredAt: time.Now(),
	}
	pm.adapterTrust[adapterID] = record
	return record
}

// GetAdapterTrust returns the trust record for an adapter.
func (pm *PermissionManager) GetAdapterTrust(adapterID string) (*AdapterTrustRecord, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	record, ok := pm.adapterTrust[adapterID]
	return record, ok
}

// SetTrustLevel changes the trust level of an adapter.
func (pm *PermissionManager) SetTrustLevel(adapterID string, level AdapterTrustLevel, adminActor string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	oldLevel := record.TrustLevel
	record.TrustLevel = level
	record.ApprovedBy = adminActor
	now := time.Now()
	record.ApprovedAt = &now

	// Grant default permissions when trust is granted
	if level == TrustLevelTrusted && oldLevel == TrustLevelUntrusted {
		record.Permissions = pm.defaultPerms.Union(record.Permissions)
		record.Enabled = true
	} else if level == TrustLevelUntrusted {
		record.Permissions = NewPermissionSet()
		record.Enabled = false
	}

	return nil
}

// GrantPermission grants a permission to an adapter.
func (pm *PermissionManager) GrantPermission(adapterID string, perm AdapterPermission, adminActor string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	if record.TrustLevel == TrustLevelUntrusted {
		return fmt.Errorf("cannot grant permissions to untrusted adapter")
	}

	record.Permissions.Add(perm)
	return nil
}

// RevokePermission revokes a permission from an adapter.
func (pm *PermissionManager) RevokePermission(adapterID string, perm AdapterPermission, adminActor string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	record.Permissions.Remove(perm)
	return nil
}

// SetPermissions replaces all permissions for an adapter.
func (pm *PermissionManager) SetPermissions(adapterID string, perms PermissionSet, adminActor string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	if record.TrustLevel == TrustLevelUntrusted && len(perms) > 0 {
		return fmt.Errorf("cannot set permissions on untrusted adapter")
	}

	record.Permissions = perms
	return nil
}

// CheckPermission verifies that an adapter has a specific permission.
func (pm *PermissionManager) CheckPermission(adapterID string, perm AdapterPermission) error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	if !record.Enabled {
		return fmt.Errorf("adapter not enabled: %s", adapterID)
	}

	if record.TrustLevel == TrustLevelSystem {
		return nil // System adapters have all permissions
	}

	if !record.Permissions.Has(perm) {
		return fmt.Errorf("adapter %s lacks permission %s", adapterID, perm)
	}

	return nil
}

// CheckPermissions verifies that an adapter has all specified permissions.
func (pm *PermissionManager) CheckPermissions(adapterID string, perms ...AdapterPermission) error {
	for _, perm := range perms {
		if err := pm.CheckPermission(adapterID, perm); err != nil {
			return err
		}
	}
	return nil
}

// ListAdapters returns all registered adapters with their trust status.
func (pm *PermissionManager) ListAdapters() []AdapterTrustInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var result []AdapterTrustInfo
	for _, record := range pm.adapterTrust {
		var perms []string
		for p := range record.Permissions {
			perms = append(perms, string(p))
		}
		result = append(result, AdapterTrustInfo{
			AdapterID:    record.AdapterID,
			Version:      record.Version,
			TrustLevel:   string(record.TrustLevel),
			Permissions:  perms,
			Enabled:      record.Enabled,
			RegisteredAt: record.RegisteredAt,
			ApprovedBy:   record.ApprovedBy,
			ApprovedAt:   record.ApprovedAt,
		})
	}
	return result
}

// AdapterTrustInfo is a summary of adapter trust status.
type AdapterTrustInfo struct {
	AdapterID    string     `json:"adapter_id"`
	Version      string     `json:"version"`
	TrustLevel   string     `json:"trust_level"`
	Permissions  []string   `json:"permissions"`
	Enabled      bool       `json:"enabled"`
	RegisteredAt time.Time  `json:"registered_at"`
	ApprovedBy   string     `json:"approved_by,omitempty"`
	ApprovedAt   *time.Time `json:"approved_at,omitempty"`
}

// SetDefaultPermissions sets the default permissions granted when an adapter is trusted.
func (pm *PermissionManager) SetDefaultPermissions(perms PermissionSet) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.defaultPerms = perms
}

// GetDefaultPermissions returns the default permissions for new trusted adapters.
func (pm *PermissionManager) GetDefaultPermissions() PermissionSet {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.defaultPerms
}

// EnableAdapter enables or disables an adapter.
func (pm *PermissionManager) EnableAdapter(adapterID string, enabled bool) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	record, ok := pm.adapterTrust[adapterID]
	if !ok {
		return fmt.Errorf("adapter not found: %s", adapterID)
	}

	if enabled && record.TrustLevel == TrustLevelUntrusted {
		return fmt.Errorf("cannot enable untrusted adapter")
	}

	record.Enabled = enabled
	return nil
}
