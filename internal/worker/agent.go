package worker

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nexus/api/nexus/v1"
	"github.com/nexus/internal/execution"
	"github.com/nexus/pkg/adapter"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// Agent represents a worker agent that connects to the coordinator.
type Agent struct {
	config           Config
	conn             *grpc.ClientConn
	client           v1.NexusClusterClient
	executionRegistry *execution.ExecutorRegistry
	heartbeat        *Heartbeat
	mu               sync.Mutex
	reconnectMu      sync.Mutex
	running          bool
	activeTasks      map[string]*ActiveTask
	activeLeases     map[string]*ActiveLease
	slotsAvailable   int32
	hostname         string
}

// ActiveTask represents a currently executing task.
type ActiveTask struct {
	TaskID         string
	LeaseID        string
	JobID          string
	TaskType       string
	Payload        []byte
	CheckpointData []byte
	CheckpointSeq  int64
	StartedAt      time.Time
	Cancel         context.CancelFunc
}

// ActiveLease represents an active lease.
type ActiveLease struct {
	LeaseID   string
	TaskID    string
	ExpiresAt time.Time
	RenewedAt time.Time
}

// NewAgent creates a new worker agent.
func NewAgent(config Config) *Agent {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = fmt.Sprintf("worker-%d", rand.Int64())
	}

	// Create execution registry with Go executor
	executionRegistry := execution.NewExecutorRegistry()
	goExecutor := execution.NewGoExecutor(config.Registry)
	if err := executionRegistry.Register(goExecutor); err != nil {
		// Log error but continue - we can still run legacy tasks
		fmt.Printf("Warning: failed to register Go executor: %v\n", err)
	}

	return &Agent{
		config:            config,
		executionRegistry: executionRegistry,
		activeTasks:       make(map[string]*ActiveTask),
		activeLeases:      make(map[string]*ActiveLease),
		slotsAvailable:    int32(config.MaxConcurrentTasks),
		hostname:          hostname,
	}
}

// Run starts the worker agent and runs until the context is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	if err := a.connectWithRetry(ctx); err != nil {
		return err
	}
	defer a.close()

	if err := a.registerWithRetry(ctx); err != nil {
		return err
	}

	a.heartbeat = NewHeartbeat(a)
	go a.heartbeat.Run(ctx)
	go a.taskRequestLoop(ctx)

	<-ctx.Done()

	log.Info().Msg("Shutting down worker...")
	a.shutdown(ctx)
	return nil
}

