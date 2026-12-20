package desktop

import (
	"fmt"
	"sort"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/distribution"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/rs/zerolog/log"
)

// GetDistributionMode returns the current global distribution mode.
func (s *Service) GetDistributionMode() string {
	if s.distributionEngine == nil {
		return ModeManualDTO
	}
	return tostring(s.distributionEngine.GetGlobalMode())
}

// SetDistributionMode updates the global mode and persists it.
func (s *Service) SetDistributionMode(mode string) error {
	parsed, err := parseDistributionMode(mode)
	if err != nil {
		return err
	}
	if s.distributionEngine == nil {
		return fmt.Errorf("distribution engine is not initialized")
	}

	s.distributionEngine.SetGlobalMode(parsed)
	if err := s.updateRuntimeSettings(func(settings *distribution.RuntimeSettings) {
		settings.GlobalMode = parsed
	}); err != nil {
		return err
	}

	s.coord.RecordActivity("distribution", "info",
		fmt.Sprintf("Global distribution mode changed to %s", parsed))
	return nil
}

// GetDistributionPolicies returns all persisted per-application policies.
func (s *Service) GetDistributionPolicies() []DistributionPolicyDTO {
	if s.distributionStore == nil {
		return []DistributionPolicyDTO{}
	}
	policies, err := s.distributionStore.ListPolicies()
	if err != nil {
		log.Warn().Err(err).Msg("Failed to list distribution policies")
		return []DistributionPolicyDTO{}
	}
	result := make([]DistributionPolicyDTO, 0, len(policies))
	for _, policy := range policies {
		result = append(result, toDistributionPolicyDTO(policy))
	}
	return result
}

// UpdateDistributionPolicy creates or updates one application policy.
func (s *Service) UpdateDistributionPolicy(dto DistributionPolicyDTO) error {
	if dto.ApplicationID == "" {
		return fmt.Errorf("application_id is required")
	}
	if s.distributionStore == nil {
		return fmt.Errorf("distribution policy store is not initialized")
	}
	mode, err := parseDistributionMode(dto.Mode)
	if err != nil {
		return err
	}

	policy := &distribution.DistributionPolicy{
		ApplicationID:              dto.ApplicationID,
		Mode:                       distribution.DistributionMode(mode),
		Enabled:                    dto.Enabled,
		RequireApproval:            dto.RequireApproval,
		AllowedWorkloadTypes:       dto.AllowedWorkloadTypes,
		ApprovedAdapterIDs:         dto.ApprovedAdapterIDs,
		MinCompatibilityConfidence: dto.MinCompatibilityConfidence,
		MinBenefitThreshold:        dto.MinBenefitThreshold,
		MaxResourceAllocation: distribution.ResourceAllocation{
			CPUPercent:         dto.MaxResourceAllocation.CPUPercent,
			MemoryMB:           dto.MaxResourceAllocation.MemoryMB,
			DiskMB:             dto.MaxResourceAllocation.DiskMB,
			GPUCount:           dto.MaxResourceAllocation.GPUCount,
			MaxConcurrentTasks: dto.MaxResourceAllocation.MaxConcurrentTasks,
		},
		NetworkConstraints: distribution.NetworkConstraints{
			MaxLatencyMs:      dto.NetworkConstraints.MaxLatencyMs,
			MinBandwidthMBps:  dto.NetworkConstraints.MinBandwidthMBps,
			AllowedWorkerIDs:  dto.NetworkConstraints.AllowedWorkerIDs,
			ExcludedWorkerIDs: dto.NetworkConstraints.ExcludedWorkerIDs,
		},
		LocalExecutionPreference: dto.LocalExecutionPreference,
		Priority:                 dto.Priority,
	}

	// Preserve the original creation time when updating an existing policy.
	if existing, err := s.distributionStore.GetPolicy(dto.ApplicationID); err == nil && existing != nil {
		policy.CreatedAt = existing.CreatedAt
	} else {
		policy.CreatedAt = time.Now()
	}

	if err := s.distributionStore.SavePolicy(policy); err != nil {
		return err
	}
	s.coord.RecordActivity("distribution", "info",
		fmt.Sprintf("Updated distribution policy for %s", dto.ApplicationID))
	return nil
}

