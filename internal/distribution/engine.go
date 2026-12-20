package distribution

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/rs/zerolog/log"
)

// DistributionEngine evaluates distribution policies for applications
type DistributionEngine struct {
	mu             sync.RWMutex
	policyStore    *DistributionPolicyStore
	compatEngine   *discovery.CompatibilityEngine
	benefitEst     *discovery.BenefitEstimator
	hostProtection interfaces.HostProtection
	networkMonitor interfaces.NetworkMonitor
	globalMode     interfaces.DistributionMode
	decisions      map[string]*interfaces.DistributionDecision // cache of recent decisions
}

// NewDistributionEngine creates a new distribution engine
func NewDistributionEngine(
	policyStore *DistributionPolicyStore,
	compatEngine *discovery.CompatibilityEngine,
	benefitEst *discovery.BenefitEstimator,
	hostProtection interfaces.HostProtection,
	networkMonitor interfaces.NetworkMonitor,
) *DistributionEngine {
	return &DistributionEngine{
		policyStore:    policyStore,
		compatEngine:   compatEngine,
		benefitEst:     benefitEst,
		hostProtection: hostProtection,
		networkMonitor: networkMonitor,
		globalMode:     interfaces.ModeManual,
		decisions:      make(map[string]*interfaces.DistributionDecision),
	}
}

// SetGlobalMode sets the global distribution mode
func (e *DistributionEngine) SetGlobalMode(mode interfaces.DistributionMode) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalMode = mode
}

// GetGlobalMode returns the current global distribution mode
func (e *DistributionEngine) GetGlobalMode() interfaces.DistributionMode {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.globalMode
}

// Evaluate evaluates whether an application's workload should be distributed
func (e *DistributionEngine) Evaluate(ctx context.Context, app *discovery.DiscoveredApplication, compat *discovery.WorkloadCompatibility, estimate *discovery.OffloadBenefitEstimate) (*interfaces.DistributionDecision, error) {
	startTime := time.Now()

	// 1. Get application policy (or global default)
	policy := e.getPolicy(app.ID)

	// 2. Check if workload is supported by any adapter
	if compat == nil {
		// Run compatibility engine if not provided
		if e.compatEngine != nil {
			var err error
			compat, err = e.compatEngine.EvaluateCompatibility(ctx, app)
			if err != nil {
				return nil, err
			}
		} else {
			compat = &discovery.WorkloadCompatibility{
				ApplicationID:     app.ID,
				ApplicationName:   app.Name,
				Outcome:           discovery.OutcomeAdapterUnavailable,
				AssessedAt:        time.Now(),
				Constraints:       []string{"No compatibility engine available"},
				OverallConfidence: 0.0,
			}
		}
	}

	// 3. Run benefit estimator if not provided
	if estimate == nil {
		if e.benefitEst != nil && compat != nil {
			estimate = e.benefitEst.EstimateOffloadBenefits(ctx, app, compat)
		} else {
			estimate = &discovery.OffloadBenefitEstimate{
				ApplicationID:               app.ID,
				ApplicationName:             app.Name,
				WorkloadType:                compat.WorkloadType,
				EstimatedSpeedup:            1.0,
				OverallConfidence:           0.0,
				LocalExecutionTimeSec:       0,
				DistributedExecutionTimeSec: 0,
				EstimatedTimeSavedSec:       0,
				GeneratedAt:                 time.Now(),
				ValidUntil:                  time.Now().Add(time.Hour),
			}
		}
	}

	// 4. Check host resource protection
	resourceCheck := e.checkResources(app, compat, policy)

	// 5. Check network conditions
	networkCheck := e.checkNetwork(app, compat, policy)

	// 6. Evaluate policy rules
	decision := e.evaluatePolicy(app, compat, estimate, policy, resourceCheck, networkCheck)

	// 7. Cache decision
	e.mu.Lock()
	e.decisions[app.ID] = decision
	e.mu.Unlock()

	log.Debug().
		Str("app_id", app.ID).
		Bool("allowed", decision.Allowed).
		Str("mode", string(decision.EffectiveMode)).
		Dur("duration", time.Since(startTime)).
		Msg("Distribution evaluation completed")

	return decision, nil
}

