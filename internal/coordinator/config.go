package coordinator

import (
	"time"

	"github.com/VivekRay19/NEURON/internal/security"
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

	// Data directory for assets, databases, etc.
	DataDir string

	// HTTP/API listener configuration (M19+)
	HTTPListenAddr    string // Address for HTTP/API server (e.g., "0.0.0.0:8080")
	AdvertisedAssetURL string // Publicly reachable asset service URL (e.g., "http://192.168.1.100:8080")

	// Scheduling configuration
	SchedulingPolicy      SchedulingPolicy
	PriorityAgingInterval time.Duration // How often to age waiting jobs
	DefaultShareWeight    int           // Default fair-share weight (1-10)
	MaxShareWeight        int           // Maximum fair-share weight
	MaxWorkerCPUUtil      float64       // Maximum CPU utilization preference (0-100)
	MaxWorkerMemoryUtil   float64       // Maximum memory utilization preference (0-100)
	WorkerHeartbeatStale  time.Duration // Threshold for stale heartbeat
	EnableResourceScoring bool          // Enable resource-aware worker scoring

	// Security configuration (M13)
	TLS             *security.TLSConfig
	EnrollmentTTL   time.Duration // Enrollment pairing code TTL
	AuditLogPath    string        // Path to audit log file
	SessionTTL      time.Duration // Dashboard session TTL
	SecureCookies   bool          // Use secure cookies (requires HTTPS)
	RequireMTLS     bool          // Require mutual TLS for workers
	InsecureDevMode bool          // Allow plaintext on non-loopback (DEV ONLY)

	// Recovery event retention (M23)
	RecoveryEventRetention time.Duration // How long to keep recovery events before cleanup
}

// DefaultConfig returns a configuration with secure defaults.
func DefaultConfig() Config {
	return Config{
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		DataDir:                "./data",
		HTTPListenAddr:         "0.0.0.0:8080",
		AdvertisedAssetURL:     "",
		SchedulingPolicy:       SchedulingPolicyPriorityFIFO,
		PriorityAgingInterval:  30 * time.Second,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		MaxWorkerCPUUtil:       90.0,
		MaxWorkerMemoryUtil:    90.0,
		WorkerHeartbeatStale:   30 * time.Second,
		EnableResourceScoring:  false,
		EnrollmentTTL:          10 * time.Minute,
		SessionTTL:             24 * time.Hour,
		SecureCookies:          false, // Set to true when HTTPS is configured
		RequireMTLS:            true,
		InsecureDevMode:        false,
		RecoveryEventRetention: 30 * 24 * time.Hour, // 30 days
	}
}

