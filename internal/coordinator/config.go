package coordinator

import (
	"time"
)

// SchedulingPolicy determines how tasks are selected for workers.
type SchedulingPolicy string

const (
	// SchedulingPolicyPriorityFIFO uses priority-aware FIFO (legacy behavior).
	SchedulingPolicyPriorityFIFO SchedulingPolicy = "priority_fifo"
	// SchedulingPolicyFairShare uses weighted fair-share scheduling.
	SchedulingPolicyFairShare SchedulingPolicy = "fair_share"
)

// Config holds the coordinator configuration.
type Config struct {
	AuthToken              string
	HeartbeatInterval      time.Duration
	LeaseDuration          time.Duration
	MaxRetries             int
	WorkerSuspectThreshold time.Duration
	WorkerOfflineThreshold time.Duration

	// Scheduling configuration
	SchedulingPolicy      SchedulingPolicy
	PriorityAgingInterval time.Duration // How often to age waiting jobs
	DefaultShareWeight    int           // Default fair-share weight (1-10)
	MaxShareWeight        int           // Maximum fair-share weight
	MaxWorkerCPUUtil      float64       // Maximum CPU utilization preference (0-100)
	MaxWorkerMemoryUtil   float64       // Maximum memory utilization preference (0-100)
	WorkerHeartbeatStale  time.Duration // Threshold for stale heartbeat
	EnableResourceScoring bool          // Enable resource-aware worker scoring
}