// DeleteDistributionPolicy removes one application policy.
func (s *Service) DeleteDistributionPolicy(appID string) error {
	if s.distributionStore == nil {
		return fmt.Errorf("distribution policy store is not initialized")
	}
	if err := s.distributionStore.DeletePolicy(appID); err != nil {
		return err
	}
	s.coord.RecordActivity("distribution", "info",
		fmt.Sprintf("Deleted distribution policy for %s", appID))
	return nil
}

// EvaluateDistributionPolicy evaluates the policy for one discovered
// application. The concrete compatibility and benefit payloads are attached by
// the App wrapper, which owns the M17 DTO converters.
func (s *Service) EvaluateDistributionPolicy(appID string) (*DistributionDecisionDTO, error) {
	decision, err := s.evaluateDistributionDecision(appID)
	if err != nil {
		return nil, err
	}
	return toDistributionDecisionDTO(decision), nil
}

func (s *Service) evaluateDistributionDecision(appID string) (*interfaces.DistributionDecision, error) {
	if s.distributionEngine == nil {
		return nil, fmt.Errorf("distribution engine is not initialized")
	}
	app, err := s.findDiscoveredApplication(appID)
	if err != nil {
		return nil, err
	}

	decision, err := s.distributionEngine.Evaluate(s.ctx, app, nil, nil)
	if err != nil {
		return nil, err
	}
	s.recordDistributionDecision(decision)
	return decision, nil
}

func (s *Service) findDiscoveredApplication(appID string) (*discovery.DiscoveredApplication, error) {
	if s.appDiscoverySvc == nil {
		return nil, fmt.Errorf("application discovery is not available")
	}

	apps := s.appDiscoverySvc.GetApplicationsWithAssessments()
	var executablePath string
	for _, app := range apps {
		if getString(app, "id") == appID || getString(app, "executable_path") == appID {
			executablePath = getString(app, "executable_path")
			break
		}
	}
	if executablePath == "" {
		return nil, fmt.Errorf("application %s not found", appID)
	}

	procDisc := s.appDiscoverySvc.GetProcessDiscovery()
	if procDisc == nil {
		return nil, fmt.Errorf("process discovery is not available")
	}
	app, ok := procDisc.GetApplication(executablePath)
	if !ok {
		return nil, fmt.Errorf("application %s is no longer running", appID)
	}
	return app, nil
}

func (s *Service) recordDistributionDecision(decision *interfaces.DistributionDecision) {
	if decision == nil {
		return
	}
	state := distributionDecisionState{
		Allowed:          decision.Allowed,
		RequiresApproval: decision.RequiresApproval,
		Explanation:      decision.Explanation,
	}

	changed := false
	s.decisionMu.Lock()
	if previous, ok := s.lastDecisions[decision.ApplicationID]; !ok ||
		previous.Allowed != state.Allowed ||
		previous.RequiresApproval != state.RequiresApproval ||
		previous.Explanation != state.Explanation {
		s.lastDecisions[decision.ApplicationID] = state
		changed = true
	}
	s.decisionMu.Unlock()

	if !changed {
		return
	}
	severity := "info"
	if decision.RequiresApproval {
		severity = "warning"
	}
	s.coord.RecordActivity("distribution", severity,
		fmt.Sprintf("%s: %s", decision.ApplicationID, decision.Explanation))
}

