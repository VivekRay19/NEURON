package coordinator

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/compute/pi"
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

// JobStatus represents the status of a job.
type JobStatus string

const (
	// JobStatusPending is kept for jobs created by older versions. New jobs move
	// straight to JobStatusQueued once their tasks have been persisted.
	JobStatusPending   JobStatus = "PENDING"
	JobStatusQueued    JobStatus = "QUEUED"
	JobStatusRunning   JobStatus = "RUNNING"
	JobStatusCompleted JobStatus = "COMPLETED"
	JobStatusFailed    JobStatus = "FAILED"
	JobStatusCancelled JobStatus = "CANCELLED"
)

// IsTerminal reports whether the job reached a final state.
func (s JobStatus) IsTerminal() bool {
	return s == JobStatusCompleted || s == JobStatusFailed || s == JobStatusCancelled
}

// Job represents a computational job.
type Job struct {
	JobID             string
	JobType           string
	Status            JobStatus
	Priority          int   // Configured priority (0-10)
	EffectivePriority int   // Effective priority with aging
	ShareWeight       int   // Fair-share weight (1-10)
	VirtualRuntime    int64 // Virtual runtime for fair-share scheduling (nanoseconds)
	TotalTasks        int
	CompletedTasks    int
	FailedTasks       int
	Configuration     map[string]any
	Result            map[string]any
	LastError         string
	CreatedAt         time.Time
	CompletedAt       time.Time
	LastScheduledAt   time.Time // When this job was last scheduled a task
	OwnerID           string    // Host user ID who owns this job
	mu                sync.Mutex
}

// Mu returns the job's mutex (for testing).
func (j *Job) Mu() *sync.Mutex {
	return &j.mu
}

// Aggregator aggregates task results into job results.
type Aggregator struct {
	server *Server
	jobs   map[string]*Job
	mu     sync.RWMutex
}

// NewAggregator creates a new aggregator.
func NewAggregator(server *Server) *Aggregator {
	return &Aggregator{
		server: server,
		jobs:   make(map[string]*Job),
	}
}

// AddJob registers a newly created job in memory so it is immediately visible
// through GetJob and GetAllJobs.
func (a *Aggregator) AddJob(job *Job) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if job.CreatedAt.IsZero() {
		job.CreatedAt = time.Now()
	}
	a.jobs[job.JobID] = job
}

// ensureJobLocked returns a job reference, loading it from the database when
// necessary. The caller must hold a.mu for writing.
func (a *Aggregator) ensureJobLocked(jobID string) (*Job, error) {
	if job, ok := a.jobs[jobID]; ok {
		return job, nil
	}
	job, err := a.loadJob(jobID)
	if err != nil {
		return nil, err
	}
	a.jobs[jobID] = job
	return job, nil
}

// MarkJobRunning moves a queued job to RUNNING. It is safe to call for every
// task lease; only the first transition is recorded.
func (a *Aggregator) MarkJobRunning(jobID string) {
	a.mu.Lock()
	job, err := a.ensureJobLocked(jobID)
	a.mu.Unlock()
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("Failed to load job for scheduling")
		return
	}

	job.mu.Lock()
	changed := job.Status == JobStatusQueued || job.Status == JobStatusPending
	if changed {
		job.Status = JobStatusRunning
	}
	job.mu.Unlock()

	if changed {
		if err := a.persistJob(job); err != nil {
			log.Error().Err(err).Str("job_id", jobID).Msg("Failed to persist job running state")
		}
		a.server.RecordActivity("job", "info", fmt.Sprintf("Job %s started", jobID))
	}
}

// OnTaskCompleted is called when a task completes successfully.
func (a *Aggregator) OnTaskCompleted(jobID string, task *Task) {
	a.mu.Lock()
	job, err := a.ensureJobLocked(jobID)
	a.mu.Unlock()
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("Failed to load job for aggregation")
		return
	}

	// Read task counts before taking job.mu. DequeueTask holds the task queue
	// lock while checking job state (queue -> job), so taking the queue lock
	// while holding job.mu (job -> queue) would invert the lock order and
	// deadlock under contention.
	counts := a.taskCounts(jobID)

	job.mu.Lock()
	if job.Status == JobStatusCancelled {
		job.mu.Unlock()
		return
	}

	a.aggregateTaskResult(job, task)
	a.refreshJobCountsLocked(job, counts)
	a.maybeCompleteJobLocked(job)

	job.mu.Unlock()

	if err := a.persistJob(job); err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("Failed to persist job progress")
	}
}

