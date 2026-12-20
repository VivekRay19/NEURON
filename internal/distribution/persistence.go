package distribution

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/VivekRay19/NEURON/internal/storage"
)

var (
	ErrPolicyNotFound = errors.New("distribution policy not found")
)

// DistributionPolicyStore handles persistence of distribution policies.
type DistributionPolicyStore struct {
	db *storage.DB
}

// NewDistributionPolicyStore creates a new policy store.
func NewDistributionPolicyStore(db *storage.DB) *DistributionPolicyStore {
	return &DistributionPolicyStore{db: db}
}

// SavePolicy saves or updates a distribution policy.
func (s *DistributionPolicyStore) SavePolicy(p *DistributionPolicy) error {
	if p.ApplicationID == "" {
		return errors.New("application_id is required")
	}

	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	p.UpdatedAt = time.Now()

	allowedWorkloadTypes, _ := json.Marshal(p.AllowedWorkloadTypes)
	approvedAdapterIDs, _ := json.Marshal(p.ApprovedAdapterIDs)
	allowedWorkerIDs, _ := json.Marshal(p.NetworkConstraints.AllowedWorkerIDs)
	excludedWorkerIDs, _ := json.Marshal(p.NetworkConstraints.ExcludedWorkerIDs)

	query := `
		INSERT INTO distribution_policies (
			application_id, mode, enabled, require_approval,
			allowed_workload_types, approved_adapter_ids,
			min_compatibility_confidence, min_benefit_threshold,
			max_cpu_percent, max_memory_mb, max_disk_mb, max_gpu_count, max_concurrent_tasks,
			max_latency_ms, min_bandwidth_mbps,
			allowed_worker_ids, excluded_worker_ids,
			local_execution_preference, priority,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(application_id) DO UPDATE SET
			mode = excluded.mode,
			enabled = excluded.enabled,
			require_approval = excluded.require_approval,
			allowed_workload_types = excluded.allowed_workload_types,
			approved_adapter_ids = excluded.approved_adapter_ids,
			min_compatibility_confidence = excluded.min_compatibility_confidence,
			min_benefit_threshold = excluded.min_benefit_threshold,
			max_cpu_percent = excluded.max_cpu_percent,
			max_memory_mb = excluded.max_memory_mb,
			max_disk_mb = excluded.max_disk_mb,
			max_gpu_count = excluded.max_gpu_count,
			max_concurrent_tasks = excluded.max_concurrent_tasks,
			max_latency_ms = excluded.max_latency_ms,
			min_bandwidth_mbps = excluded.min_bandwidth_mbps,
			allowed_worker_ids = excluded.allowed_worker_ids,
			excluded_worker_ids = excluded.excluded_worker_ids,
			local_execution_preference = excluded.local_execution_preference,
			priority = excluded.priority,
			updated_at = excluded.updated_at
	`

	_, err := s.db.Exec(query,
		p.ApplicationID,
		p.Mode,
		p.Enabled,
		p.RequireApproval,
		string(allowedWorkloadTypes),
		string(approvedAdapterIDs),
		p.MinCompatibilityConfidence,
		p.MinBenefitThreshold,
		p.MaxResourceAllocation.CPUPercent,
		p.MaxResourceAllocation.MemoryMB,
		p.MaxResourceAllocation.DiskMB,
		p.MaxResourceAllocation.GPUCount,
		p.MaxResourceAllocation.MaxConcurrentTasks,
		p.NetworkConstraints.MaxLatencyMs,
		p.NetworkConstraints.MinBandwidthMBps,
		string(allowedWorkerIDs),
		string(excludedWorkerIDs),
		p.LocalExecutionPreference,
		p.Priority,
		p.CreatedAt.UnixMilli(),
		p.UpdatedAt.UnixMilli(),
	)

	return err
}

