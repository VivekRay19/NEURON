package worker

import (
	"time"

	"github.com/nexus/internal/compute"
)

// Config holds the worker configuration.
type Config struct {
	WorkerID              string
	CoordinatorAddr       string
	AuthToken             string
	MaxConcurrentTasks    int
	HeartbeatInterval     time.Duration
	ReconnectInitialDelay time.Duration
	ReconnectMaxDelay     time.Duration
	ReconnectMultiplier   float64
	SupportedTaskTypes    []string
	Registry              *compute.Registry
}