// OnTaskFailed is called when a task fails permanently.
func (a *Aggregator) OnTaskFailed(jobID string, task *Task) {
	a.mu.Lock()
	job, err := a.ensureJobLocked(jobID)
	a.mu.Unlock()
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("Failed to load job for failure aggregation")
		return
	}

	// See OnTaskCompleted: never acquire the task queue lock while holding
	// job.mu.
	counts := a.taskCounts(jobID)

	job.mu.Lock()
	if job.Status == JobStatusCancelled {
		job.mu.Unlock()
		return
	}

	if task != nil && task.LastError != "" {
		job.LastError = task.LastError
	}
	a.refreshJobCountsLocked(job, counts)
	a.maybeCompleteJobLocked(job)

	job.mu.Unlock()

	if err := a.persistJob(job); err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("Failed to persist job failure")
	}
}

// taskCounts returns current task counts for a job without holding job.mu.
func (a *Aggregator) taskCounts(jobID string) TaskCounts {
	if a.server == nil || a.server.taskQueue == nil {
		return TaskCounts{}
	}
	return a.server.taskQueue.GetTaskCounts(jobID)
}

// refreshJobCountsLocked applies task counts to a job. Completed and failed
// counts only move forward, so a concurrent completion that fetched a slightly
// older snapshot cannot roll back progress.
func (a *Aggregator) refreshJobCountsLocked(job *Job, counts TaskCounts) {
	if counts.Completed > job.CompletedTasks {
		job.CompletedTasks = counts.Completed
	}
	if counts.Failed > job.FailedTasks {
		job.FailedTasks = counts.Failed
	}
}

// maybeCompleteJobLocked finalizes a job once every task is terminal.
func (a *Aggregator) maybeCompleteJobLocked(job *Job) {
	if job.Status.IsTerminal() {
		return
	}
	if job.TotalTasks > 0 && job.CompletedTasks+job.FailedTasks < job.TotalTasks {
		if job.Status == JobStatusQueued || job.Status == JobStatusPending {
			// Keep queued state until the first task starts or completes.
		}
		return
	}
	a.completeJobLocked(job)
}

// aggregateTaskResult aggregates a single task result into the job result.
func (a *Aggregator) aggregateTaskResult(job *Job, task *Task) {
	switch job.JobType {
	case "monte_carlo_pi":
		a.aggregateMonteCarloPi(job, task)
	case "mandelbrot":
		a.aggregateMandelbrot(job, task)
	default:
		log.Warn().Str("job_type", job.JobType).Str("task_id", task.TaskID).Msg("No aggregation handler for job type")
	}
}

// aggregateMonteCarloPi aggregates Monte Carlo Pi results.
func (a *Aggregator) aggregateMonteCarloPi(job *Job, task *Task) {
	var result v1.MonteCarloPiResult
	if err := proto.Unmarshal(task.Result, &result); err != nil {
		job.LastError = "invalid Monte Carlo result: " + err.Error()
		log.Error().Err(err).Str("task_id", task.TaskID).Msg("Failed to unmarshal Monte Carlo result")
		return
	}

	totalInside := int64(0)
	totalSamples := int64(0)

	if job.Result != nil {
		// Handle both int64 (in-memory) and float64 (from JSON) types.
		if v, ok := job.Result["total_points_inside"].(int64); ok {
			totalInside = v
		} else if v, ok := job.Result["total_points_inside"].(float64); ok {
			totalInside = int64(v)
		}
		if v, ok := job.Result["total_samples"].(int64); ok {
			totalSamples = v
		} else if v, ok := job.Result["total_samples"].(float64); ok {
			totalSamples = int64(v)
		}
	}

	totalInside += result.PointsInside
	totalSamples += result.TotalSamples

	estimate := pi.EstimatePi(totalInside, totalSamples)
	error := pi.PiError(estimate)

	job.Result = map[string]any{
		"total_points_inside": totalInside,
		"total_samples":       totalSamples,
		"pi_estimate":         estimate,
		"pi_error":            error,
	}
}