// GetPolicy retrieves a distribution policy by application ID.
func (s *DistributionPolicyStore) GetPolicy(appID string) (*DistributionPolicy, error) {
	query := `
		SELECT
			application_id, mode, enabled, require_approval,
			allowed_workload_types, approved_adapter_ids,
			min_compatibility_confidence, min_benefit_threshold,
			max_cpu_percent, max_memory_mb, max_disk_mb, max_gpu_count, max_concurrent_tasks,
			max_latency_ms, min_bandwidth_mbps,
			allowed_worker_ids, excluded_worker_ids,
			local_execution_preference, priority,
			created_at, updated_at
		FROM distribution_policies
		WHERE application_id = ?
	`

	row := s.db.QueryRow(query, appID)
	return s.scanPolicy(row)
}

// ListPolicies retrieves all distribution policies.
func (s *DistributionPolicyStore) ListPolicies() ([]*DistributionPolicy, error) {
	query := `
		SELECT
			application_id, mode, enabled, require_approval,
			allowed_workload_types, approved_adapter_ids,
			min_compatibility_confidence, min_benefit_threshold,
			max_cpu_percent, max_memory_mb, max_disk_mb, max_gpu_count, max_concurrent_tasks,
			max_latency_ms, min_bandwidth_mbps,
			allowed_worker_ids, excluded_worker_ids,
			local_execution_preference, priority,
			created_at, updated_at
		FROM distribution_policies
		ORDER BY priority DESC, application_id
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []*DistributionPolicy
	for rows.Next() {
		policy, err := s.scanPolicy(rows)
		if err != nil {
			return nil, err
		}
		policies = append(policies, policy)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return policies, nil
}

// DeletePolicy deletes a distribution policy by application ID.
func (s *DistributionPolicyStore) DeletePolicy(appID string) error {
	query := `DELETE FROM distribution_policies WHERE application_id = ?`
	result, err := s.db.Exec(query, appID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrPolicyNotFound
	}

	return nil
}

// scanPolicy scans a policy from a row or row scanner.
func (s *DistributionPolicyStore) scanPolicy(scanner interface {
	Scan(dest ...interface{}) error
}) (*DistributionPolicy, error) {
	var (
		policy               DistributionPolicy
		allowedWorkloadTypes string
		approvedAdapterIDs   string
		allowedWorkerIDs     string
		excludedWorkerIDs    string
		createdAtMs          int64
		updatedAtMs          int64
		mode                 string
	)

	err := scanner.Scan(
		&policy.ApplicationID,
		&mode,
		&policy.Enabled,
		&policy.RequireApproval,
		&allowedWorkloadTypes,
		&approvedAdapterIDs,
		&policy.MinCompatibilityConfidence,
		&policy.MinBenefitThreshold,
		&policy.MaxResourceAllocation.CPUPercent,
		&policy.MaxResourceAllocation.MemoryMB,
		&policy.MaxResourceAllocation.DiskMB,
		&policy.MaxResourceAllocation.GPUCount,
		&policy.MaxResourceAllocation.MaxConcurrentTasks,
		&policy.NetworkConstraints.MaxLatencyMs,
		&policy.NetworkConstraints.MinBandwidthMBps,
		&allowedWorkerIDs,
		&excludedWorkerIDs,
		&policy.LocalExecutionPreference,
		&policy.Priority,
		&createdAtMs,
		&updatedAtMs,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrPolicyNotFound
		}
		return nil, err
	}

	policy.Mode = DistributionMode(mode)
	_ = json.Unmarshal([]byte(allowedWorkloadTypes), &policy.AllowedWorkloadTypes)
	_ = json.Unmarshal([]byte(approvedAdapterIDs), &policy.ApprovedAdapterIDs)
	_ = json.Unmarshal([]byte(allowedWorkerIDs), &policy.NetworkConstraints.AllowedWorkerIDs)
	_ = json.Unmarshal([]byte(excludedWorkerIDs), &policy.NetworkConstraints.ExcludedWorkerIDs)

	policy.CreatedAt = time.UnixMilli(createdAtMs)
	policy.UpdatedAt = time.UnixMilli(updatedAtMs)

	return &policy, nil
}