// GetDecision retrieves a cached decision for an application
func (e *DistributionEngine) GetDecision(appID string) (*interfaces.DistributionDecision, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	decision, exists := e.decisions[appID]
	if !exists {
		return nil, ErrPolicyNotFound // Reuse existing error
	}

	return decision, nil
}

// getPolicy retrieves the policy for an application, returns nil if not found
func (e *DistributionEngine) getPolicy(appID string) *DistributionPolicy {
	policy, err := e.policyStore.GetPolicy(appID)
	if err != nil {
		// No policy found, return nil to use global defaults
		return nil
	}
	return policy
}

// checkResources checks if the host has sufficient resources for distribution
func (e *DistributionEngine) checkResources(app *discovery.DiscoveredApplication, compat *discovery.WorkloadCompatibility, policy *DistributionPolicy) interfaces.ResourceCheckResult {
	result := interfaces.ResourceCheckResult{
		Passed:    true,
		Available: interfaces.ResourceAllocation{},
		Required:  interfaces.ResourceAllocation{},
	}

	// Get required resources from policy (or use defaults if no policy)
	if policy != nil {
		result.Required = toInterfacesResourceAllocation(policy.MaxResourceAllocation)
	} else {
		result.Required = toInterfacesResourceAllocation(DefaultDistributionPolicy("").MaxResourceAllocation)
	}

	// Check host protection if available
	if e.hostProtection != nil {
		result.HostProtection = e.hostProtection.GetStatus()
		if result.HostProtection.CPUPressure || result.HostProtection.MemoryPressure || result.HostProtection.GPUPressure {
			result.Passed = false
		}
	}

	// Check if we have compatible workers with sufficient resources
	if compat != nil && compat.ResourceCompatibility.Compatible {
		// We have at least one compatible worker
		result.Passed = result.Passed && true
	} else {
		result.Passed = false
	}

	return result
}

// checkNetwork checks network conditions for distribution
func (e *DistributionEngine) checkNetwork(app *discovery.DiscoveredApplication, compat *discovery.WorkloadCompatibility, policy *DistributionPolicy) interfaces.NetworkCheckResult {
	result := interfaces.NetworkCheckResult{
		Passed:              true,
		EstimatedTransferMB: 0,
		EstimatedLatencyMs:  0,
		TransferCostScore:   0,
	}

	if e.networkMonitor != nil && compat != nil && compat.ResourceCompatibility.Compatible {
		// Estimate data transfer size based on memory requirements
		dataSizeMB := float64(compat.ResourceCompatibility.Required.MemoryBytes) / (1024 * 1024) * 0.1 // 10% of memory as input
		result.EstimatedTransferMB = dataSizeMB

		// Check network health for compatible workers
		if len(compat.ResourceCompatibility.WorkerMatches) > 0 {
			worker := compat.ResourceCompatibility.WorkerMatches[0]
			health := e.networkMonitor.GetHealth(worker.WorkerID)
			if health != nil {
				result.EstimatedLatencyMs = int(health.LatencyMs)
				// Use policy constraints if available, otherwise defaults
				maxLatency := 100
				minBandwidth := 10.0
				if policy != nil {
					maxLatency = policy.NetworkConstraints.MaxLatencyMs
					minBandwidth = policy.NetworkConstraints.MinBandwidthMBps
				}
				if int(health.LatencyMs) > maxLatency {
					result.Passed = false
				}
				if health.BandwidthMBps < minBandwidth {
					result.Passed = false
				}
				result.TransferCostScore = 1.0 / math.Max(health.BandwidthMBps, 1.0)
			}
		}
	}

	return result
}

