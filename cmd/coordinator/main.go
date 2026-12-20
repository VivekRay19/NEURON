package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	batchtext "github.com/VivekRay19/NEURON/examples/adapters/batch-text-analysis"
	blender "github.com/VivekRay19/NEURON/examples/adapters/blender"
	ffmpeg "github.com/VivekRay19/NEURON/examples/adapters/ffmpeg"
	python "github.com/VivekRay19/NEURON/examples/adapters/python"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/dashboard"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

//go:embed web/static/css/*
//go:embed web/static/js/*
//go:embed web/templates/*
//go:embed web/templates/partials/*
var webAssets embed.FS

// templateRenderer holds parsed templates and renders pages
type templateRenderer struct {
	templates map[string]*template.Template
}

// templateFuncMap provides custom template functions
var templateFuncMap = template.FuncMap{
	"lower":    strings.ToLower,
	"safeHTML": func(s string) template.HTML { return template.HTML(s) },
}

// pageTemplates maps page names to their template file paths
var pageTemplates = map[string][]string{
	"welcome": {
		"web/templates/base.html",
		"web/templates/welcome.html",
		"web/templates/partials/worker-card.html",
		"web/templates/partials/job-form.html",
		"web/templates/partials/activity-feed.html",
	},
	"setup-coordinator": {
		"web/templates/base.html",
		"web/templates/setup-coordinator.html",
		"web/templates/partials/worker-card.html",
		"web/templates/partials/job-form.html",
		"web/templates/partials/activity-feed.html",
	},
	"setup-worker": {
		"web/templates/base.html",
		"web/templates/setup-worker.html",
		"web/templates/partials/worker-card.html",
		"web/templates/partials/job-form.html",
		"web/templates/partials/activity-feed.html",
	},
	"dashboard": {
		"web/templates/base.html",
		"web/templates/dashboard.html",
		"web/templates/partials/worker-card.html",
		"web/templates/partials/job-form.html",
		"web/templates/partials/activity-feed.html",
	},
}

func newTemplateRenderer(assets embed.FS) (*templateRenderer, error) {
	templates := make(map[string]*template.Template)

	for name, files := range pageTemplates {
		tmpl, err := template.New("base").Funcs(templateFuncMap).ParseFS(assets, files...)
		if err != nil {
			return nil, fmt.Errorf("failed to parse templates for %s: %w", name, err)
		}
		templates[name] = tmpl
	}

	return &templateRenderer{templates: templates}, nil
}

func (tr *templateRenderer) render(w http.ResponseWriter, templateName string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl, ok := tr.templates[templateName]
	if !ok {
		return fmt.Errorf("unknown template: %s", templateName)
	}

	return tmpl.ExecuteTemplate(w, "base", data)
}