// aggregateMandelbrot aggregates Mandelbrot tile results into a complete image.
func (a *Aggregator) aggregateMandelbrot(job *Job, task *Task) {
	var result v1.MandelbrotResult
	if err := proto.Unmarshal(task.Result, &result); err != nil {
		job.LastError = "invalid Mandelbrot result: " + err.Error()
		log.Error().Err(err).Str("task_id", task.TaskID).Msg("Failed to unmarshal Mandelbrot result")
		return
	}

	// Initialize image on first tile
	if job.Result == nil {
		// Get image dimensions from job configuration
		imageWidth := int32(1920)
		if v, ok := job.Configuration["width"].(float64); ok {
			imageWidth = int32(v)
		}
		imageHeight := int32(1080)
		if v, ok := job.Configuration["height"].(float64); ok {
			imageHeight = int32(v)
		}
		tileWidth := int32(256)
		if v, ok := job.Configuration["tile_width"].(float64); ok {
			tileWidth = int32(v)
		}
		tileHeight := int32(256)
		if v, ok := job.Configuration["tile_height"].(float64); ok {
			tileHeight = int32(v)
		}

		job.Result = map[string]any{
			"image_width":  imageWidth,
			"image_height": imageHeight,
			"tile_width":   tileWidth,
			"tile_height":  tileHeight,
			"tiles":        make(map[string][]byte),
		}
	}

	// Store tile data
	tiles := job.Result["tiles"].(map[string][]byte)
	tileKey := fmt.Sprintf("%d,%d", result.TileX, result.TileY)
	tiles[tileKey] = result.PixelData
	job.Result["tiles"] = tiles

	// Track completed tiles
	completedTiles := int32(0)
	if v, ok := job.Result["completed_tiles"].(int32); ok {
		completedTiles = v
	}
	completedTiles++
	job.Result["completed_tiles"] = completedTiles

	// Calculate total tiles expected
	tilesX := int32(0)
	tilesY := int32(0)
	if v, ok := job.Configuration["width"].(float64); ok && v > 0 {
		tilesX = (int32(v) + job.Result["tile_width"].(int32) - 1) / job.Result["tile_width"].(int32)
	}
	if v, ok := job.Configuration["height"].(float64); ok && v > 0 {
		tilesY = (int32(v) + job.Result["tile_height"].(int32) - 1) / job.Result["tile_height"].(int32)
	}
	totalTiles := tilesX * tilesY
	job.Result["total_tiles"] = totalTiles
}

// completeJobLocked finalizes a job based on the terminal task counts.
func (a *Aggregator) completeJobLocked(job *Job) {
	if job.Status.IsTerminal() {
		return
	}

	if job.TotalTasks > 0 && job.CompletedTasks == 0 && job.FailedTasks > 0 {
		job.Status = JobStatusFailed
		if job.LastError == "" {
			job.LastError = "all tasks failed"
		}
	} else {
		job.Status = JobStatusCompleted
	}
	job.CompletedAt = time.Now()

	log.Info().
		Str("job_id", job.JobID).
		Str("job_type", job.JobType).
		Str("status", string(job.Status)).
		Int("completed", job.CompletedTasks).
		Int("failed", job.FailedTasks).
		Int("total", job.TotalTasks).
		Msg("Job finalized")

	if job.Status == JobStatusFailed {
		a.server.RecordActivity("job", "error", fmt.Sprintf("Job %s failed (%d of %d tasks failed)", job.JobID, job.FailedTasks, job.TotalTasks))
	} else {
		a.server.RecordActivity("job", "success", fmt.Sprintf("Job %s completed", job.JobID))
	}
}

// persistJob saves job progress to the database.
func (a *Aggregator) persistJob(job *Job) error {
	job.mu.Lock()
	resultJSON, _ := json.Marshal(job.Result)

	var completedAt any
	if !job.CompletedAt.IsZero() {
		completedAt = job.CompletedAt.UnixMilli()
	}
	var lastScheduledAt any
	if !job.LastScheduledAt.IsZero() {
		lastScheduledAt = job.LastScheduledAt.UnixMilli()
	}
	status := job.Status
	completedTasks := job.CompletedTasks
	failedTasks := job.FailedTasks
	lastError := job.LastError
	shareWeight := job.ShareWeight
	virtualRuntime := job.VirtualRuntime
	effectivePriority := job.EffectivePriority
	jobID := job.JobID
	job.mu.Unlock()

	_, err := a.server.db.Exec(`
		UPDATE jobs SET status=?, completed_tasks=?, failed_tasks=?, result_json=?, last_error=?, completed_at=?,
		                 share_weight=?, virtual_runtime=?, effective_priority=?, last_scheduled_at=?
		WHERE job_id=?
	`, status, completedTasks, failedTasks, string(resultJSON), lastError, completedAt,
		shareWeight, virtualRuntime, effectivePriority, lastScheduledAt, jobID)

	return err
}

