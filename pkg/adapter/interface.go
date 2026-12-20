package adapter

import (
	"context"
	"errors"
)

// ApplicationAdapter is the interface that all application adapters must implement.
// It provides methods for discovering workloads, creating execution plans,
// and aggregating results.
//
// Adapters should implement this interface to integrate with the NEURON workload runtime.
// For optional capabilities, use the OptionalCapabilities method to declare support.
type ApplicationAdapter interface {
	// Manifest returns the adapter's manifest with metadata and capabilities.
	Manifest() AdapterManifest

	// OptionalCapabilities returns the optional capabilities this adapter supports.
	// This allows the runtime to query capabilities without requiring all methods.
	OptionalCapabilities() []AdapterCapability

	// Discover discovers available workloads in the target application.
	// The scope parameter controls the discovery scope (e.g., specific application, system-wide).
	// Returns a list of discovered workloads or an error.
	Discover(ctx context.Context, scope ApplicationScope) ([]DiscoveredWorkload, error)

	// Plan creates an execution plan for a workload request.
	// The adapter analyzes the request and produces a detailed WorkloadPlan
	// with task definitions, dependencies, and resource requirements.
	Plan(ctx context.Context, request WorkloadRequest) (WorkloadPlan, error)

	// Validate validates a workload plan before submission.
	// Returns an error if the plan is invalid or cannot be executed.
	Validate(ctx context.Context, plan WorkloadPlan) error

	// AggregateResults aggregates task results into an application-level result.
	// Called after all tasks in a workload have completed (or failed).
	AggregateResults(ctx context.Context, plan WorkloadPlan, results []TaskResult) (ApplicationResult, error)

	// OnWorkloadStateChange is called when a workload's state changes.
	// This allows adapters to react to state transitions (e.g., saving intermediate state).
	OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState WorkloadState) error
}

// ApplicationScope defines the scope for workload discovery.
type ApplicationScope struct {
	// ApplicationID limits discovery to a specific application.
	ApplicationID string `json:"application_id,omitempty"`

	// IncludeRunning includes currently running applications.
	IncludeRunning bool `json:"include_running"`

	// IncludeInstalled includes installed but not running applications.
	IncludeInstalled bool `json:"include_installed"`

	// WorkloadTypes limits discovery to specific workload types.
	WorkloadTypes []string `json:"workload_types,omitempty"`

	// Recursive searches recursively (e.g., nested projects).
	Recursive bool `json:"recursive"`
}

// WorkloadState represents the state of a workload in the runtime.
type WorkloadState string

const (
	WorkloadStateDiscovered  WorkloadState = "DISCOVERED"
	WorkloadStateValidating  WorkloadState = "VALIDATING"
	WorkloadStatePlanned     WorkloadState = "PLANNED"
	WorkloadStateSubmitted   WorkloadState = "SUBMITTED"
	WorkloadStateQueued      WorkloadState = "QUEUED"
	WorkloadStateRunning     WorkloadState = "RUNNING"
	WorkloadStateAggregating WorkloadState = "AGGREGATING"
	WorkloadStateCompleted   WorkloadState = "COMPLETED"
	WorkloadStateFailed      WorkloadState = "FAILED"
	WorkloadStateCancelled   WorkloadState = "CANCELLED"
	WorkloadStatePartial     WorkloadState = "PARTIAL"
)

// BaseAdapter provides a default implementation of ApplicationAdapter.
// Adapters can embed this to get default implementations for optional methods.
type BaseAdapter struct{}

// Manifest returns a zero manifest. Must be overridden by concrete adapters.
func (b *BaseAdapter) Manifest() AdapterManifest {
	return AdapterManifest{}
}

// OptionalCapabilities returns no optional capabilities by default.
func (b *BaseAdapter) OptionalCapabilities() []AdapterCapability {
	return nil
}

// Discover returns an error indicating discovery is not supported.
func (b *BaseAdapter) Discover(ctx context.Context, scope ApplicationScope) ([]DiscoveredWorkload, error) {
	return nil, ErrNotSupported("discovery")
}

// Plan returns an error indicating planning is not supported.
func (b *BaseAdapter) Plan(ctx context.Context, request WorkloadRequest) (WorkloadPlan, error) {
	return WorkloadPlan{}, ErrNotSupported("planning")
}

// Validate returns an error indicating validation is not supported.
func (b *BaseAdapter) Validate(ctx context.Context, plan WorkloadPlan) error {
	return ErrNotSupported("validation")
}

// AggregateResults returns an error indicating aggregation is not supported.
func (b *BaseAdapter) AggregateResults(ctx context.Context, plan WorkloadPlan, results []TaskResult) (ApplicationResult, error) {
	return ApplicationResult{}, ErrNotSupported("aggregation")
}

// OnWorkloadStateChange does nothing by default.
func (b *BaseAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState WorkloadState) error {
	return nil
}

// ErrNotSupported indicates a capability is not supported by the adapter.
func ErrNotSupported(capability string) error {
	return &CapabilityError{Capability: capability, Message: "capability not supported by this adapter"}
}

// CapabilityError represents an unsupported capability error.
type CapabilityError struct {
	Capability string
	Message    string
}

func (e *CapabilityError) Error() string {
	return "adapter capability error: " + e.Capability + " - " + e.Message
}

// DiscoveryAdapter is a sub-interface for adapters that support discovery.
type DiscoveryAdapter interface {
	Discover(ctx context.Context, scope ApplicationScope) ([]DiscoveredWorkload, error)
}

// PlanningAdapter is a sub-interface for adapters that support planning.
type PlanningAdapter interface {
	Plan(ctx context.Context, request WorkloadRequest) (WorkloadPlan, error)
	Validate(ctx context.Context, plan WorkloadPlan) error
}

// AggregationAdapter is a sub-interface for adapters that support result aggregation.
type AggregationAdapter interface {
	AggregateResults(ctx context.Context, plan WorkloadPlan, results []TaskResult) (ApplicationResult, error)
}

// StateObserver is a sub-interface for adapters that observe state changes.
type StateObserver interface {
	OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState WorkloadState) error
}

// IsDiscoveryAdapter checks if an adapter supports discovery.
func IsDiscoveryAdapter(a ApplicationAdapter) bool {
	_, ok := a.(DiscoveryAdapter)
	return ok
}

// IsPlanningAdapter checks if an adapter supports planning.
func IsPlanningAdapter(a ApplicationAdapter) bool {
	_, ok := a.(PlanningAdapter)
	return ok
}

// IsAggregationAdapter checks if an adapter supports aggregation.
func IsAggregationAdapter(a ApplicationAdapter) bool {
	_, ok := a.(AggregationAdapter)
	return ok
}

// IsStateObserver checks if an adapter observes state changes.
func IsStateObserver(a ApplicationAdapter) bool {
	_, ok := a.(StateObserver)
	return ok
}

// AdapterError represents an error from an adapter operation.
type AdapterError struct {
	AdapterID   string
	Operation   string
	Err         error
	Recoverable bool
}

func (e *AdapterError) Error() string {
	return "adapter " + e.AdapterID + " " + e.Operation + ": " + e.Err.Error()
}

func (e *AdapterError) Unwrap() error {
	return e.Err
}

// IsRecoverable checks if an adapter error is recoverable.
func IsRecoverable(err error) bool {
	var ae *AdapterError
	return errors.As(err, &ae) && ae.Recoverable
}