// connectWithRetry retries the initial connection until the coordinator is
// reachable or the context is cancelled.
func (a *Agent) connectWithRetry(ctx context.Context) error {
	delay := a.config.ReconnectInitialDelay
	if delay <= 0 {
		delay = time.Second
	}
	for {
		if err := a.connect(ctx); err == nil {
			return nil
		} else {
			log.Warn().Err(err).Dur("retry_in", delay).Msg("Coordinator not reachable")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = nextDelay(delay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
	}
}

// registerWithRetry retries registration until it succeeds or the context is
// cancelled.
func (a *Agent) registerWithRetry(ctx context.Context) error {
	delay := a.config.ReconnectInitialDelay
	if delay <= 0 {
		delay = time.Second
	}
	for {
		if err := a.register(ctx); err == nil {
			return nil
		} else {
			log.Warn().Err(err).Dur("retry_in", delay).Msg("Registration failed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = nextDelay(delay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
	}
}

// connect establishes a gRPC connection to the coordinator.
func (a *Agent) connect(ctx context.Context) error {
	// Load TLS config if needed
	if a.config.TLSCertFile != "" && a.config.TLSKeyFile != "" {
		if err := a.config.LoadTLSConfig(); err != nil {
			return fmt.Errorf("load TLS config: %w", err)
		}
	}

	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	dialCtx = metadata.AppendToOutgoingContext(dialCtx, "authorization", "Bearer "+a.config.AuthToken)

	opts := a.config.GetDialOptions()
	opts = append(opts, grpc.WithBlock())

	conn, err := grpc.DialContext(dialCtx, a.config.CoordinatorAddr, opts...)
	if err != nil {
		return err
	}

	a.mu.Lock()
	oldConn := a.conn
	a.conn = conn
	a.client = v1.NewNexusClusterClient(conn)
	a.mu.Unlock()

	if oldConn != nil {
		_ = oldConn.Close()
	}

	log.Info().Str("address", a.config.CoordinatorAddr).Msg("Connected to coordinator")
	return nil
}

// getClient returns the current client under the agent lock.
func (a *Agent) getClient() (v1.NexusClusterClient, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, errors.New("not connected to coordinator")
	}
	return a.client, nil
}

// authContext returns a context with the auth token in metadata.
func (a *Agent) authContext(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+a.config.AuthToken)
}

// register registers the worker with the coordinator.
func (a *Agent) register(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}
	authCtx := a.authContext(ctx)

	// Build runtime capabilities from config (M19+)
	var runtimeCaps []*v1.RuntimeCapability
	for _, rc := range a.config.RuntimeCapabilities {
		runtimeCaps = append(runtimeCaps, &v1.RuntimeCapability{
			RuntimeId:          rc.RuntimeID,
			Language:           rc.Language,
			RuntimeVersion:     rc.RuntimeVersion,
			ProtocolVersion:    rc.ProtocolVersion,
			SupportedTaskTypes: rc.SupportedTaskTypes,
			ExecutionCapabilities: func() []*v1.ExecutionCapability {
				var caps []*v1.ExecutionCapability
				for _, ec := range rc.ExecutionCapabilities {
					caps = append(caps, &v1.ExecutionCapability{
						CapabilityId:   ec.CapabilityID,
						Description:    ec.Description,
					})
				}
				return caps
			}(),
			SupportedOs:    rc.SupportedOS,
			SupportedArch:  rc.SupportedArch,
			Resources: &v1.ResourceInfo{
				CpuCores:             int32(runtime.NumCPU()),
				MemoryBytes:          getTotalMemoryBytes(),
				DiskBytes:            getTotalDiskBytes(),
				MaxConcurrentTasks:   int32(a.config.MaxConcurrentTasks),
			},
			CheckpointFeatures: &v1.CheckpointFeatures{
				SupportsCheckpoint:   rc.CheckpointFeatures.SupportsCheckpoint,
				MaxCheckpointBytes:   rc.CheckpointFeatures.MaxCheckpointBytes,
				CheckpointFormats:    rc.CheckpointFeatures.CheckpointFormats,
			},
			Available: rc.Available,
			Metadata: func() []*v1.RuntimeMetadata {
				var md []*v1.RuntimeMetadata
				for k, v := range rc.Metadata {
					md = append(md, &v1.RuntimeMetadata{Key: k, Value: v})
				}
				return md
			}(),
		})
	}

	resp, err := client.RegisterWorker(authCtx, &v1.RegisterWorkerRequest{
		WorkerId:               a.config.WorkerID,
		Hostname:               a.hostname,
		CpuCores:               int32(runtime.NumCPU()),
		MaxConcurrentTasks:     int32(a.config.MaxConcurrentTasks),
		AuthToken:              a.config.AuthToken,
		TotalMemoryBytes:       getTotalMemoryBytes(),
		TotalDiskBytes:         getTotalDiskBytes(),
		Os:                     runtime.GOOS,
		Arch:                   runtime.GOARCH,
		SupportedWorkloadTypes: a.config.SupportedTaskTypes,
		RuntimeCapabilities:    runtimeCaps,
	})
	if err != nil {
		return err
	}

	if !resp.Success {
		return fmt.Errorf("registration rejected: %s", resp.Message)
	}

	log.Info().
		Str("worker_id", resp.WorkerId).
		Msg("Successfully registered with coordinator")
	return nil
}

// getTotalMemoryBytes returns the total system memory in bytes.
func getTotalMemoryBytes() int64 {
	// This is a placeholder; in a real implementation, this would query system memory
	// For now, return a reasonable default
	return 8 * 1024 * 1024 * 1024 // 8 GB
}

// getTotalDiskBytes returns the total disk space in bytes.
func getTotalDiskBytes() int64 {
	// This is a placeholder; in a real implementation, this would query disk space
	return 100 * 1024 * 1024 * 1024 // 100 GB
}

// unregister gracefully unregisters the worker.
func (a *Agent) unregister(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}

	a.mu.Lock()
	activeTaskIDs := make([]string, 0, len(a.activeTasks))
	activeLeaseIDs := make([]string, 0, len(a.activeLeases))
	for _, task := range a.activeTasks {
		activeTaskIDs = append(activeTaskIDs, task.TaskID)
	}
	for _, lease := range a.activeLeases {
		activeLeaseIDs = append(activeLeaseIDs, lease.LeaseID)
	}
	a.mu.Unlock()

	_, err = client.UnregisterWorker(a.authContext(ctx), &v1.UnregisterWorkerRequest{
		WorkerId:       a.config.WorkerID,
		ActiveTaskIds:  activeTaskIDs,
		ActiveLeaseIds: activeLeaseIDs,
	})
	return err
}