// loadJob loads a job from the database.
func (a *Aggregator) loadJob(jobID string) (*Job, error) {
	// Use column names to scan values, working around modernc.org/sqlite column ordering issue
	rows, err := a.server.db.Query(`
		SELECT job_id, job_type, status, priority, total_tasks, completed_tasks, failed_tasks,
		       configuration_json, result_json, last_error, created_at, completed_at,
		       share_weight, virtual_runtime, effective_priority, last_scheduled_at
		FROM jobs WHERE job_id=?
	`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, sql.ErrNoRows
	}

	// Get column names to map values by name
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// Create slice of interfaces for scanning
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := rows.Scan(valuePtrs...); err != nil {
		return nil, err
	}

	// Map values by column name
	colMap := make(map[string]interface{})
	for i, col := range columns {
		colMap[col] = values[i]
	}

	var job Job
	job.JobID = colMap["job_id"].(string)
	job.JobType = colMap["job_type"].(string)
	job.Status = JobStatus(colMap["status"].(string))
	job.Priority = int(colMap["priority"].(int64))
	fmt.Printf("loadJob: jobID=%s, total_tasks raw=%v (type=%T)\n", jobID, colMap["total_tasks"], colMap["total_tasks"])
	job.TotalTasks = int(colMap["total_tasks"].(int64))
	job.CompletedTasks = int(colMap["completed_tasks"].(int64))
	job.FailedTasks = int(colMap["failed_tasks"].(int64))
	fmt.Printf("loadJob: TotalTasks=%d, CompletedTasks=%d, FailedTasks=%d\n", job.TotalTasks, job.CompletedTasks, job.FailedTasks)

	if v, ok := colMap["configuration_json"].([]byte); ok {
		job.Configuration = make(map[string]any)
		_ = json.Unmarshal(v, &job.Configuration)
	}
	if v, ok := colMap["result_json"].([]byte); ok && v != nil {
		job.Result = make(map[string]any)
		_ = json.Unmarshal(v, &job.Result)
	}

	if v, ok := colMap["last_error"].([]byte); ok && v != nil {
		job.LastError = string(v)
	}

	// Handle timestamps that might be int64 or string
	if v, ok := colMap["created_at"].(int64); ok {
		job.CreatedAt = time.UnixMilli(v)
	} else if v, ok := colMap["created_at"].(string); ok {
		if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
			job.CreatedAt = time.UnixMilli(ts)
		}
	}

	if v, ok := colMap["completed_at"].(int64); ok && v != 0 {
		job.CompletedAt = time.UnixMilli(v)
	} else if v, ok := colMap["completed_at"].(string); ok && v != "" {
		if ts, err := strconv.ParseInt(v, 10, 64); err == nil && ts != 0 {
			job.CompletedAt = time.UnixMilli(ts)
		}
	}

	// Handle share_weight, virtual_runtime, effective_priority as int64 or string
	if v, ok := colMap["share_weight"].(int64); ok {
		job.ShareWeight = int(v)
	} else if v, ok := colMap["share_weight"].(string); ok {
		if w, err := strconv.ParseInt(v, 10, 64); err == nil {
			job.ShareWeight = int(w)
		}
	}

	if v, ok := colMap["virtual_runtime"].(int64); ok {
		job.VirtualRuntime = v
	} else if v, ok := colMap["virtual_runtime"].(string); ok {
		if vr, err := strconv.ParseInt(v, 10, 64); err == nil {
			job.VirtualRuntime = vr
		}
	}

	if v, ok := colMap["effective_priority"].(int64); ok {
		job.EffectivePriority = int(v)
	} else if v, ok := colMap["effective_priority"].(string); ok {
		if ep, err := strconv.ParseInt(v, 10, 64); err == nil {
			job.EffectivePriority = int(ep)
		}
	}

	if v, ok := colMap["last_scheduled_at"].(int64); ok && v != 0 {
		job.LastScheduledAt = time.UnixMilli(v)
	} else if v, ok := colMap["last_scheduled_at"].(string); ok && v != "" {
		if ts, err := strconv.ParseInt(v, 10, 64); err == nil && ts != 0 {
			job.LastScheduledAt = time.UnixMilli(ts)
		}
	}

	// Load owner_id (M19)
	if v, ok := colMap["owner_id"].(string); ok {
		job.OwnerID = v
	}

	// Ensure defaults for new fields
	if job.ShareWeight <= 0 {
		job.ShareWeight = 1
	}
	if job.EffectivePriority < 0 {
		job.EffectivePriority = job.Priority
	}

	return &job, nil
}

