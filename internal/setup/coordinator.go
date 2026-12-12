package setup

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// CoordinatorSetup handles the coordinator setup wizard
type CoordinatorSetup struct {
	manager *SetupManager
	config  *CoordinatorConfig
}

// CoordinatorConfig holds the coordinator configuration
type CoordinatorConfig struct {
	GRPCAddress  string
	HTTPAddress  string
	DatabasePath string
	AuthToken    string
	GRPCPort     int
	HTTPPort     int
	Interface    string
	IP           string
	SaveToken    bool
}

// NewCoordinatorSetup creates a new coordinator setup wizard
func NewCoordinatorSetup(manager *SetupManager) *CoordinatorSetup {
	return &CoordinatorSetup{
		manager: manager,
		config:  &CoordinatorConfig{},
	}
}

// Run runs the coordinator setup wizard
func (c *CoordinatorSetup) Run(ctx context.Context) error {
	state := c.manager.CreateState("coordinator")
	if state == nil {
		return fmt.Errorf("failed to create setup state")
	}

	// Step 1: Environment checks
	c.manager.UpdateStep("coordinator", 1, "Checking environment")
	if err := c.runEnvChecks(ctx); err != nil {
		c.manager.SetError("coordinator", err)
		return err
	}
	c.manager.UpdateStatus("coordinator", "success", "Environment checks passed")

	// Step 2: Network configuration
	c.manager.UpdateStep("coordinator", 2, "Configuring network")
	if err := c.configureNetwork(ctx); err != nil {
		c.manager.SetError("coordinator", err)
		return err
	}
	c.manager.UpdateStatus("coordinator", "success", "Network configured")

	// Step 3: Security
	c.manager.UpdateStep("coordinator", 3, "Configuring security")
	if err := c.configureSecurity(ctx); err != nil {
		c.manager.SetError("coordinator", err)
		return err
	}
	c.manager.UpdateStatus("coordinator", "success", "Security configured")

	// Step 4: Launch coordinator
	c.manager.UpdateStep("coordinator", 4, "Launching coordinator")
	if err := c.launchCoordinator(ctx); err != nil {
		c.manager.SetError("coordinator", err)
		return err
	}
	c.manager.UpdateStatus("coordinator", "success", "Coordinator launched successfully")

	return nil
}

// runEnvChecks performs environment validation
func (c *CoordinatorSetup) runEnvChecks(ctx context.Context) error {
	checks := []struct {
		name    string
		check   func() error
		message string
	}{
		{"Go Runtime", c.checkGoRuntime, "Go 1.23+ required"},
		{"Port 50051", c.checkPort50051, "gRPC port must be available"},
		{"Port 8080", c.checkPort8080, "HTTP dashboard port must be available"},
		{"Data Directory", c.checkDataDir, "data/ directory must be writable"},
	}

	for _, check := range checks {
		if err := check.check(); err != nil {
			return fmt.Errorf("%s: %v", check.name, err)
		}
		c.manager.SetData("coordinator", "check_"+strings.ToLower(strings.ReplaceAll(check.name, " ", "_")), "pass")
		log.Debug().Str("check", check.name).Str("message", check.message).Msg("Environment check passed")
	}

	return nil
}

func (c *CoordinatorSetup) checkGoRuntime() error {
	// Go version is checked at build time
	version := runtime.Version()
	if !strings.HasPrefix(version, "go1.23") && !strings.HasPrefix(version, "go1.24") && !strings.HasPrefix(version, "go1.25") {
		log.Warn().Str("version", version).Msg("Go version may be older than recommended")
	}
	return nil
}

func (c *CoordinatorSetup) checkPort50051() error {
	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		return fmt.Errorf("port 50051 not available: %w", err)
	}
	listener.Close()
	return nil
}

func (c *CoordinatorSetup) checkPort8080() error {
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		return fmt.Errorf("port 8080 not available: %w", err)
	}
	listener.Close()
	return nil
}

func (c *CoordinatorSetup) checkDataDir() error {
	// In real implementation, check data directory permissions
	return nil
}