// shutdown gracefully shuts down the worker.
func (a *Agent) shutdown(ctx context.Context) {
	a.mu.Lock()
	for _, task := range a.activeTasks {
		task.Cancel()
	}
	a.mu.Unlock()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Wait for active tasks to complete (they should respond to cancellation)
	// Since we don't have a taskRunner anymore, we just wait with a timeout
	select {
	case <-shutdownCtx.Done():
		log.Warn().Msg("Timed out waiting for active tasks to stop")
	case <-time.After(10 * time.Second):
		log.Warn().Msg("Timed out waiting for active tasks to stop")
	}

	if err := a.unregister(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Failed to unregister worker")
	} else {
		log.Info().Msg("Successfully unregistered from coordinator")
	}
}

// close closes the gRPC connection.
func (a *Agent) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.conn != nil {
		_ = a.conn.Close()
		a.conn = nil
		a.client = nil
	}
}

// taskRequestLoop continuously requests tasks from the coordinator.
func (a *Agent) taskRequestLoop(ctx context.Context) {
	retryDelay := a.config.ReconnectInitialDelay
	if retryDelay <= 0 {
		retryDelay = time.Second
	}
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if !a.hasAvailableSlots() {
			if !sleepContext(ctx, 250*time.Millisecond) {
				return
			}
			continue
		}

		err := a.requestTask(ctx)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to request task")
			if !sleepContext(ctx, retryDelay) {
				return
			}
			retryDelay = nextDelay(retryDelay, a.config.ReconnectMultiplier, a.config.ReconnectMaxDelay)
			continue
		}
		retryDelay = a.config.ReconnectInitialDelay
		if retryDelay <= 0 {
			retryDelay = time.Second
		}
	}
}

// requestTask requests a task from the coordinator.
func (a *Agent) requestTask(ctx context.Context) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}
	resp, err := client.LeaseTask(a.authContext(ctx), &v1.LeaseTaskRequest{
		WorkerId:           a.config.WorkerID,
		AvailableSlots:     int32(atomic.LoadInt32(&a.slotsAvailable)),
		SupportedTaskTypes: a.config.SupportedTaskTypes,
	})
	if err != nil {
		return err
	}

	if !resp.HasTask {
		sleepContext(ctx, time.Duration(resp.RetryDelayMs)*time.Millisecond)
		return nil
	}

	// Check if we have an executor for this task type
	executor, ok := a.executionRegistry.Get(resp.TaskType)
	if !ok {
		log.Warn().Str("task_type", resp.TaskType).Msg("No executor for task type, releasing lease")
		_, reportErr := client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
			WorkerId:     a.config.WorkerID,
			TaskId:       resp.TaskId,
			LeaseId:      resp.LeaseId,
			ErrorMessage: "Unsupported task type: " + resp.TaskType,
			Retryable:    false,
		})
		if reportErr != nil {
			return reportErr
		}
		return nil
	}

	a.executeTask(ctx, resp, executor)
	return nil
}

