package desktop

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/rs/zerolog/log"
)

// DistributionConfig holds M18 distribution and rebalancing defaults.
type DistributionConfig struct {
	GlobalMode                    string  `json:"global_mode"`
	ReservedCPUPercent            int     `json:"reserved_cpu_percent"`
	ReservedMemoryMB              int64   `json:"reserved_memory_mb"`
	ReservedGPUMB                 int64   `json:"reserved_gpu_mb"`
	MaxBackgroundCPUPercent       float64 `json:"max_background_cpu_percent"`
	MaxBackgroundMemoryPercent    float64 `json:"max_background_memory_percent"`
	RebalanceCooldownSec          int     `json:"rebalance_cooldown_sec"`
	MinRebalanceImprovement       float64 `json:"min_rebalance_improvement"`
	NetworkMeasurementIntervalSec int     `json:"network_measurement_interval_sec"`
	RebalanceIntervalSec          int     `json:"rebalance_interval_sec"`
}

// Config holds the desktop application configuration
type Config struct {
	// Database
	DatabasePath string `json:"database_path"`

	// Authentication
	AuthToken string `json:"auth_token"`

	// Coordinator settings
	HeartbeatInterval      time.Duration `json:"heartbeat_interval"`
	LeaseDuration          time.Duration `json:"lease_duration"`
	MaxRetries             int           `json:"max_retries"`
	WorkerSuspectThreshold time.Duration `json:"worker_suspect_threshold"`
	WorkerOfflineThreshold time.Duration `json:"worker_offline_threshold"`

	// Coordinator HTTP/API settings (M19+)
	CoordinatorHTTPAddr string `json:"coordinator_http_addr"` // HTTP listen address (e.g., "0.0.0.0:8080")
	AssetServiceURL     string `json:"asset_service_url"`     // Public asset service URL (e.g., "http://192.168.1.100:8080")

	// TLS configuration
	TLS             *security.TLSConfig `json:"tls"`
	AuditLogPath    string              `json:"audit_log_path"`
	RequireMTLS     bool                `json:"require_mtls"`
	InsecureDevMode bool                `json:"insecure_dev_mode"`

	// Desktop settings
	Theme          string `json:"theme"`           // "light", "dark", "system"
	StartMinimized bool   `json:"start_minimized"` // Start minimized to tray
	AutoStart      bool   `json:"auto_start"`      // Launch at login
	CloseToTray    bool   `json:"close_to_tray"`   // Close window to tray
	Notifications  bool   `json:"notifications"`   // Enable native notifications
	CheckUpdates   bool   `json:"check_updates"`   // Check for updates
	UpdateChannel  string `json:"update_channel"`  // "stable", "beta", "nightly"

	// Host worker settings
	HostWorkerEnabled    bool   `json:"host_worker_enabled"`
	HostWorkerSlots      int    `json:"host_worker_slots"`
	HostWorkerTaskTypes  string `json:"host_worker_task_types"`
	HostWorkerCPUPercent int    `json:"host_worker_cpu_percent"` // Max CPU % for host worker

	// Data directory
	DataDir string `json:"data_dir"`

	// M18 distribution defaults
	Distribution DistributionConfig `json:"distribution"`
}

// LoadConfig loads the desktop configuration from file or returns defaults
func LoadConfig() (*Config, error) {
	config := &Config{
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		RequireMTLS:            true,
		InsecureDevMode:        false,
		Theme:                  "system",
		StartMinimized:         false,
		AutoStart:              false,
		CloseToTray:            true,
		Notifications:          true,
		CheckUpdates:           true,
		UpdateChannel:          "stable",
		HostWorkerEnabled:      true,
		HostWorkerSlots:        2,
		HostWorkerTaskTypes:    "monte_carlo_pi,mandelbrot,batch-text-analysis-task",
		HostWorkerCPUPercent:   50,
		CoordinatorHTTPAddr:    "0.0.0.0:8080",
		AssetServiceURL:        "",
		Distribution: DistributionConfig{
			GlobalMode:                    "manual",
			ReservedCPUPercent:            30,
			ReservedMemoryMB:              2048,
			ReservedGPUMB:                 1024,
			MaxBackgroundCPUPercent:       50,
			MaxBackgroundMemoryPercent:    60,
			RebalanceCooldownSec:          30,
			MinRebalanceImprovement:       0.1,
			NetworkMeasurementIntervalSec: 30,
			RebalanceIntervalSec:          30,
		},
	}

	// Try to load from config file
	configPath := GetConfigPath()
	if data, err := os.ReadFile(configPath); err == nil {
		if err := json.Unmarshal(data, config); err != nil {
			log.Warn().Err(err).Str("path", configPath).Msg("Failed to parse config file, using defaults")
		} else {
			log.Info().Str("path", configPath).Msg("Configuration loaded from file")
		}
	}

	// Override from environment variables
	if token := os.Getenv("NEURON_AUTH_TOKEN"); token != "" {
		config.AuthToken = token
	} else if token := os.Getenv("NEXUS_AUTH_TOKEN"); token != "" {
		config.AuthToken = token
	}
	if dbPath := os.Getenv("NEURON_DATABASE_PATH"); dbPath != "" {
		config.DatabasePath = dbPath
	} else if dbPath := os.Getenv("NEXUS_DATABASE_PATH"); dbPath != "" {
		config.DatabasePath = dbPath
	}
	if dataDir := os.Getenv("NEURON_DATA_DIR"); dataDir != "" {
		config.DataDir = dataDir
	} else if dataDir := os.Getenv("NEXUS_DATA_DIR"); dataDir != "" {
		config.DataDir = dataDir
	}

	// Set defaults for paths
	if config.DatabasePath == "" {
		dataDir := GetDataDir()
		config.DatabasePath = filepath.Join(dataDir, "neuron.db")
	}
	if config.DataDir == "" {
		config.DataDir = GetDataDir()
	}

	return config, nil
}

