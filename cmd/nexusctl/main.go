package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	// Global flags
	coordinatorAddr := flag.String("coordinator", "localhost:50051", "Coordinator gRPC address")
	authToken := flag.String("auth-token", "", "Shared authentication token")
	timeout := flag.Duration("timeout", 10*time.Second, "Request timeout")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [global flags] <command> [command flags]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nGlobal flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nCommands:\n")
		fmt.Fprintf(os.Stderr, "  cluster       Show cluster status\n")
		fmt.Fprintf(os.Stderr, "  workers       List workers\n")
		fmt.Fprintf(os.Stderr, "  jobs          List jobs\n")
		fmt.Fprintf(os.Stderr, "  submit        Submit a new job\n")
		fmt.Fprintf(os.Stderr, "  job           Show job details\n")
		fmt.Fprintf(os.Stderr, "  cancel        Cancel a job\n")
		fmt.Fprintf(os.Stderr, "  task-types    List supported task types\n")
	}

	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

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

	command := flag.Arg(0)

	// Create gRPC connection
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+*authToken)

	conn, err := grpc.DialContext(ctx, *coordinatorAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatal().Err(err).Str("address", *coordinatorAddr).Msg("Failed to connect to coordinator")
	}
	defer conn.Close()

	client := v1.NewNexusClusterClient(conn)

	switch command {
	case "cluster":
		cmdCluster(ctx, client)
	case "workers":
		cmdWorkers(ctx, client)
	case "jobs":
		cmdJobs(ctx, client)
	case "submit":
		cmdSubmit(ctx, client, flag.Args()[1:])
	case "job":
		cmdJob(ctx, client, flag.Args()[1:])
	case "cancel":
		cmdCancel(ctx, client, flag.Args()[1:])
	case "task-types":
		cmdTaskTypes(ctx, client)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		flag.Usage()
		os.Exit(1)
	}
}

func cmdCluster(ctx context.Context, client v1.NexusClusterClient) {
	// This would require a new RPC method - for now, we'll use the HTTP API
	fmt.Println("Cluster status command - use HTTP API for now")
}

func cmdWorkers(ctx context.Context, client v1.NexusClusterClient) {
	fmt.Println("Workers command - use HTTP API for now")
}

func cmdJobs(ctx context.Context, client v1.NexusClusterClient) {
	fmt.Println("Jobs command - use HTTP API for now")
}

func cmdSubmit(ctx context.Context, client v1.NexusClusterClient, args []string) {
	fs := flag.NewFlagSet("submit", flag.ExitOnError)
	jobType := fs.String("type", "monte_carlo_pi", "Job type (monte_carlo_pi, mandelbrot, matrix_multiply)")
	_ = fs.Int64("samples", 100000000, "Total samples for Monte Carlo Pi")
	_ = fs.Int("batch-size", 1000000, "Samples per task")
	fs.Parse(args)

	fmt.Printf("Submitting %s job...\n", *jobType)
	fmt.Println("Note: Job submission via gRPC not yet implemented. Use HTTP API.")
}

func cmdJob(ctx context.Context, client v1.NexusClusterClient, args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: nexusctl job <job_id>")
		os.Exit(1)
	}
	fmt.Println("Job detail command - use HTTP API for now")
}

func cmdCancel(ctx context.Context, client v1.NexusClusterClient, args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: nexusctl cancel <job_id>")
		os.Exit(1)
	}
	fmt.Println("Cancel job command - use HTTP API for now")
}

func cmdTaskTypes(ctx context.Context, client v1.NexusClusterClient) {
	fmt.Println("Task types command - use HTTP API for now")
}