// evaluatePolicy evaluates the distribution policy rules
func (e *DistributionEngine) evaluatePolicy(
	app *discovery.DiscoveredApplication,
	compat *discovery.WorkloadCompatibility,
	estimate *discovery.OffloadBenefitEstimate,
	policy *DistributionPolicy,
	resourceCheck interfaces.ResourceCheckResult,
	networkCheck interfaces.NetworkCheckResult,
) *interfaces.DistributionDecision {
	decision := &interfaces.DistributionDecision{
		ApplicationID:   app.ID,
		PolicyApplied:   toInterfacesPolicy(policy),
		CompatResult:    compat,
		BenefitEstimate: estimate,
		ResourceCheck:   resourceCheck,
		NetworkCheck:    networkCheck,
		EvaluatedAt:     time.Now(),
		Constraints:     []string{},
	}

	// Start with global mode
	e.mu.RLock()
	effectiveMode := e.globalMode
	e.mu.RUnlock()

	// Policy mode overrides global if policy exists and is enabled
	if policy != nil && policy.Enabled {
		effectiveMode = interfaces.DistributionMode(policy.Mode)
	}

	// Collect constraints from compatibility
	if compat != nil {
		decision.Constraints = append(decision.Constraints, compat.Constraints...)
	}

	// Evaluate conditions
	allowed := true
	var reasons []string

	// Check if policy is enabled (only if policy exists)
	if policy != nil && !policy.Enabled {
		allowed = false
		reasons = append(reasons, "policy disabled")
	}

	// Check compatibility outcome
	if compat != nil {
		switch compat.Outcome {
		case discovery.OutcomeCompatibleAndBeneficial,
			discovery.OutcomeCompatiblePotentiallyBeneficial,
			discovery.OutcomeCompatibleExecutionReady:
			// Good outcomes
		case discovery.OutcomeCompatibleNotBeneficial:
			allowed = false
			reasons = append(reasons, "compatible but not beneficial")
		default:
			allowed = false
			reasons = append(reasons, "incompatible: "+string(compat.Outcome))
			// When incompatible, effective mode should be manual (distribution not possible)
			effectiveMode = interfaces.ModeManual
		}
	}

	decision.EffectiveMode = effectiveMode

	// Check minimum compatibility confidence (only if policy exists)
	if policy != nil && compat != nil && compat.OverallConfidence < policy.MinCompatibilityConfidence {
		allowed = false
		reasons = append(reasons, "compatibility confidence below threshold")
	}

	// Check approved adapters (only if policy exists)
	if policy != nil && compat != nil && len(policy.ApprovedAdapterIDs) > 0 {
		approved := false
		for _, id := range policy.ApprovedAdapterIDs {
			if id == compat.AdapterID {
				approved = true
				break
			}
		}
		if !approved {
			allowed = false
			reasons = append(reasons, "adapter not in approved list")
		}
	}

	// Check allowed workload types (only if policy exists)
	if policy != nil && compat != nil && len(policy.AllowedWorkloadTypes) > 0 {
		allowedType := false
		for _, wt := range policy.AllowedWorkloadTypes {
			if wt == compat.WorkloadType {
				allowedType = true
				break
			}
		}
		if !allowedType {
			allowed = false
			reasons = append(reasons, "workload type not allowed")
		}
	}

	// Check benefit threshold (use policy threshold or default)
	if estimate != nil {
		minBenefitThreshold := 1.2 // default
		if policy != nil {
			minBenefitThreshold = policy.MinBenefitThreshold
		}
		if estimate.EstimatedSpeedup < minBenefitThreshold {
			allowed = false
			reasons = append(reasons, "benefit below threshold")
		}
	}

	// Check resource availability
	if !resourceCheck.Passed {
		allowed = false
		reasons = append(reasons, "insufficient resources")
	}

	// Check network conditions
	if !networkCheck.Passed {
		allowed = false
		reasons = append(reasons, "network conditions not suitable")
	}

	// Check local execution preference (only if policy exists)
	if policy != nil && policy.LocalExecutionPreference && effectiveMode == interfaces.ModeAutomatic {
		allowed = false
		reasons = append(reasons, "local execution preferred")
	}

	// Check requires approval (only if policy exists)
	if policy != nil && policy.RequireApproval && allowed {
		decision.RequiresApproval = true
		reasons = append(reasons, "approval required")
	}

	// Apply global mode restrictions
	switch effectiveMode {
	case interfaces.ModeManual:
		allowed = false
		if len(reasons) == 0 {
			reasons = append(reasons, "global mode is manual")
		}
	case interfaces.ModeHybrid:
		// Hybrid allows automatic but may require approval for certain actions
		// For now, treat as automatic but with approval flag
		if !decision.RequiresApproval && policy != nil && policy.RequireApproval {
			decision.RequiresApproval = true
		}
	case interfaces.ModeAutomatic:
		// Allow if all other checks pass
	}

	decision.Allowed = allowed
	decision.Explanation = buildExplanation(allowed, reasons, effectiveMode, policy)

	return decision
}