// executeTask executes a task asynchronously using the execution interface.
func (a *Agent) executeTask(ctx context.Context, resp *v1.LeaseTaskResponse, executor execution.TaskExecutor) {
	atomic.AddInt32(&a.slotsAvailable, -1)

	taskCtx, cancel := context.WithCancel(ctx)

	activeTask := &ActiveTask{
		TaskID:         resp.TaskId,
		LeaseID:        resp.LeaseId,
		JobID:          resp.JobId,
		TaskType:       resp.TaskType,
		Payload:        resp.Payload,
		CheckpointData: resp.CheckpointData, // May be nil for fresh tasks
		CheckpointSeq:  resp.CheckpointSequence,
		StartedAt:      time.Now(),
		Cancel:         cancel,
	}

	activeLease := &ActiveLease{
		LeaseID:   resp.LeaseId,
		TaskID:    resp.TaskId,
		ExpiresAt: time.UnixMilli(resp.LeaseExpiresAt),
		RenewedAt: time.Now(),
	}

	a.mu.Lock()
	a.activeTasks[resp.TaskId] = activeTask
	a.activeLeases[resp.LeaseId] = activeLease
	a.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			atomic.AddInt32(&a.slotsAvailable, 1)
			a.mu.Lock()
			delete(a.activeTasks, resp.TaskId)
			delete(a.activeLeases, resp.LeaseId)
			a.mu.Unlock()
		}()

		startTime := time.Now()

		// Build execution request
		execReq := &execution.ExecutionRequest{
			TaskID:            resp.TaskId,
			JobID:             resp.JobId,
			TaskType:          resp.TaskType,
			WorkloadID:        resp.TaskId, // Use task ID as workload ID for now
			Payload:           resp.Payload,
			LeaseID:           resp.LeaseId,
			LeaseExpiresAt:    resp.LeaseExpiresAt,
			CheckpointData:    resp.CheckpointData,
			CheckpointSeq:     resp.CheckpointSequence,
			Timeout:           int64(resp.LeaseExpiresAt - time.Now().UnixMilli()), // Remaining lease time
			MaxRetries:        3, // Default, could be from portable spec
			AttemptNumber:     int32(1), // TODO: get from lease
		}

		// Extract portable task spec if available
		if resp.PortableTaskSpec != nil {
			execReq.PortableTaskSpec = adapter.FromProtoPortableTaskSpec(resp.PortableTaskSpec)
			execReq.WorkloadID = execReq.PortableTaskSpec.WorkloadID
			if execReq.PortableTaskSpec.CheckpointRetry != nil {
				execReq.MaxRetries = execReq.PortableTaskSpec.CheckpointRetry.MaxRetries
			}
		}

		// Execute the task
		result, err := executor.Execute(taskCtx, execReq)

		executionTime := time.Since(startTime).Milliseconds()

		if err != nil {
			if errors.Is(err, context.Canceled) {
				log.Info().Str("task_id", resp.TaskId).Msg("Task cancelled")
				return
			}
			log.Error().
				Err(err).
				Str("task_id", resp.TaskId).
				Str("lease_id", resp.LeaseId).
				Msg("Task execution failed")

			client, clientErr := a.getClient()
			if clientErr != nil {
				return
			}
			_, reportErr := client.ReportTaskFailure(a.authContext(ctx), &v1.ReportTaskFailureRequest{
				WorkerId:     a.config.WorkerID,
				TaskId:       resp.TaskId,
				LeaseId:      resp.LeaseId,
				ErrorMessage: err.Error(),
				Retryable:    isRetryableError(err),
			})
			if reportErr != nil {
				log.Error().Err(reportErr).Str("task_id", resp.TaskId).Msg("Failed to report task failure")
			}
			return
		}

		client, err := a.getClient()
		if err != nil {
			log.Error().Err(err).Str("task_id", resp.TaskId).Msg("No coordinator connection to submit result")
			return
		}
		submitResp, err := client.SubmitResult(a.authContext(ctx), &v1.SubmitResultRequest{
			WorkerId:        a.config.WorkerID,
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          result.Result,
			ExecutionTimeMs: executionTime,
		})
		if err != nil {
			log.Error().Err(err).Str("task_id", resp.TaskId).Msg("Failed to submit result")
			return
		}

		if !submitResp.Accepted {
			log.Warn().
				Str("task_id", resp.TaskId).
				Str("message", submitResp.Message).
				Msg("Result rejected by coordinator")
		} else {
			log.Info().
				Str("task_id", resp.TaskId).
				Int64("execution_time_ms", executionTime).
				Msg("Task completed successfully")
		}
	}()
}

