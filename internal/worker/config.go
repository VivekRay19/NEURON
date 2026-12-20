package worker

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"time"

	"github.com/VivekRay19/NEURON/internal/compute"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// RuntimeCapabilityConfig holds configuration for a runtime capability.
type RuntimeCapabilityConfig struct {
	RuntimeID             string
	Language              string
	RuntimeVersion        string
	ProtocolVersion       string
	SupportedTaskTypes    []string
	ExecutionCapabilities []ExecutionCapabilityConfig
	SupportedOS           []string
	SupportedArch         []string
	MaxConcurrentTasks    int
	CheckpointFeatures    CheckpointFeaturesConfig
	Available             bool
	Metadata              map[string]string
}

type ExecutionCapabilityConfig struct {
	CapabilityID string
	Description  string
}

type CheckpointFeaturesConfig struct {
	SupportsCheckpoint bool
	MaxCheckpointBytes int64
	CheckpointFormats  []string
}

// Config holds the worker configuration.
type Config struct {
	WorkerID              string
	CoordinatorAddr       string
	AuthToken             string // Shared cluster token for initial registration
	Credential            string // Per-worker credential (obtained after registration)
	MaxConcurrentTasks    int
	HeartbeatInterval     time.Duration
	ReconnectInitialDelay time.Duration
	ReconnectMaxDelay     time.Duration
	ReconnectMultiplier   float64
	SupportedTaskTypes    []string
	Registry              *compute.Registry
	// Runtime capabilities (M19+)
	RuntimeCapabilities []RuntimeCapabilityConfig

	// Asset service configuration (M19+)
	AssetServiceURL string // HTTP(S) URL for asset service (e.g., "http://192.168.1.100:8080")

	// TLS configuration (M13)
	TLSConfig          *tls.Config
	TLSCertFile        string
	TLSKeyFile         string
	TLSCAFile          string
	InsecureSkipVerify bool // DEV ONLY: skip certificate verification
}

// LoadTLSConfig loads TLS configuration from files.
func (c *Config) LoadTLSConfig() error {
	if c.TLSCertFile == "" || c.TLSKeyFile == "" {
		return nil // No TLS config
	}

	cert, err := tls.LoadX509KeyPair(c.TLSCertFile, c.TLSKeyFile)
	if err != nil {
		return fmt.Errorf("load worker cert/key: %w", err)
	}

	var rootCAs *x509.CertPool
	if c.TLSCAFile != "" {
		caCert, err := os.ReadFile(c.TLSCAFile)
		if err != nil {
			return fmt.Errorf("read CA file: %w", err)
		}
		rootCAs = x509.NewCertPool()
		if !rootCAs.AppendCertsFromPEM(caCert) {
			return fmt.Errorf("parse CA cert")
		}
	}

	c.TLSConfig = &tls.Config{
		Certificates:       []tls.Certificate{cert},
		RootCAs:            rootCAs,
		InsecureSkipVerify: c.InsecureSkipVerify,
		MinVersion:         tls.VersionTLS12,
	}

	return nil
}

// GetDialOptions returns gRPC dial options based on TLS config.
func (c *Config) GetDialOptions() []grpc.DialOption {
	opts := []grpc.DialOption{
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(32 * 1024 * 1024)),
	}

	if c.TLSConfig != nil {
		creds := credentials.NewTLS(c.TLSConfig)
		opts = append(opts, grpc.WithTransportCredentials(creds))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	return opts
}