// GetHostResourceProtection combines host-protection settings with live status.
func (s *Service) GetHostResourceProtection() *HostResourceProtectionDTO {
	if s.hostProtection == nil {
		return nil
	}
	config := s.hostProtection.GetConfig()
	status := s.hostProtection.GetStatus()
	metrics := s.hostProtection.GetMetrics()
	systemInfo := s.hostProtection.GetSystemInfo()

	return &HostResourceProtectionDTO{
		ReservedCPUPercent:         config.ReservedCPUPercent,
		ReservedMemoryMB:           config.ReservedMemoryMB,
		ReservedGPUMB:              config.ReservedGPUMB,
		MaxBackgroundCPUPercent:    config.MaxBackgroundCPUPercent,
		MaxBackgroundMemoryPercent: config.MaxBackgroundMemoryPercent,
		CurrentStatus: HostProtectionStatusDTO{
			CPUPressure:    status.CPUPressure,
			MemoryPressure: status.MemoryPressure,
			GPUPressure:    status.GPUPressure,
			ForegroundApp:  status.ForegroundApp,
			ThrottleLevel:  status.ThrottleLevel,
		},
		CurrentCPUPercent:    metrics.CPUPercent,
		CurrentMemoryPercent: metrics.MemoryPercent,
		CurrentGPUPercent:    metrics.GPUPercent,
		TotalMemoryMB:        systemInfo.TotalMemoryMB,
		NumCPU:               systemInfo.NumCPU,
	}
}

// UpdateHostResourceProtection applies and persists host-protection settings.
func (s *Service) UpdateHostResourceProtection(settings HostResourceProtectionDTO) error {
	if s.hostProtection == nil {
		return fmt.Errorf("host protection is not initialized")
	}
	config := s.hostProtection.GetConfig()
	config.ReservedCPUPercent = settings.ReservedCPUPercent
	config.ReservedMemoryMB = settings.ReservedMemoryMB
	config.ReservedGPUMB = settings.ReservedGPUMB
	if settings.MaxBackgroundCPUPercent > 0 {
		config.MaxBackgroundCPUPercent = settings.MaxBackgroundCPUPercent
	}
	if settings.MaxBackgroundMemoryPercent > 0 {
		config.MaxBackgroundMemoryPercent = settings.MaxBackgroundMemoryPercent
	}
	s.hostProtection.UpdateConfig(config)

	return s.updateRuntimeSettings(func(runtimeSettings *distribution.RuntimeSettings) {
		runtimeSettings.HostProtection = s.hostProtection.GetConfig()
	})
}

// GetNetworkHealth returns connectivity information for online workers and any
// worker with recorded measurements.
func (s *Service) GetNetworkHealth() []NetworkHealthDTO {
	if s.networkMonitor == nil {
		return []NetworkHealthDTO{}
	}

	healthByWorker := s.networkMonitor.GetAllHealth()
	workers := s.coord.GetWorkers()
	seen := make(map[string]bool, len(workers))
	result := make([]NetworkHealthDTO, 0, len(workers)+len(healthByWorker))

	appendHealth := func(workerID string) {
		if workerID == "" || seen[workerID] {
			return
		}
		seen[workerID] = true
		health := healthByWorker[workerID]
		if health == nil {
			result = append(result, NetworkHealthDTO{
				WorkerID: workerID,
				Measured: false,
				IsStale:  true,
			})
			return
		}
		result = append(result, NetworkHealthDTO{
			WorkerID:         health.WorkerID,
			LatencyMs:        health.LatencyMs,
			BandwidthMBps:    health.BandwidthMBps,
			PacketLossPct:    health.PacketLossPct,
			LastMeasurement:  health.LastMeasurement.Format(time.RFC3339),
			MeasurementCount: health.MeasurementCount,
			IsStale:          health.IsStale,
			Measured:         true,
		})
	}

	for _, worker := range workers {
		appendHealth(getString(worker, "worker_id"))
	}
	measuredIDs := make([]string, 0, len(healthByWorker))
	for workerID := range healthByWorker {
		measuredIDs = append(measuredIDs, workerID)
	}
	sort.Strings(measuredIDs)
	for _, workerID := range measuredIDs {
		appendHealth(workerID)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].WorkerID < result[j].WorkerID
	})
	return result
}

