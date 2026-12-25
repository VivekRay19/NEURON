package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/desktop"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	batchtext "github.com/VivekRay19/NEURON/examples/adapters/batch-text-analysis"
	blender "github.com/VivekRay19/NEURON/examples/adapters/blender"
	ffmpeg "github.com/VivekRay19/NEURON/examples/adapters/ffmpeg"
	python "github.com/VivekRay19/NEURON/examples/adapters/python"
)

func main() {
	// Configure logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// Build mode detection: skip all background services during binding generation
	if BuildMode == "bindings" {
		// Minimal initialization for binding generation mode
		config, err := desktop.LoadConfig()
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to load config")
		}
		dbPath := config.DatabasePath
		if dbPath == "" {
			dataDir := desktop.GetDataDir()
			dbPath = filepath.Join(dataDir, "neuron.db")
		}
		if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
			log.Fatal().Err(err).Str("path", dbPath).Msg("Failed to create database directory")
		}
		db, err := storage.Open(dbPath)
		if err != nil {
			log.Fatal().Err(err).Str("path", dbPath).Msg("Failed to open database")
		}
		defer db.Close()

		coord := coordinator.NewServer(coordinator.Config{
			AuthToken:              "bindings-mode-token",
			HeartbeatInterval:      5 * time.Second,
			LeaseDuration:          20 * time.Second,
			MaxRetries:             3,
			WorkerSuspectThreshold: 10 * time.Second,
			WorkerOfflineThreshold: 15 * time.Second,
		}, db)
		defer coord.Shutdown()

		// Register adapters for bindings (no startup)
		_ = coord.RegisterAdapter(batchtext.NewAdapter())
		_ = coord.RegisterAdapter(blender.NewAdapter())
		_ = coord.RegisterAdapter(ffmpeg.NewAdapter())
		_ = coord.RegisterAdapter(python.NewAdapter())

		// Run desktop with minimal startup
		if err := desktop.RunDesktop(nil); err != nil {
			log.Fatal().Err(err).Msg("Application failed")
		}
		return
	}

	// Create application context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Info().Msg("Shutdown signal received")
		cancel()
	}()

	// Get configuration
	config, err := desktop.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	// Open database
	dbPath := config.DatabasePath
	if dbPath == "" {
		// Default to application data directory
		dataDir := desktop.GetDataDir()
		dbPath = filepath.Join(dataDir, "neuron.db")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatal().Err(err).Str("path", dbPath).Msg("Failed to create database directory")
	}

	db, err := storage.Open(dbPath)
	if err != nil {
		log.Fatal().Err(err).Str("path", dbPath).Msg("Failed to open database")
	}
	defer db.Close()

	log.Info().Str("path", dbPath).Msg("Database opened successfully")

	// Create setup manager
	setupManager := setup.NewSetupManager()

	// Create process manager
	procManager := process.NewProcessManager()

	// Connect process manager to setup manager
	setupManager.SetProcessManager(procManager)

	// Create coordinator server
	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              config.AuthToken,
		HeartbeatInterval:      config.HeartbeatInterval,
		LeaseDuration:          config.LeaseDuration,
		MaxRetries:             config.MaxRetries,
		WorkerSuspectThreshold: config.WorkerSuspectThreshold,
		WorkerOfflineThreshold: config.WorkerOfflineThreshold,
		TLS:                    config.TLS,
		AuditLogPath:           config.AuditLogPath,
		RequireMTLS:            config.RequireMTLS,
		InsecureDevMode:        config.InsecureDevMode,
	}, db)

	// Register the bundled example adapter so the Workload Integrations
	// section and /api/adapters endpoints have a working integration.
	if err := coord.RegisterAdapter(batchtext.NewAdapter()); err != nil {
		log.Fatal().Err(err).Msg("Failed to register example adapter")
	}

	// Register built-in runtime adapters for production workloads
	if err := coord.RegisterAdapter(blender.NewAdapter()); err != nil {
		log.Fatal().Err(err).Msg("Failed to register Blender adapter")
	}
	if err := coord.RegisterAdapter(ffmpeg.NewAdapter()); err != nil {
		log.Fatal().Err(err).Msg("Failed to register FFmpeg adapter")
	}
	if err := coord.RegisterAdapter(python.NewAdapter()); err != nil {
		log.Fatal().Err(err).Msg("Failed to register Python adapter")
	}

	// Start coordinator
	if err := coord.Start(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start coordinator")
	}
	defer coord.Shutdown()

	// Create mDNS discovery service
	mdnsDiscoverySvc := discovery.NewMDNSDiscoveryService("neuron-coordinator", 50051)

	// Start mDNS announcement
	announceInfo := map[string]string{
		"version":   "0.16.0",
		"grpc_port": fmt.Sprintf("%d", 50051),
	}
	if err := mdnsDiscoverySvc.StartAnnouncing(announceInfo); err != nil {
		log.Warn().Err(err).Msg("Failed to start mDNS announcement")
	}

	// Start mDNS discovery
	if err := mdnsDiscoverySvc.StartDiscovering(ctx); err != nil {
		log.Warn().Err(err).Msg("Failed to start mDNS discovery")
	}

	// Create application discovery service
	appDiscoveryConfig := &discovery.DiscoveryConfig{
		RefreshInterval:    30 * time.Second,
		EnabledCategories:  []discovery.ApplicationCategory{},
		MinCPUPercent:      0.1,
		MinMemoryPercent:   0.1,
		IncludeSystemProcs: false,
		EnableAdapterMatch: true,
	}
	appDiscoverySvc, err := discovery.NewAppDiscoveryService(appDiscoveryConfig, coord, coord.AdapterRegistry(), procManager)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create application discovery service")
	}

	// Start application discovery
	if err := appDiscoverySvc.Start(ctx); err != nil {
		log.Fatal().Err(err).Msg("Failed to start application discovery service")
	}
	defer appDiscoverySvc.Shutdown()

	// Create session manager for dashboard
	sessionMgr := security.NewSessionManager(24*time.Hour, coord.GetTLSConfig() != nil)

	// Create desktop service
	desktopService := desktop.NewService(
		coord,
		setupManager,
		procManager,
		mdnsDiscoverySvc,
		appDiscoverySvc,
		sessionMgr,
		config,
	)

	// Run the Wails application
	if err := desktop.RunDesktop(desktopService); err != nil {
		log.Fatal().Err(err).Msg("Application failed")
	}
}