// buildExplanation creates a human-readable explanation for the decision
func buildExplanation(allowed bool, reasons []string, mode interfaces.DistributionMode, policy *DistributionPolicy) string {
	if allowed {
		explanation := "Distribution allowed"
		if policy != nil && policy.RequireApproval {
			explanation += " (requires approval)"
		}
		if mode == interfaces.ModeHybrid {
			explanation += " [hybrid mode]"
		}
		return explanation
	}

	if len(reasons) > 0 {
		return "Distribution not allowed: " + joinReasons(reasons)
	}

	return "Distribution not allowed: unknown reason"
}

// toInterfacesResourceAllocation converts local ResourceAllocation to interfaces.ResourceAllocation
func toInterfacesResourceAllocation(local ResourceAllocation) interfaces.ResourceAllocation {
	return interfaces.ResourceAllocation{
		CPUPercent:         local.CPUPercent,
		MemoryMB:           local.MemoryMB,
		DiskMB:             local.DiskMB,
		GPUCount:           local.GPUCount,
		MaxConcurrentTasks: local.MaxConcurrentTasks,
	}
}

// toInterfacesPolicy converts local DistributionPolicy to interfaces.DistributionPolicy
func toInterfacesPolicy(local *DistributionPolicy) *interfaces.DistributionPolicy {
	if local == nil {
		return nil
	}
	return &interfaces.DistributionPolicy{
		ApplicationID:              local.ApplicationID,
		Mode:                       interfaces.DistributionMode(local.Mode),
		Enabled:                    local.Enabled,
		RequireApproval:            local.RequireApproval,
		AllowedWorkloadTypes:       local.AllowedWorkloadTypes,
		ApprovedAdapterIDs:         local.ApprovedAdapterIDs,
		MinCompatibilityConfidence: local.MinCompatibilityConfidence,
		MinBenefitThreshold:        local.MinBenefitThreshold,
		MaxResourceAllocation:      toInterfacesResourceAllocation(local.MaxResourceAllocation),
		NetworkConstraints: interfaces.NetworkConstraints{
			MaxLatencyMs:      local.NetworkConstraints.MaxLatencyMs,
			MinBandwidthMBps:  local.NetworkConstraints.MinBandwidthMBps,
			AllowedWorkerIDs:  local.NetworkConstraints.AllowedWorkerIDs,
			ExcludedWorkerIDs: local.NetworkConstraints.ExcludedWorkerIDs,
		},
		LocalExecutionPreference: local.LocalExecutionPreference,
		Priority:                 local.Priority,
		CreatedAt:                local.CreatedAt,
		UpdatedAt:                local.UpdatedAt,
	}
}

func joinReasons(reasons []string) string {
	if len(reasons) == 0 {
		return ""
	}
	if len(reasons) == 1 {
		return reasons[0]
	}
	result := reasons[0]
	for i := 1; i < len(reasons); i++ {
		result += "; " + reasons[i]
	}
	return result
}

