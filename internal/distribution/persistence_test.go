package distribution

import (
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	// Use in-memory SQLite for testing
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}
	return db
}

func TestDistributionPolicyPersistence(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewDistributionPolicyStore(db)

	policy := &DistributionPolicy{
		ApplicationID:       "test-app",
		Mode:                ModeAutomatic,
		Enabled:             true,
		MinBenefitThreshold: 1.5,
		MaxResourceAllocation: ResourceAllocation{
			CPUPercent: 50,
			MemoryMB:   4096,
		},
	}

	err := store.SavePolicy(policy)
	assert.NoError(t, err)

	loaded, err := store.GetPolicy("test-app")
	assert.NoError(t, err)
	assert.Equal(t, policy.Mode, loaded.Mode)
	assert.Equal(t, policy.MinBenefitThreshold, loaded.MinBenefitThreshold)
	assert.Equal(t, policy.MaxResourceAllocation.CPUPercent, loaded.MaxResourceAllocation.CPUPercent)
	assert.Equal(t, policy.MaxResourceAllocation.MemoryMB, loaded.MaxResourceAllocation.MemoryMB)
	assert.Equal(t, policy.ApplicationID, loaded.ApplicationID)
	assert.Equal(t, policy.Enabled, loaded.Enabled)
	// Check timestamps are set
	assert.True(t, !loaded.CreatedAt.IsZero())
	assert.True(t, !loaded.UpdatedAt.IsZero())
	assert.True(t, loaded.UpdatedAt.After(loaded.CreatedAt) || loaded.UpdatedAt.Equal(loaded.CreatedAt))
}

func TestDistributionPolicyPersistence_FullFields(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewDistributionPolicyStore(db)

	policy := &DistributionPolicy{
		ApplicationID:              "full-app",
		Mode:                       ModeHybrid,
		Enabled:                    true,
		RequireApproval:            true,
		AllowedWorkloadTypes:       []string{"video_rendering", "batch_processing"},
		ApprovedAdapterIDs:         []string{"adapter-1", "adapter-2"},
		MinCompatibilityConfidence: 0.8,
		MinBenefitThreshold:        2.0,
		MaxResourceAllocation: ResourceAllocation{
			CPUPercent:         75,
			MemoryMB:           8192,
			DiskMB:             10240,
			GPUCount:           1,
			MaxConcurrentTasks: 4,
		},
		NetworkConstraints: NetworkConstraints{
			MaxLatencyMs:      50,
			MinBandwidthMBps:  100.0,
			AllowedWorkerIDs:  []string{"worker-1", "worker-2"},
			ExcludedWorkerIDs: []string{"worker-3"},
		},
		LocalExecutionPreference: true,
		Priority:                 10,
	}

	err := store.SavePolicy(policy)
	assert.NoError(t, err)

	loaded, err := store.GetPolicy("full-app")
	assert.NoError(t, err)
	assert.Equal(t, policy.ApplicationID, loaded.ApplicationID)
	assert.Equal(t, policy.Mode, loaded.Mode)
	assert.Equal(t, policy.Enabled, loaded.Enabled)
	assert.Equal(t, policy.RequireApproval, loaded.RequireApproval)
	assert.Equal(t, policy.AllowedWorkloadTypes, loaded.AllowedWorkloadTypes)
	assert.Equal(t, policy.ApprovedAdapterIDs, loaded.ApprovedAdapterIDs)
	assert.Equal(t, policy.MinCompatibilityConfidence, loaded.MinCompatibilityConfidence)
	assert.Equal(t, policy.MinBenefitThreshold, loaded.MinBenefitThreshold)
	assert.Equal(t, policy.MaxResourceAllocation, loaded.MaxResourceAllocation)
	assert.Equal(t, policy.NetworkConstraints, loaded.NetworkConstraints)
	assert.Equal(t, policy.LocalExecutionPreference, loaded.LocalExecutionPreference)
	assert.Equal(t, policy.Priority, loaded.Priority)
}

func TestDistributionPolicyPersistence_ListPolicies(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewDistributionPolicyStore(db)

	policies := []*DistributionPolicy{
		{ApplicationID: "app-1", Mode: ModeManual, Enabled: true},
		{ApplicationID: "app-2", Mode: ModeAutomatic, Enabled: true},
		{ApplicationID: "app-3", Mode: ModeHybrid, Enabled: false},
	}

	for _, p := range policies {
		err := store.SavePolicy(p)
		assert.NoError(t, err)
	}

	loaded, err := store.ListPolicies()
	assert.NoError(t, err)
	assert.Len(t, loaded, 3)

	// Verify all policies are present
	appIDs := make(map[string]bool)
	for _, p := range loaded {
		appIDs[p.ApplicationID] = true
	}
	assert.True(t, appIDs["app-1"])
	assert.True(t, appIDs["app-2"])
	assert.True(t, appIDs["app-3"])
}

func TestDistributionPolicyPersistence_DeletePolicy(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewDistributionPolicyStore(db)

	policy := &DistributionPolicy{
		ApplicationID: "delete-app",
		Mode:          ModeAutomatic,
		Enabled:       true,
	}
	err := store.SavePolicy(policy)
	assert.NoError(t, err)

	// Verify it exists
	loaded, err := store.GetPolicy("delete-app")
	assert.NoError(t, err)
	assert.Equal(t, "delete-app", loaded.ApplicationID)

	// Delete it
	err = store.DeletePolicy("delete-app")
	assert.NoError(t, err)

	// Verify it's gone
	_, err = store.GetPolicy("delete-app")
	assert.Error(t, err) // Should return error for not found
}

func TestDistributionPolicyPersistence_UpdatePolicy(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	store := NewDistributionPolicyStore(db)

	policy := &DistributionPolicy{
		ApplicationID:       "update-app",
		Mode:                ModeManual,
		Enabled:             true,
		MinBenefitThreshold: 1.0,
	}
	err := store.SavePolicy(policy)
	assert.NoError(t, err)

	// Small delay to ensure different timestamp
	time.Sleep(10 * time.Millisecond)

	// Update the policy
	policy.Mode = ModeAutomatic
	policy.MinBenefitThreshold = 2.0
	err = store.SavePolicy(policy)
	assert.NoError(t, err)

	loaded, err := store.GetPolicy("update-app")
	assert.NoError(t, err)
	assert.Equal(t, ModeAutomatic, loaded.Mode)
	assert.Equal(t, 2.0, loaded.MinBenefitThreshold)
	assert.True(t, loaded.UpdatedAt.After(loaded.CreatedAt))
}