// GetRebalanceStatus returns the currently pending rebalance plan, if any.
func (s *Service) GetRebalanceStatus() *RebalancerPlanDTO {
	return s.GetRebalancePlan()
}

// GetRebalancePlan returns the currently pending rebalance plan, if any.
func (s *Service) GetRebalancePlan() *RebalancerPlanDTO {
	if s.rebalancer == nil {
		return nil
	}
	plan := s.rebalancer.GetPendingPlan()
	if plan == nil {
		return nil
	}
	return toRebalancerPlanDTO(plan)
}

// EvaluateRebalance runs one synchronous rebalance evaluation.
func (s *Service) EvaluateRebalance() (*RebalancerPlanDTO, error) {
	if s.rebalancer == nil {
		return nil, fmt.Errorf("rebalancer is not initialized")
	}
	plan, err := s.rebalancer.Evaluate(s.ctx)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, nil
	}
	return toRebalancerPlanDTO(plan), nil
}

// ApproveRebalancePlan executes the pending plan.
func (s *Service) ApproveRebalancePlan(planID string) error {
	if s.rebalancer == nil {
		return fmt.Errorf("rebalancer is not initialized")
	}
	return s.rebalancer.ApprovePendingPlan(s.ctx, planID)
}

// CancelRebalancePlan discards the pending plan.
func (s *Service) CancelRebalancePlan(planID string) error {
	if s.rebalancer == nil {
		return fmt.Errorf("rebalancer is not initialized")
	}
	if !s.rebalancer.CancelPendingPlan(planID) {
		return fmt.Errorf("no matching rebalance plan is pending")
	}
	return nil
}

// GetDistributionActivity returns distribution and rebalance activity events.
func (s *Service) GetDistributionActivity() []DistributionActivityDTO {
	events := s.coord.GetActivity(200)
	result := make([]DistributionActivityDTO, 0, len(events))
	for _, event := range events {
		if event.Type != "distribution" && event.Type != "rebalance" {
			continue
		}
		result = append(result, DistributionActivityDTO{
			Timestamp: event.Timestamp,
			Kind:      event.Type,
			Severity:  event.Severity,
			Message:   event.Message,
		})
	}
	return result
}

func (s *Service) updateRuntimeSettings(mutate func(*distribution.RuntimeSettings)) error {
	if s.distributionSettings == nil || s.runtimeSettings == nil {
		return fmt.Errorf("distribution settings are not initialized")
	}

	s.runtimeMu.Lock()
	settings := *s.runtimeSettings
	mutate(&settings)
	settings.Sanitize()
	s.runtimeSettings = &settings
	s.runtimeMu.Unlock()

	return s.distributionSettings.Save(&settings)
}

func parseDistributionMode(mode string) (interfaces.DistributionMode, error) {
	switch mode {
	case ModeManualDTO, "":
		return interfaces.ModeManual, nil
	case ModeAutomaticDTO:
		return interfaces.ModeAutomatic, nil
	case ModeHybridDTO:
		return interfaces.ModeHybrid, nil
	default:
		return "", fmt.Errorf("invalid distribution mode %q", mode)
	}
}

func tostring(mode interfaces.DistributionMode) string {
	switch mode {
	case interfaces.ModeAutomatic:
		return ModeAutomaticDTO
	case interfaces.ModeHybrid:
		return ModeHybridDTO
	default:
		return ModeManualDTO
	}
}