// GetJob returns a job by ID.
func (a *Aggregator) GetJob(jobID string) (*Job, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	job, err := a.ensureJobLocked(jobID)
	if err != nil {
		return nil, false
	}
	return job, true
}

// GetAllJobs returns all jobs, newest first.
func (a *Aggregator) GetAllJobs() []*Job {
	a.mu.RLock()
	defer a.mu.RUnlock()

	jobs := make([]*Job, 0, len(a.jobs))
	for _, job := range a.jobs {
		jobs = append(jobs, job)
	}
	sort.Slice(jobs, func(i, j int) bool {
		if jobs[i].CreatedAt.Equal(jobs[j].CreatedAt) {
			return jobs[i].JobID > jobs[j].JobID
		}
		return jobs[i].CreatedAt.After(jobs[j].CreatedAt)
	})
	return jobs
}

// LoadJobs loads jobs from the database on startup.
func (a *Aggregator) LoadJobs() error {
	// Get all job IDs first
	rows, err := a.server.db.Query(`SELECT job_id FROM jobs`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var jobIDs []string
	for rows.Next() {
		var jobID string
		if err := rows.Scan(&jobID); err != nil {
			return err
		}
		jobIDs = append(jobIDs, jobID)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, jobID := range jobIDs {
		job, err := a.loadJob(jobID)
		if err != nil {
			return err
		}
		a.jobs[jobID] = job
	}

	return rows.Err()
}

// ReconcileJobs repairs job counters from persisted task states. It is called
// at startup after tasks have been loaded and is safe to run periodically.
// Jobs whose tasks are all terminal are finalized even if the coordinator was
// killed before it could persist completion.
func (a *Aggregator) ReconcileJobs() {
	jobs := a.GetAllJobs()

	for _, job := range jobs {
		// Fetch task counts before locking the job to preserve the
		// queue -> job lock order used by DequeueTask.
		var counts TaskCounts
		if job.TotalTasks > 0 {
			counts = a.taskCounts(job.JobID)
		}

		job.mu.Lock()
		if job.Status == JobStatusCancelled {
			job.mu.Unlock()
			continue
		}
		if job.TotalTasks > 0 {
			job.CompletedTasks = counts.Completed
			job.FailedTasks = counts.Failed
		}
		if !job.Status.IsTerminal() && job.TotalTasks > 0 &&
			job.CompletedTasks+job.FailedTasks >= job.TotalTasks {
			a.completeJobLocked(job)
		}
		job.mu.Unlock()

		if err := a.persistJob(job); err != nil {
			log.Error().Err(err).Str("job_id", job.JobID).Msg("Failed to reconcile job")
		}
	}
}

// CancelJob cancels a job and every task that has not reached a terminal state.
func (a *Aggregator) CancelJob(jobID string) error {
	a.mu.Lock()
	job, err := a.ensureJobLocked(jobID)
	a.mu.Unlock()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("job not found: %s", jobID)
		}
		return err
	}

	job.mu.Lock()
	if job.Status == JobStatusCancelled {
		job.mu.Unlock()
		return nil
	}
	if job.Status == JobStatusCompleted || job.Status == JobStatusFailed {
		job.mu.Unlock()
		return fmt.Errorf("job already finished: %s", jobID)
	}
	job.Status = JobStatusCancelled
	job.CompletedAt = time.Now()
	job.mu.Unlock()

	_, leases := a.server.taskQueue.CancelJobTasks(jobID)
	for _, leaseID := range leases {
		a.server.leaseManager.ReleaseLease(leaseID)
	}

	if err := a.persistJob(job); err != nil {
		return err
	}

	a.server.RecordActivity("job", "warning", fmt.Sprintf("Job %s cancelled", jobID))
	log.Info().Str("job_id", jobID).Msg("Job cancelled")
	return nil
}


