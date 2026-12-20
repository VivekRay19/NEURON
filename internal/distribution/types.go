package distribution

import (
	"encoding/json"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
)

// DistributionMode is the canonical distribution mode defined in interfaces.
// The alias keeps existing distribution call sites unchanged while avoiding a
// second competing definition.
type DistributionMode = interfaces.DistributionMode

const (
	// ModeManual means distribution must be explicitly triggered by user.
	ModeManual = interfaces.ModeManual
	// ModeAutomatic means distribution happens automatically when beneficial.
	ModeAutomatic = interfaces.ModeAutomatic
	// ModeHybrid means automatic with user approval for certain actions.
	ModeHybrid = interfaces.ModeHybrid
)

// ResourceAllocation and NetworkConstraints are canonical value types shared
// with the coordinator and scheduler through internal/interfaces.
type ResourceAllocation = interfaces.ResourceAllocation
type NetworkConstraints = interfaces.NetworkConstraints

// DistributionPolicy defines the distribution policy for a specific application.
type DistributionPolicy struct {
	ApplicationID              string             `json:"application_id"`
	Mode                       DistributionMode   `json:"mode"`
	Enabled                    bool               `json:"enabled"`
	RequireApproval            bool               `json:"require_approval"`
	AllowedWorkloadTypes       []string           `json:"allowed_workload_types"`
	ApprovedAdapterIDs         []string           `json:"approved_adapter_ids"`
	MinCompatibilityConfidence float64            `json:"min_compatibility_confidence"`
	MinBenefitThreshold        float64            `json:"min_benefit_threshold"`
	MaxResourceAllocation      ResourceAllocation `json:"max_resource_allocation"`
	NetworkConstraints         NetworkConstraints `json:"network_constraints"`
	LocalExecutionPreference   bool               `json:"local_execution_preference"`
	Priority                   int                `json:"priority"`
	CreatedAt                  time.Time          `json:"created_at"`
	UpdatedAt                  time.Time          `json:"updated_at"`
}

// MarshalJSON implements custom JSON marshaling for DistributionPolicy.
func (p *DistributionPolicy) MarshalJSON() ([]byte, error) {
	type Alias DistributionPolicy
	return json.Marshal(&struct {
		*Alias
		AllowedWorkloadTypes string `json:"allowed_workload_types"`
		ApprovedAdapterIDs   string `json:"approved_adapter_ids"`
		AllowedWorkerIDs     string `json:"allowed_worker_ids"`
		ExcludedWorkerIDs    string `json:"excluded_worker_ids"`
	}{
		Alias:                (*Alias)(p),
		AllowedWorkloadTypes: mustMarshalJSON(p.AllowedWorkloadTypes),
		ApprovedAdapterIDs:   mustMarshalJSON(p.ApprovedAdapterIDs),
		AllowedWorkerIDs:     mustMarshalJSON(p.NetworkConstraints.AllowedWorkerIDs),
		ExcludedWorkerIDs:    mustMarshalJSON(p.NetworkConstraints.ExcludedWorkerIDs),
	})
}

// UnmarshalJSON implements custom JSON unmarshaling for DistributionPolicy.
func (p *DistributionPolicy) UnmarshalJSON(data []byte) error {
	type Alias DistributionPolicy
	aux := &struct {
		*Alias
		AllowedWorkloadTypes string `json:"allowed_workload_types"`
		ApprovedAdapterIDs   string `json:"approved_adapter_ids"`
		AllowedWorkerIDs     string `json:"allowed_worker_ids"`
		ExcludedWorkerIDs    string `json:"excluded_worker_ids"`
	}{
		Alias: (*Alias)(p),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	p.AllowedWorkloadTypes = mustUnmarshalJSONStringArray(aux.AllowedWorkloadTypes)
	p.ApprovedAdapterIDs = mustUnmarshalJSONStringArray(aux.ApprovedAdapterIDs)
	p.NetworkConstraints.AllowedWorkerIDs = mustUnmarshalJSONStringArray(aux.AllowedWorkerIDs)
	p.NetworkConstraints.ExcludedWorkerIDs = mustUnmarshalJSONStringArray(aux.ExcludedWorkerIDs)
	return nil
}

func mustMarshalJSON(v []string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func mustUnmarshalJSONStringArray(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	_ = json.Unmarshal([]byte(s), &result)
	return result
}

// DefaultDistributionPolicy returns a default policy for an application.
func DefaultDistributionPolicy(appID string) *DistributionPolicy {
	return &DistributionPolicy{
		ApplicationID:              appID,
		Mode:                       ModeManual,
		Enabled:                    false,
		RequireApproval:            false,
		AllowedWorkloadTypes:       nil,
		ApprovedAdapterIDs:         nil,
		MinCompatibilityConfidence: 0.7,
		MinBenefitThreshold:        1.2,
		MaxResourceAllocation: ResourceAllocation{
			CPUPercent:         50,
			MemoryMB:           4096,
			DiskMB:             10240,
			GPUCount:           0,
			MaxConcurrentTasks: 2,
		},
		NetworkConstraints: NetworkConstraints{
			MaxLatencyMs:     100,
			MinBandwidthMBps: 10.0,
		},
		LocalExecutionPreference: false,
		Priority:                 0,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