func toDistributionPolicyDTO(policy *distribution.DistributionPolicy) DistributionPolicyDTO {
	if policy == nil {
		return DistributionPolicyDTO{}
	}
	return DistributionPolicyDTO{
		ApplicationID:              policy.ApplicationID,
		Mode:                       string(policy.Mode),
		Enabled:                    policy.Enabled,
		RequireApproval:            policy.RequireApproval,
		AllowedWorkloadTypes:       policy.AllowedWorkloadTypes,
		ApprovedAdapterIDs:         policy.ApprovedAdapterIDs,
		MinCompatibilityConfidence: policy.MinCompatibilityConfidence,
		MinBenefitThreshold:        policy.MinBenefitThreshold,
		MaxResourceAllocation: ResourceAllocationDTO{
			CPUPercent:         policy.MaxResourceAllocation.CPUPercent,
			MemoryMB:           policy.MaxResourceAllocation.MemoryMB,
			DiskMB:             policy.MaxResourceAllocation.DiskMB,
			GPUCount:           policy.MaxResourceAllocation.GPUCount,
			MaxConcurrentTasks: policy.MaxResourceAllocation.MaxConcurrentTasks,
		},
		NetworkConstraints: NetworkConstraintsDTO{
			MaxLatencyMs:      policy.NetworkConstraints.MaxLatencyMs,
			MinBandwidthMBps:  policy.NetworkConstraints.MinBandwidthMBps,
			AllowedWorkerIDs:  policy.NetworkConstraints.AllowedWorkerIDs,
			ExcludedWorkerIDs: policy.NetworkConstraints.ExcludedWorkerIDs,
		},
		LocalExecutionPreference: policy.LocalExecutionPreference,
		Priority:                 policy.Priority,
		CreatedAt:                formatTime(policy.CreatedAt),
		UpdatedAt:                formatTime(policy.UpdatedAt),
	}
}

func toDistributionPolicyDTOFromInterfaces(policy *interfaces.DistributionPolicy) *DistributionPolicyDTO {
	if policy == nil {
		return nil
	}
	dto := toDistributionPolicyDTO(&distribution.DistributionPolicy{
		ApplicationID:              policy.ApplicationID,
		Mode:                       distribution.DistributionMode(policy.Mode),
		Enabled:                    policy.Enabled,
		RequireApproval:            policy.RequireApproval,
		AllowedWorkloadTypes:       policy.AllowedWorkloadTypes,
		ApprovedAdapterIDs:         policy.ApprovedAdapterIDs,
		MinCompatibilityConfidence: policy.MinCompatibilityConfidence,
		MinBenefitThreshold:        policy.MinBenefitThreshold,
		MaxResourceAllocation: distribution.ResourceAllocation{
			CPUPercent:         policy.MaxResourceAllocation.CPUPercent,
			MemoryMB:           policy.MaxResourceAllocation.MemoryMB,
			DiskMB:             policy.MaxResourceAllocation.DiskMB,
			GPUCount:           policy.MaxResourceAllocation.GPUCount,
			MaxConcurrentTasks: policy.MaxResourceAllocation.MaxConcurrentTasks,
		},
		NetworkConstraints: distribution.NetworkConstraints{
			MaxLatencyMs:      policy.NetworkConstraints.MaxLatencyMs,
			MinBandwidthMBps:  policy.NetworkConstraints.MinBandwidthMBps,
			AllowedWorkerIDs:  policy.NetworkConstraints.AllowedWorkerIDs,
			ExcludedWorkerIDs: policy.NetworkConstraints.ExcludedWorkerIDs,
		},
		LocalExecutionPreference: policy.LocalExecutionPreference,
		Priority:                 policy.Priority,
		CreatedAt:                policy.CreatedAt,
		UpdatedAt:                policy.UpdatedAt,
	})
	return &dto
}

func toDistributionDecisionDTO(decision *interfaces.DistributionDecision) *DistributionDecisionDTO {
	if decision == nil {
		return nil
	}
	return &DistributionDecisionDTO{
		ApplicationID:    decision.ApplicationID,
		Allowed:          decision.Allowed,
		EffectiveMode:    tostring(decision.EffectiveMode),
		PolicyApplied:    toDistributionPolicyDTOFromInterfaces(decision.PolicyApplied),
		ResourceCheck:    toResourceCheckResultDTO(decision.ResourceCheck),
		NetworkCheck:     toNetworkCheckResultDTO(decision.NetworkCheck),
		RequiresApproval: decision.RequiresApproval,
		Explanation:      decision.Explanation,
		Constraints:      decision.Constraints,
		EvaluatedAt:      formatTime(decision.EvaluatedAt),
	}
}