// hasAvailableSlots returns true if the worker has available execution slots.
func (a *Agent) hasAvailableSlots() bool {
	return atomic.LoadInt32(&a.slotsAvailable) > 0
}

// GetActiveTasks returns the currently active tasks.
func (a *Agent) GetActiveTasks() []*ActiveTask {
	a.mu.Lock()
	defer a.mu.Unlock()

	tasks := make([]*ActiveTask, 0, len(a.activeTasks))
	for _, t := range a.activeTasks {
		clone := *t
		tasks = append(tasks, &clone)
	}
	return tasks
}

// GetActiveLeases returns the currently active leases.
func (a *Agent) GetActiveLeases() []*ActiveLease {
	a.mu.Lock()
	defer a.mu.Unlock()

	leases := make([]*ActiveLease, 0, len(a.activeLeases))
	for _, l := range a.activeLeases {
		clone := *l
		leases = append(leases, &clone)
	}
	return leases
}

// RenewLease renews a lease expiration time.
func (a *Agent) RenewLease(leaseID string, newExpiration time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if lease, ok := a.activeLeases[leaseID]; ok {
		lease.ExpiresAt = newExpiration
		lease.RenewedAt = time.Now()
	}
}

// saveCheckpoint sends a checkpoint to the coordinator.
func (a *Agent) saveCheckpoint(ctx context.Context, taskID, leaseID string, sequence int64, version int32, data []byte) error {
	client, err := a.getClient()
	if err != nil {
		return err
	}

	resp, err := client.SaveCheckpoint(a.authContext(ctx), &v1.SaveCheckpointRequest{
		WorkerId: a.config.WorkerID,
		TaskId:   taskID,
		LeaseId:  leaseID,
		Sequence: sequence,
		Version:  version,
		Data:     data,
	})
	if err != nil {
		return err
	}

	if !resp.Accepted {
		return fmt.Errorf("checkpoint rejected: %s", resp.Message)
	}

	// Update local checkpoint sequence
	a.mu.Lock()
	if task, ok := a.activeTasks[taskID]; ok {
		task.CheckpointSeq = sequence
	}
	a.mu.Unlock()

	return nil
}

// isRetryableError determines if an error is retryable.
func isRetryableError(err error) bool {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unsupported") || strings.Contains(message, "invalid") {
		return false
	}
	return true
}

func nextDelay(current time.Duration, multiplier float64, max time.Duration) time.Duration {
	if multiplier < 1 {
		multiplier = 2
	}
	next := time.Duration(float64(current) * multiplier)
	if max <= 0 {
		max = 30 * time.Second
	}
	if next > max {
		next = max
	}
	if next < time.Second {
		next = time.Second
	}
	return next
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		d = time.Millisecond
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