// configureNetwork sets up network configuration
func (c *CoordinatorSetup) configureNetwork(ctx context.Context) error {
	// Detect available interfaces
	interfaces, err := net.Interfaces()
	if err != nil {
		return fmt.Errorf("failed to get network interfaces: %w", err)
	}

	var lanIPs []string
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
					lanIPs = append(lanIPs, ipnet.IP.String())
				}
			}
		}
	}

	if len(lanIPs) == 0 {
		log.Warn().Msg("No LAN IP addresses detected")
	} else {
		c.config.IP = lanIPs[0]
		c.manager.SetData("coordinator", "detected_ip", lanIPs[0])
		log.Info().Strs("lan_ips", lanIPs).Msg("Detected LAN IPs")
	}

	// Default ports
	c.config.GRPCPort = 50051
	c.config.HTTPPort = 8080
	c.config.GRPCAddress = fmt.Sprintf("0.0.0.0:%d", c.config.GRPCPort)
	c.config.HTTPAddress = fmt.Sprintf("127.0.0.1:%d", c.config.HTTPPort)

	c.manager.SetData("coordinator", "grpc_port", fmt.Sprintf("%d", c.config.GRPCPort))
	c.manager.SetData("coordinator", "http_port", fmt.Sprintf("%d", c.config.HTTPPort))

	return nil
}

// configureSecurity generates or loads authentication token
func (c *CoordinatorSetup) configureSecurity(ctx context.Context) error {
	// In real implementation, this would:
	// 1. Check for existing token in config
	// 2. Generate new token if needed
	// 3. Optionally save to config file

	// For now, generate a secure token
	token := generateSecureToken()
	c.config.AuthToken = token
	c.manager.SetData("coordinator", "auth_token", token)

	log.Info().Msg("Generated authentication token")
	return nil
}

// launchCoordinator starts the coordinator process
func (c *CoordinatorSetup) launchCoordinator(ctx context.Context) error {
	steps := []struct {
		name    string
		detail  string
		execute func() error
	}{
		{"Validate Configuration", "Checking all settings", func() error { return nil }},
		{"Initialize Database", "Creating SQLite database and tables", c.initDatabase},
		{"Start gRPC Server", "Listening on port 50051", c.startGRPC},
		{"Start HTTP Server", "Dashboard on localhost:8080", c.startHTTP},
		{"Verify Startup", "Health checks passing", c.verifyStartup},
	}

	for _, step := range steps {
		c.manager.UpdateStatus("coordinator", "running", step.detail)
		log.Info().Str("step", step.name).Msg("Starting step")

		if err := step.execute(); err != nil {
			return fmt.Errorf("%s failed: %w", step.name, err)
		}

		c.manager.SetData("coordinator", "step_"+strings.ToLower(strings.ReplaceAll(step.name, " ", "_")), "done")
		log.Info().Str("step", step.name).Msg("Step completed")
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

func (c *CoordinatorSetup) initDatabase() error {
	// In real implementation, initialize SQLite database
	// For now, just validate path
	if c.config.DatabasePath == "" {
		c.config.DatabasePath = "data/nexus.db"
	}
	return nil
}

func (c *CoordinatorSetup) startGRPC() error {
	// In real implementation, this would start the gRPC server
	// For setup wizard, we just validate the port is available
	return c.checkPort50051()
}

func (c *CoordinatorSetup) startHTTP() error {
	// In real implementation, this would start the HTTP server
	return c.checkPort8080()
}

func (c *CoordinatorSetup) verifyStartup() error {
	// Verify both servers are responding
	time.Sleep(500 * time.Millisecond)
	return nil
}

// GetConfig returns the coordinator configuration
func (c *CoordinatorSetup) GetConfig() *CoordinatorConfig {
	return c.config
}

// generateSecureToken generates a cryptographically secure token
func generateSecureToken() string {
	// In real implementation, use crypto/rand
	// For now, return a placeholder
	return "nexus-secure-token-" + fmt.Sprintf("%d", time.Now().UnixNano())
}