func toResourceCheckResultDTO(check interfaces.ResourceCheckResult) ResourceCheckResultDTO {
	return ResourceCheckResultDTO{
		Passed: check.Passed,
		Available: ResourceAllocationDTO{
			CPUPercent:         check.Available.CPUPercent,
			MemoryMB:           check.Available.MemoryMB,
			DiskMB:             check.Available.DiskMB,
			GPUCount:           check.Available.GPUCount,
			MaxConcurrentTasks: check.Available.MaxConcurrentTasks,
		},
		Required: ResourceAllocationDTO{
			CPUPercent:         check.Required.CPUPercent,
			MemoryMB:           check.Required.MemoryMB,
			DiskMB:             check.Required.DiskMB,
			GPUCount:           check.Required.GPUCount,
			MaxConcurrentTasks: check.Required.MaxConcurrentTasks,
		},
		HostProtection: HostProtectionStatusDTO{
			CPUPressure:    check.HostProtection.CPUPressure,
			MemoryPressure: check.HostProtection.MemoryPressure,
			GPUPressure:    check.HostProtection.GPUPressure,
			ForegroundApp:  check.HostProtection.ForegroundApp,
			ThrottleLevel:  check.HostProtection.ThrottleLevel,
		},
	}
}

func toNetworkCheckResultDTO(check interfaces.NetworkCheckResult) NetworkCheckResultDTO {
	return NetworkCheckResultDTO{
		Passed:              check.Passed,
		EstimatedTransferMB: check.EstimatedTransferMB,
		EstimatedLatencyMs:  check.EstimatedLatencyMs,
		TransferCostScore:   check.TransferCostScore,
	}
}

func toRebalancerPlanDTO(plan *coordinator.RebalancePlan) *RebalancerPlanDTO {
	if plan == nil {
		return nil
	}
	moves := make([]RebalanceMoveDTO, 0, len(plan.Moves))
	for _, move := range plan.Moves {
		moves = append(moves, RebalanceMoveDTO{
			TaskID:             move.TaskID,
			SourceWorkerID:     move.SourceWorkerID,
			DestWorkerID:       move.DestWorkerID,
			Reason:             move.Reason,
			EstimatedBenefit:   move.EstimatedBenefit,
			RequiresCheckpoint: move.RequiresCheckpoint,
		})
	}
	checks := make([]RebalanceSafetyCheckDTO, 0, len(plan.SafetyChecks))
	for _, check := range plan.SafetyChecks {
		checks = append(checks, RebalanceSafetyCheckDTO{
			Name:        check.Name,
			Passed:      check.Passed,
			Description: check.Description,
		})
	}
	return &RebalancerPlanDTO{
		ID:               plan.ID,
		Trigger:          string(plan.Trigger),
		Moves:            moves,
		EstimatedBenefit: plan.EstimatedBenefit,
		RequiresApproval: plan.RequiresApproval,
		SafetyChecks:     checks,
		ResourceDelta: RebalanceResourceDeltaDTO{
			CPUCoresDelta:    plan.ResourceDelta.CPUCoresDelta,
			MemoryBytesDelta: plan.ResourceDelta.MemoryBytesDelta,
			SlotsDelta:       plan.ResourceDelta.SlotsDelta,
			NetworkCostDelta: plan.ResourceDelta.NetworkCostDelta,
		},
		NetworkImpact: RebalanceNetworkImpactDTO{
			EstimatedTransferTimeSec: plan.NetworkImpact.EstimatedTransferTimeSec,
			EstimatedTransferSizeMB:  plan.NetworkImpact.EstimatedTransferSizeMB,
			NetworkCostScore:         plan.NetworkImpact.NetworkCostScore,
		},
		CreatedAt: formatTime(plan.CreatedAt),
	}
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