// SaveConfig saves the configuration to file
func (c *Config) SaveConfig() error {
	configPath := GetConfigPath()
	dataDir := filepath.Dir(configPath)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}

	log.Info().Str("path", configPath).Msg("Configuration saved")
	return nil
}

// GetConfigPath returns the path to the configuration file
func GetConfigPath() string {
	dataDir := GetDataDir()
	return filepath.Join(dataDir, "config.json")
}

// GetDataDir returns the application data directory
func GetDataDir() string {
	// Use per-user application data directory
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "NEURON")
		}
		return filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming", "NEURON")
	}
	// Linux/macOS
	home := os.Getenv("HOME")
	if home != "" {
		return filepath.Join(home, ".config", "neuron")
	}
	return "/tmp/neuron"
}

// GetRuntimeDir returns the directory where runtime binaries are installed
func GetRuntimeDir() string {
	// In development, use the bin directory
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		binDir := filepath.Join(exeDir, "runtime")
		if _, err := os.Stat(binDir); err == nil {
			return binDir
		}
	}
	// In production, use the installation directory
	return filepath.Join(GetDataDir(), "runtime")
}

// CreateDefaultTLSConfig creates a default TLS configuration for development
func CreateDefaultTLSConfig() *security.TLSConfig {
	certDir := filepath.Join(GetDataDir(), "certs")
	return &security.TLSConfig{
		Enabled:           true,
		InsecureDevMode:   true, // Only for development
		CertFile:          filepath.Join(certDir, "coordinator.crt"),
		KeyFile:           filepath.Join(certDir, "coordinator.key"),
		ClientCAFile:      filepath.Join(certDir, "ca.crt"),
		CertDirectory:     certDir,
		RequireClientCert: true,
	}
}

// LoadOrCreateTLSConfig loads TLS config from files or creates new ones for development
func LoadOrCreateTLSConfig() (*security.TLSConfig, error) {
	certDir := filepath.Join(GetDataDir(), "certs")
	if err := os.MkdirAll(certDir, 0700); err != nil {
		return nil, fmt.Errorf("create cert directory: %w", err)
	}

	tlsConfig := &security.TLSConfig{
		Enabled:           true,
		InsecureDevMode:   false,
		CertFile:          filepath.Join(certDir, "coordinator.crt"),
		KeyFile:           filepath.Join(certDir, "coordinator.key"),
		ClientCAFile:      filepath.Join(certDir, "ca.crt"),
		CertDirectory:     certDir,
		RequireClientCert: true,
	}

	// Check if cert files exist
	if _, err := os.Stat(tlsConfig.CertFile); err == nil {
		if _, err := os.Stat(tlsConfig.KeyFile); err == nil {
			if _, err := os.Stat(tlsConfig.ClientCAFile); err == nil {
				return tlsConfig, nil // All files exist
			}
		}
	}

	// Generate self-signed certificates for development
	if err := generateSelfSignedCerts(tlsConfig); err != nil {
		return nil, fmt.Errorf("generate self-signed certs: %w", err)
	}

	return tlsConfig, nil
}

// generateSelfSignedCerts generates self-signed certificates for development
func generateSelfSignedCerts(config *security.TLSConfig) error {
	// Generate CA
	caKey, err := generateRSAKey()
	if err != nil {
		return err
	}

	caCert := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"NEURON Cluster"},
			CommonName:   "NEURON Local CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	caCertDER, err := x509.CreateCertificate(rand.Reader, caCert, caCert, &caKey.PublicKey, caKey)
	if err != nil {
		return err
	}

	// Save CA
	if err := os.WriteFile(config.ClientCAFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCertDER}), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(config.CertDirectory, "ca.key"), pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(caKey)}), 0600); err != nil {
		return err
	}

	// Collect LAN IP addresses for SAN
	var ipAddresses []net.IP
	var dnsNames []string

	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						ipAddresses = append(ipAddresses, ipnet.IP)
					}
				}
			}
		}
	}

	// Always include localhost
	ipAddresses = append(ipAddresses, net.IPv4(127, 0, 0, 1), net.IPv6loopback)
	dnsNames = append(dnsNames, "localhost")

	// Generate server certificate
	serverKey, err := generateRSAKey()
	if err != nil {
		return err
	}

	serverCert := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject: pkix.Name{
			Organization: []string{"NEURON Cluster"},
			CommonName:   "localhost",
		},
		IPAddresses: ipAddresses,
		DNSNames:    dnsNames,
		NotBefore:   time.Now(),
		NotAfter:    time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	serverCertDER, err := x509.CreateCertificate(rand.Reader, serverCert, caCert, &serverKey.PublicKey, caKey)
	if err != nil {
		return err
	}

	if err := os.WriteFile(config.CertFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: serverCertDER}), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(config.KeyFile, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(serverKey)}), 0600); err != nil {
		return err
	}

	return nil
}

// Helper functions for certificate generation
func generateRSAKey() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