func main() {
	// Command line flags
	grpcListen := flag.String("grpc-listen", "0.0.0.0:50051", "gRPC server listen address")
	httpListen := flag.String("http-listen", "0.0.0.0:8080", "HTTP server listen address")
	assetServiceURL := flag.String("asset-service-url", "", "Public asset service URL (e.g., http://192.168.1.100:8080)")
	databasePath := flag.String("database-path", "data/neuron.db", "SQLite database path")
	authToken := flag.String("auth-token", "", "Shared authentication token for workers")
	heartbeatInterval := flag.Int("heartbeat-interval", 5, "Worker heartbeat interval in seconds")
	leaseDuration := flag.Int("lease-duration", 20, "Task lease duration in seconds")
	maxRetries := flag.Int("max-retries", 3, "Maximum task retry attempts")
	workerSuspectSec := flag.Int("worker-suspect-sec", 10, "Worker suspect threshold in seconds")
	workerOfflineSec := flag.Int("worker-offline-sec", 15, "Worker offline threshold in seconds")

	// TLS/Security flags (M13)
	tlsEnabled := flag.Bool("tls-enabled", false, "Enable TLS for gRPC and HTTP")
	tlsCertFile := flag.String("tls-cert-file", "", "Path to TLS certificate file (PEM)")
	tlsKeyFile := flag.String("tls-key-file", "", "Path to TLS private key file (PEM)")
	tlsClientCAFile := flag.String("tls-client-ca-file", "", "Path to CA certificate for client verification (mTLS)")
	tlsCertDir := flag.String("tls-cert-dir", "", "Directory for certificate management and enrollment")
	insecureDevMode := flag.Bool("insecure-dev-mode", false, "Allow plaintext on non-loopback (DEVELOPMENT ONLY)")
	auditLogPath := flag.String("audit-log-path", "", "Path to security audit log file")
	requireMTLS := flag.Bool("require-mtls", true, "Require mutual TLS for worker connections")

	flag.Parse()

	// Configure logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// Get auth token from environment if not provided
	if *authToken == "" {
		*authToken = os.Getenv("NEURON_AUTH_TOKEN")
	}
	if *authToken == "" {
		// Backward-compatible fallback for existing installations
		*authToken = os.Getenv("NEXUS_AUTH_TOKEN")
		if *authToken != "" {
			log.Warn().Msg("NEXUS_AUTH_TOKEN is deprecated. Use NEURON_AUTH_TOKEN instead.")
		}
	}
	if *authToken == "" {
		log.Fatal().Msg("Authentication token required. Set NEURON_AUTH_TOKEN environment variable or use --auth-token flag.")
	}

	// Open database
	db, err := storage.Open(*databasePath)
	if err != nil {
		log.Fatal().Err(err).Str("path", *databasePath).Msg("Failed to open database")
	}
	defer db.Close()

	log.Info().Str("path", *databasePath).Msg("Database opened successfully")

	// Create setup manager
	setupManager := setup.NewSetupManager()

	// Create process manager
	procManager := process.NewProcessManager()

	// Connect process manager to setup manager
	setupManager.SetProcessManager(procManager)

	// Build TLS config if enabled
	var tlsConfig *security.TLSConfig
	if *tlsEnabled || *tlsCertFile != "" || *tlsKeyFile != "" {
		if *tlsCertFile == "" || *tlsKeyFile == "" {
			log.Fatal().Msg("tls-cert-file and tls-key-file are required when TLS is enabled")
		}
		tlsConfig = &security.TLSConfig{
			Enabled:           *tlsEnabled,
			InsecureDevMode:   *insecureDevMode,
			CertFile:          *tlsCertFile,
			KeyFile:           *tlsKeyFile,
			ClientCAFile:      *tlsClientCAFile,
			CertDirectory:     *tlsCertDir,
			RequireClientCert: *requireMTLS,
		}
		if *insecureDevMode {
			log.Warn().Msg("INSECURE DEVELOPMENT MODE ENABLED - DO NOT USE IN PRODUCTION")
		}
	}

	// Create coordinator server
	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              *authToken,
		HeartbeatInterval:      time.Duration(*heartbeatInterval) * time.Second,
		LeaseDuration:          time.Duration(*leaseDuration) * time.Second,
		MaxRetries:             *maxRetries,
		WorkerSuspectThreshold: time.Duration(*workerSuspectSec) * time.Second,
		WorkerOfflineThreshold: time.Duration(*workerOfflineSec) * time.Second,
		TLS:                    tlsConfig,
		AuditLogPath:           *auditLogPath,
		RequireMTLS:            *requireMTLS,
		InsecureDevMode:        *insecureDevMode,
		HTTPListenAddr:         *httpListen,
		AdvertisedAssetURL:     *assetServiceURL,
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

	// Create session manager for dashboard
	sessionMgr := security.NewSessionManager(24*time.Hour, coord.GetTLSConfig() != nil)

	// Start gRPC server with TLS if configured
	var grpcListener net.Listener
	var grpcServer *grpc.Server

	if coord.GetTLSConfig() != nil {
		grpcListener, err = coord.CreateGRPCListener(*grpcListen)
		if err != nil {
			log.Fatal().Err(err).Str("address", *grpcListen).Msg("Failed to listen on gRPC address")
		}
		grpcServer = coord.CreateGRPCServer()
	} else {
		grpcListener, err = net.Listen("tcp", *grpcListen)
		if err != nil {
			log.Fatal().Err(err).Str("address", *grpcListen).Msg("Failed to listen on gRPC address")
		}
		grpcServer = grpc.NewServer(
			grpc.UnaryInterceptor(coord.AuthInterceptor()),
		)
	}

	v1.RegisterNexusClusterServer(grpcServer, coord)
	reflection.Register(grpcServer)

	go func() {
		log.Info().Str("address", *grpcListen).Msg("Starting gRPC server")
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatal().Err(err).Msg("gRPC server failed")
		}
	}()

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
	if err := mdnsDiscoverySvc.StartDiscovering(context.Background()); err != nil {
		log.Warn().Err(err).Msg("Failed to start mDNS discovery")
	}

	// Create dashboard handler with session manager
	httpListenAddr := *httpListen
	assetSvcURL := *assetServiceURL
	if assetSvcURL == "" && coord.Config().AdvertisedAssetURL != "" {
		assetSvcURL = coord.Config().AdvertisedAssetURL
	} else if assetSvcURL == "" && httpListenAddr != "127.0.0.1:8080" && httpListenAddr != "localhost:8080" {
		// Auto-construct asset URL from HTTP listen address if not explicitly set
		assetSvcURL = "http://" + httpListenAddr
	}
	dashboardHandler := dashboard.NewHandler(coord, setupManager, procManager, mdnsDiscoverySvc, sessionMgr, db, httpListenAddr, assetSvcURL)

	// Create template renderer
	templateRenderer, err := newTemplateRenderer(webAssets)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to parse templates")
	}

	// Create a combined handler that serves both API and static assets
	mux := http.NewServeMux()

	// Serve static files from embedded assets
	staticFS, _ := fs.Sub(webAssets, "web/static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve favicon
	mux.HandleFunc("/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		data, _ := webAssets.ReadFile("web/static/favicon.svg")
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write(data)
	})

	// Serve the main dashboard UI for all non-API routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if it's an API or WebSocket request
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws") {
			dashboardHandler.ServeHTTP(w, r)
			return
		}

		// Route to appropriate page template
		var templateName string
		var title string

		switch r.URL.Path {
		case "/", "/welcome":
			templateName = "welcome"
			title = "Welcome"
		case "/setup/coordinator":
			templateName = "setup-coordinator"
			title = "Coordinator Setup"
		case "/setup/worker":
			templateName = "setup-worker"
			title = "Worker Setup"
		case "/dashboard":
			templateName = "dashboard"
			title = "Dashboard"
		case "/dashboard/workers":
			templateName = "dashboard"
			title = "Workers"
		case "/dashboard/jobs":
			templateName = "dashboard"
			title = "Jobs"
		case "/dashboard/workloads":
			templateName = "dashboard"
			title = "Workload Integrations"
		default:
			// Default to welcome page for unknown routes (SPA-style)
			templateName = "welcome"
			title = "NEURON"
		}

		data := map[string]any{
			"Title": title,
		}

		if err := templateRenderer.render(w, templateName, data); err != nil {
			log.Error().Err(err).Str("template", templateName).Msg("Failed to render template")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})

	// Also handle API routes through dashboard handler
	mux.Handle("/api/", dashboardHandler)
	mux.Handle("/ws", dashboardHandler)

	httpServer := &http.Server{
		Addr:    *httpListen,
		Handler: mux,
	}

	go func() {
		log.Info().Str("address", *httpListen).Msg("Starting HTTP server")
		var err error
		if coord.GetTLSConfig() != nil {
			err = httpServer.ListenAndServeTLS(*tlsCertFile, *tlsKeyFile)
		} else {
			err = httpServer.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Info().Msg("Shutting down...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown setup manager
	setupManager.Shutdown()

	// Shutdown process manager
	procManager.Shutdown()

	coord.Shutdown()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
	}

	grpcServer.GracefulStop()

	log.Info().Msg("Shutdown complete")
}


