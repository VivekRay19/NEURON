package distribution

import (
	"context"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestEngine creates a DistributionEngine for testing with mocked dependencies
func setupTestEngine(t *testing.T) *DistributionEngine {
	// Create a test coordinator server
	config := coordinator.Config{}
	db := createTestDB(t)
	coord := coordinator.NewServer(config, db)

	// Create adapter registry
	registry := adapter.NewAdapterRegistry()

	// Create compatibility engine
	compatConfig := discovery.DefaultCompatibilityEngineConfig()
	// We'll use a nil discovery and workloadIntel for now, the engine handles it
	compatEngine := discovery.NewCompatibilityEngine(registry, coord, nil, nil, compatConfig)

	// Create benefit estimator
	estConfig := discovery.DefaultEstimatorConfig()
	benefitEst := discovery.NewBenefitEstimator(coord, registry, estConfig)

	// Create policy store
	policyStore := NewDistributionPolicyStore(db)

	// Create engine
	engine := NewDistributionEngine(policyStore, compatEngine, benefitEst, nil, nil)

	// Set global mode to automatic for testing
	engine.SetGlobalMode(interfaces.ModeAutomatic)

	return engine
}

// createTestApp creates a test DiscoveredApplication
func createTestApp(id string, category discovery.ApplicationCategory) *discovery.DiscoveredApplication {
	return &discovery.DiscoveredApplication{
		ID:                 id,
		Name:               id,
		DisplayName:        "Test " + id,
		ExecutablePath:     "/usr/bin/" + id,
		Category:           category,
		Version:            "1.0.0",
		Processes:          []int32{1234},
		ProcessCount:       1,
		TotalCPUPercent:    10.0,
		TotalMemoryPercent: 5.0,
		FirstSeen:          time.Now(),
		LastSeen:           time.Now(),
	}
}

// createTestCompat creates a test WorkloadCompatibility
func createTestCompat(outcome discovery.CompatibilityOutcome) *discovery.WorkloadCompatibility {
	return &discovery.WorkloadCompatibility{
		ApplicationID:     "test-app",
		ApplicationName:   "Test App",
		AdapterID:         "test-adapter",
		AdapterName:       "Test Adapter",
		WorkloadType:      "video_rendering",
		Outcome:           outcome,
		OverallConfidence: 0.85,
		AssessedAt:        time.Now(),
		VersionCompatibility: discovery.VersionCompatibility{
			Compatible: true,
		},
		ResourceCompatibility: discovery.ResourceCompatibility{
			Compatible: true,
		},
		SecurityCompatibility: discovery.SecurityCompatibility{
			Compatible:    true,
			RequiredTrust: discovery.TrustLevelTrusted,
			AdapterTrust:  discovery.TrustLevelTrusted,
		},
		RuntimeCompatibility: discovery.RuntimeCompatibility{
			Compatible: true,
		},
		Decomposition: &discovery.DecompositionPlan{
			Supported:          true,
			SelectedStrategy:   discovery.StrategyFrameBasedRendering,
			RetrySafe:          true,
			Checkpointable:     true,
			EstimatedTaskCount: 8,
		},
	}
}

// createTestEstimate creates a test OffloadBenefitEstimate
func createTestEstimate(speedup float64) *discovery.OffloadBenefitEstimate {
	return &discovery.OffloadBenefitEstimate{
		ApplicationID:               "test-app",
		ApplicationName:             "Test App",
		WorkloadType:                "video_rendering",
		EstimatedSpeedup:            speedup,
		OverallConfidence:           0.8,
		EstimatedTimeSavedSec:       100.0,
		LocalExecutionTimeSec:       200.0,
		DistributedExecutionTimeSec: 80.0,
		GeneratedAt:                 time.Now(),
		ValidUntil:                  time.Now().Add(time.Hour),
	}
}

// createTestDB creates a test database
func createTestDB(t *testing.T) *storage.DB {
	db, err := storage.Open(":memory:")
	require.NoError(t, err)

	// Run migrations
	err = db.Migrate()
	require.NoError(t, err)

	return db
}

func TestDistributionEngineEvaluate(t *testing.T) {
	engine := setupTestEngine(t)

	// App with compatible adapter, sufficient resources
	app := createTestApp("video-editor", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5) // 2.5x speedup

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.True(t, decision.Allowed)
	assert.Equal(t, interfaces.ModeAutomatic, decision.EffectiveMode)
	if be, ok := decision.BenefitEstimate.(*discovery.OffloadBenefitEstimate); ok {
		assert.Greater(t, be.EstimatedSpeedup, 1.0)
	}
	assert.NotEmpty(t, decision.Explanation)
}

func TestDistributionEngineEvaluate_NotCompatible(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("video-editor", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeAdapterUnavailable)
	estimate := createTestEstimate(1.0)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Equal(t, interfaces.ModeManual, decision.EffectiveMode)
	assert.Contains(t, decision.Explanation, "compatible")
}

func TestDistributionEngineEvaluate_BelowBenefitThreshold(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("video-editor", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(1.05) // Below default 1.2 threshold

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "benefit")
}

func TestDistributionEngineEvaluate_RequiresApproval(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a policy that requires approval
	policy := DefaultDistributionPolicy("approval-app")
	policy.Mode = DistributionMode(interfaces.ModeAutomatic)
	policy.RequireApproval = true
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("approval-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.True(t, decision.RequiresApproval)
	assert.Contains(t, decision.Explanation, "approval")
}

func TestDistributionEngineEvaluate_PolicyDisabled(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a disabled policy
	policy := DefaultDistributionPolicy("disabled-app")
	policy.Enabled = false

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("disabled-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "disabled")
}

func TestDistributionEngineEvaluate_GlobalModeOverride(t *testing.T) {
	engine := setupTestEngine(t)

	// Set global mode to manual
	engine.SetGlobalMode(interfaces.ModeManual)

	app := createTestApp("video-editor", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Equal(t, interfaces.ModeManual, decision.EffectiveMode)
}

func TestDistributionEngineEvaluate_PolicyModeOverridesGlobal(t *testing.T) {
	engine := setupTestEngine(t)

	// Set global mode to manual
	engine.SetGlobalMode(interfaces.ModeManual)

	// But create a policy with automatic mode
	policy := DefaultDistributionPolicy("override-app")
	policy.Mode = DistributionMode(interfaces.ModeAutomatic)
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("override-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.True(t, decision.Allowed)
	assert.Equal(t, interfaces.ModeAutomatic, decision.EffectiveMode)
}

func TestDistributionEngineEvaluate_ApprovedAdapters(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a policy with specific approved adapters
	policy := DefaultDistributionPolicy("adapter-app")
	policy.ApprovedAdapterIDs = []string{"approved-adapter"}
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("adapter-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	compat.AdapterID = "unapproved-adapter"
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "adapter")
}

func TestDistributionEngineEvaluate_WorkloadTypeAllowed(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a policy with specific allowed workload types
	policy := DefaultDistributionPolicy("workload-app")
	policy.AllowedWorkloadTypes = []string{"video_rendering"}
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("workload-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	compat.WorkloadType = "ai_inference" // Not in allowed list
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "workload type")
}

func TestDistributionEngineEvaluate_MinCompatibilityConfidence(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a policy with high minimum compatibility confidence
	policy := DefaultDistributionPolicy("confidence-app")
	policy.MinCompatibilityConfidence = 0.95
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("confidence-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	compat.OverallConfidence = 0.85 // Below threshold
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "confidence")
}

func TestDistributionEngineEvaluate_LocalExecutionPreference(t *testing.T) {
	engine := setupTestEngine(t)

	// Create a policy with local execution preference and automatic mode
	policy := DefaultDistributionPolicy("local-app")
	policy.Mode = DistributionMode(interfaces.ModeAutomatic)
	policy.LocalExecutionPreference = true
	policy.Enabled = true

	err := engine.policyStore.SavePolicy(policy)
	require.NoError(t, err)

	app := createTestApp("local-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	// Local execution preference means automatic distribution is not the default
	// but it should still be allowed if explicitly requested
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Explanation, "local")
}

func TestDistributionEngineEvaluate_Constraints(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("constraint-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	compat.Constraints = []string{"GPU required", "High memory usage"}
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	assert.Contains(t, decision.Constraints, "GPU required")
	assert.Contains(t, decision.Constraints, "High memory usage")
}

func TestDistributionEngineEvaluate_ResourceCheckResult(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("resource-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	// ResourceCheckResult should be populated
	assert.NotNil(t, decision.ResourceCheck)
	assert.True(t, decision.ResourceCheck.Passed)
}

func TestDistributionEngineEvaluate_NetworkCheckResult(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("network-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.NotNil(t, decision)
	// NetworkCheckResult should be populated (may pass or fail depending on setup)
	assert.NotNil(t, decision.NetworkCheck)
}

func TestDistributionEngineGetDecision(t *testing.T) {
	engine := setupTestEngine(t)

	app := createTestApp("get-decision-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	// First evaluate
	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)

	// Then get decision
	gotDecision, err := engine.GetDecision("get-decision-app")
	assert.NoError(t, err)
	assert.NotNil(t, gotDecision)
	assert.Equal(t, decision.ApplicationID, gotDecision.ApplicationID)
	assert.Equal(t, decision.Allowed, gotDecision.Allowed)
}

func TestDistributionEngineGetDecision_NotFound(t *testing.T) {
	engine := setupTestEngine(t)

	decision, err := engine.GetDecision("non-existent-app")
	assert.Error(t, err)
	assert.Nil(t, decision)
}

func TestDistributionEngineSetGlobalMode(t *testing.T) {
	engine := setupTestEngine(t)

	engine.SetGlobalMode(interfaces.ModeHybrid)
	// Verify by evaluating an app
	app := createTestApp("mode-app", discovery.CategoryVideo)
	compat := createTestCompat(discovery.OutcomeCompatibleAndBeneficial)
	estimate := createTestEstimate(2.5)

	decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
	assert.NoError(t, err)
	assert.Equal(t, interfaces.ModeHybrid, decision.EffectiveMode)
}

