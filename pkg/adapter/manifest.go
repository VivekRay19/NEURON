package adapter

import (
	"time"
)

// AdapterAPIVersion represents the version of the adapter API.
// Increment when breaking changes are made to the adapter interface.
const AdapterAPIVersion = 1

// AdapterManifest contains metadata about an application adapter.
type AdapterManifest struct {
	// ID is a unique identifier for this adapter (e.g., "com.example.batch-text-analysis").
	// Must be a valid reverse-DNS identifier.
	ID string `json:"id"`

	// Name is a human-readable display name.
	Name string `json:"name"`

	// Version is the adapter's semantic version (e.g., "1.0.0").
	Version string `json:"version"`

	// MinAdapterVersion is the minimum adapter version required by the workload.
	MinAdapterVersion string `json:"min_adapter_version,omitempty"`

	// MaxAdapterVersion is the maximum adapter version supported by the workload.
	MaxAdapterVersion string `json:"max_adapter_version,omitempty"`

	// APIVersion is the NEURON adapter API version this adapter was built against.
	APIVersion int `json:"api_version"`

	// Description provides a human-readable description of the adapter's purpose.
	Description string `json:"description"`

	// Publisher identifies the organization or individual who created the adapter.
	Publisher string `json:"publisher,omitempty"`

	// SupportedOS lists the operating systems this adapter supports.
	SupportedOS []string `json:"supported_os,omitempty"`

	// SupportedArch lists the CPU architectures this adapter supports.
	SupportedArch []string `json:"supported_arch,omitempty"`

	// SupportedApplications lists the application identifiers this adapter works with.
	SupportedApplications []ApplicationIdentity `json:"supported_applications,omitempty"`

	// SupportedWorkloadTypes lists the workload types this adapter can produce.
	SupportedWorkloadTypes []string `json:"supported_workload_types,omitempty"`

	// RequiredCapabilities lists NEURON capabilities required by this adapter.
	RequiredCapabilities []string `json:"required_capabilities,omitempty"`

	// RequiredPermissions lists permissions needed by the adapter.
	RequiredPermissions []string `json:"required_permissions,omitempty"`

	// ResourceRequirements describes the default resource requirements for this adapter.
	ResourceRequirements *ResourceRequirements `json:"resource_requirements,omitempty"`

	// Trusted indicates if this adapter is trusted (signed/verified).
	Trusted bool `json:"trusted,omitempty"`

	// IsolationLevel specifies the required isolation level.
	IsolationLevel string `json:"isolation_level,omitempty"`

	// ConfigSchema is a JSON Schema document describing the adapter's configuration.
	ConfigSchema string `json:"config_schema,omitempty"`

	// SupportsDiscovery indicates whether the adapter can discover workloads automatically.
	SupportsDiscovery bool `json:"supports_discovery,omitempty"`

	// SupportsAggregation indicates whether the adapter can aggregate results.
	SupportsAggregation bool `json:"supports_aggregation,omitempty"`

	// SupportsCheckpointing indicates whether the adapter supports checkpointing.
	SupportsCheckpointing bool `json:"supports_checkpointing,omitempty"`

	// CreatedAt is when this manifest was generated.
	CreatedAt time.Time `json:"created_at,omitempty"`

	// UpdatedAt is when this manifest was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// Validate checks the manifest for required fields and consistency.
func (m *AdapterManifest) Validate() error {
	if m.ID == "" {
		return ErrMissingField("id")
	}
	if m.Name == "" {
		return ErrMissingField("name")
	}
	if m.Version == "" {
		return ErrMissingField("version")
	}
	if m.APIVersion <= 0 {
		return ErrInvalidField("api_version", "must be positive")
	}
	if m.APIVersion > AdapterAPIVersion {
		return ErrInvalidField("api_version", "adapter requires a newer NEURON adapter API")
	}
	if !isValidReverseDNS(m.ID) {
		return ErrInvalidField("id", "must be a valid reverse-DNS identifier")
	}
	return nil
}

// ErrMissingField indicates a required field is missing.
func ErrMissingField(field string) error {
	return &ValidationError{Field: field, Message: "required field is missing"}
}

// ErrInvalidField indicates a field has an invalid value.
func ErrInvalidField(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}

// ValidationError represents a manifest validation error.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return "adapter manifest validation failed: " + e.Field + " - " + e.Message
}

// isValidReverseDNS checks if a string looks like a valid reverse-DNS identifier.
func isValidReverseDNS(s string) bool {
	if s == "" {
		return false
	}
	// Basic check: contains at least one dot, no spaces, valid characters
	for _, r := range s {
		if r == ' ' {
			return false
		}
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '.' && r != '-' && r != '_' {
			return false
		}
	}
	// Must have at least one dot for reverse-DNS
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '.' {
			return true
		}
	}
	return false
}

// ApplicationIdentity identifies a specific application instance.
type ApplicationIdentity struct {
	ID          string          `json:"id"`
	DisplayName string          `json:"display_name"`
	Executable  string          `json:"executable,omitempty"`
	Version     string          `json:"version,omitempty"`
	ProcessIDs  []int           `json:"process_ids,omitempty"`
	OS          string          `json:"os,omitempty"`
	Arch        string          `json:"arch,omitempty"`
	Metadata    AdapterMetadata `json:"metadata,omitempty"`
}

// AdapterMetadata holds arbitrary adapter-specific metadata.
// It is an alias of Metadata so adapter authors can use either name.
type AdapterMetadata = Metadata
