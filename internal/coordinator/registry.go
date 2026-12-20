package coordinator

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	mrand "math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/rs/zerolog/log"
)

// WorkerStatus represents the status of a worker.
type WorkerStatus string

const (
	WorkerStatusOnline  WorkerStatus = "ONLINE"
	WorkerStatusSuspect WorkerStatus = "SUSPECT"
	WorkerStatusOffline WorkerStatus = "OFFLINE"
)

// Worker represents a registered worker.
type Worker struct {
	ID                 string
	Hostname           string
	CPUCores           int32
	MaxConcurrentTasks int32
	Status             WorkerStatus
	LastHeartbeat      time.Time
	availableSlots     atomic.Int32
	// Reservations tracks slots reserved for specific leases.
	// Key = lease ID, value = reserved (true). This prevents double-counting
	// when heartbeats report active tasks that already have reservations.
	Reservations      map[string]bool
	reservedCount     atomic.Int32 // Cached count for fast access
	reservationSeq    atomic.Uint64
	ActiveTaskIDs     map[string]bool
	ActiveLeaseIDs    map[string]bool
	CPUUtilization    float64
	MemoryUtilization float64
	RegisteredAt      time.Time
	// Extended capability fields (from worker registration/heartbeat)
	TotalMemoryBytes       int64
	AvailableMemoryBytes   int64
	TotalDiskBytes         int64
	AvailableDiskBytes     int64
	OS                     string
	Arch                   string
	GPUs                   []*v1.GPUInfo
	SupportedWorkloadTypes []string
	AdapterCapabilities    []*v1.AdapterCapability
	// Runtime capabilities (M19+)
	RuntimeCapabilities []*v1.RuntimeCapability
	// Per-worker credential for authentication (M19+)
	Credential string
	mu                  sync.RWMutex
}

// Mu returns the worker's mutex (for testing).
func (w *Worker) Mu() *sync.RWMutex {
	return &w.mu
}

func (w *Worker) AvailableSlots() int32 {
	return w.availableSlots.Load()
}

func (w *Worker) setAvailableSlots(val int32) {
	w.availableSlots.Store(val)
}

func (w *Worker) ReservedSlots() int32 {
	return w.reservedCount.Load()
}

func (w *Worker) setReservedCount(val int32) {
	w.reservedCount.Store(val)
}

func (w *Worker) ReserveLease(leaseID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Reservations == nil {
		w.Reservations = make(map[string]bool)
	}
	if w.Reservations[leaseID] {
		return false // Already reserved
	}
	w.Reservations[leaseID] = true
	w.reservedCount.Add(1)
	return true
}

func (w *Worker) ReleaseLease(leaseID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Reservations == nil {
		return
	}
	if w.Reservations[leaseID] {
		delete(w.Reservations, leaseID)
		w.reservedCount.Add(-1)
		if w.reservedCount.Load() < 0 {
			w.reservedCount.Store(0)
		}
	}
}

// ReserveAnonymous reserves a slot without a specific lease ID.
// Used for pre-reservation before the lease is created.
// Returns a temporary reservation ID that should be converted via ConvertReservation.
func (w *Worker) ReserveAnonymous() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Status != WorkerStatusOnline {
		return "", false
	}

	capacity := workerAvailableSlotsUnlocked(w) - workerReservedCountUnlocked(w)
	if capacity <= 0 {
		return "", false
	}

	// Use a monotonic per-worker sequence. Timestamp-based IDs can collide
	// when concurrent lease requests arrive within the clock resolution,
	// which previously left tasks stuck in LEASED when the second
	// reservation overwrote the first.
	tempID := fmt.Sprintf("anon-%d", w.reservationSeq.Add(1))
	if w.Reservations == nil {
		w.Reservations = make(map[string]bool)
	}
	w.Reservations[tempID] = true
	w.reservedCount.Add(1)
	return tempID, true
}

// ConvertReservation converts an anonymous reservation to a lease-specific one.
func (w *Worker) ConvertReservation(anonID, leaseID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Reservations == nil {
		return false
	}
	if !w.Reservations[anonID] {
		return false // Anonymous reservation not found
	}
	if w.Reservations[leaseID] {
		// Lease ID already reserved (shouldn't happen)
		delete(w.Reservations, anonID)
		w.reservedCount.Add(-1)
		return true
	}
	delete(w.Reservations, anonID)
	w.Reservations[leaseID] = true
	// reservedCount stays the same
	return true
}

// ReleaseAnonymous releases an anonymous reservation (e.g., on dequeue failure).
func (w *Worker) ReleaseAnonymous(anonID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Reservations == nil {
		return
	}
	if w.Reservations[anonID] {
		delete(w.Reservations, anonID)
		w.reservedCount.Add(-1)
		if w.reservedCount.Load() < 0 {
			w.reservedCount.Store(0)
		}
	}
}

// workerAvailableSlotsUnlocked returns available slots without locking.
// Caller must hold w.mu.
func workerAvailableSlotsUnlocked(w *Worker) int32 {
	return w.availableSlots.Load()
}

// workerReservedCountUnlocked returns reserved count without locking.
// Caller must hold w.mu.
func workerReservedCountUnlocked(w *Worker) int32 {
	return w.reservedCount.Load()
}

func (w *Worker) GetReservedLeaseIDs() []string {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if w.Reservations == nil {
		return nil
	}
	leases := make([]string, 0, len(w.Reservations))
	for id := range w.Reservations {
		leases = append(leases, id)
	}
	return leases
}

func (w *Worker) HasLeaseReservation(leaseID string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if w.Reservations == nil {
		return false
	}
	return w.Reservations[leaseID]
}

func (w *Worker) ReconcileReservations(activeLeaseIDs map[string]bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.reconcileReservationsLocked(activeLeaseIDs)
}

// reconcileReservationsLocked reconciles reservations assuming the caller already holds w.mu.Lock().
func (w *Worker) reconcileReservationsLocked(activeLeaseIDs map[string]bool) {
	if w.Reservations == nil {
		w.Reservations = make(map[string]bool)
	}

	// Remove reservations for leases no longer active
	for leaseID := range w.Reservations {
		if !activeLeaseIDs[leaseID] {
			delete(w.Reservations, leaseID)
			w.reservedCount.Add(-1)
			if w.reservedCount.Load() < 0 {
				w.reservedCount.Store(0)
			}
		}
	}

	// Note: We don't add new reservations here - they're created by ReserveSlot
	// when a task is leased. The heartbeat just reports what's active.
}

// generateWorkerCredential generates a cryptographically random credential for a worker.
func generateWorkerCredential() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based if crypto/rand fails
		return fmt.Sprintf("worker-%d-%s", time.Now().UnixNano(), randomCredentialString(16))
	}
	return hex.EncodeToString(bytes)
}

func randomCredentialString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[mrand.Int64()%int64(len(letters))]
	}
	return string(b)
}

// WorkerRegistry manages worker registration and health monitoring.
type WorkerRegistry struct {
	workers map[string]*Worker
	mu      sync.RWMutex
	server  *Server
}

// NewWorkerRegistry creates a new worker registry.
func NewWorkerRegistry(server *Server) *WorkerRegistry {
	return &WorkerRegistry{
		workers: make(map[string]*Worker),
		server:  server,
	}
}

// RegisterWorker registers a new worker or updates an existing one.
func (r *WorkerRegistry) RegisterWorker(ctx context.Context, req *v1.RegisterWorkerRequest) (*v1.RegisterWorkerResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify auth token
	if !secureTokenEqual(req.AuthToken, r.server.config.AuthToken) {
		log.Warn().Str("worker_id", req.WorkerId).Msg("Invalid auth token")
		return &v1.RegisterWorkerResponse{
			Success: false,
			Message: "Invalid authentication token",
		}, nil
	}

	worker, exists := r.workers[req.WorkerId]
	now := time.Now()

	if !exists {
		fmt.Printf("RegisterWorker: worker=%s max_concurrent_tasks=%d available_slots=%d\n", req.WorkerId, req.MaxConcurrentTasks, req.MaxConcurrentTasks)
		// Generate per-worker credential
		credential := generateWorkerCredential()
		worker = &Worker{
			ID:                     req.WorkerId,
			Hostname:               req.Hostname,
			CPUCores:               req.CpuCores,
			MaxConcurrentTasks:     req.MaxConcurrentTasks,
			Status:                 WorkerStatusOnline,
			availableSlots:         atomic.Int32{},
			reservedCount:          atomic.Int32{},
			Reservations:           make(map[string]bool),
			ActiveTaskIDs:          make(map[string]bool),
			ActiveLeaseIDs:         make(map[string]bool),
			RegisteredAt:           now,
			LastHeartbeat:          now,
			TotalMemoryBytes:       req.TotalMemoryBytes,
			AvailableMemoryBytes:   req.TotalMemoryBytes,
			TotalDiskBytes:         req.TotalDiskBytes,
			AvailableDiskBytes:     req.TotalDiskBytes,
			OS:                     req.Os,
			Arch:                   req.Arch,
			GPUs:                   req.Gpus,
			SupportedWorkloadTypes: req.SupportedWorkloadTypes,
			AdapterCapabilities:    req.AdapterCapabilities,
			RuntimeCapabilities:    req.RuntimeCapabilities,
			Credential:             credential,
		}
		worker.availableSlots.Store(req.MaxConcurrentTasks)
		fmt.Printf("RegisterWorker: worker=%s created with AvailableSlots=%d\n", req.WorkerId, req.MaxConcurrentTasks)
		r.workers[req.WorkerId] = worker

		// Persist to database
		if err := r.persistWorker(worker); err != nil {
			log.Error().Err(err).Str("worker_id", req.WorkerId).Msg("Failed to persist worker")
		}

		log.Info().
			Str("worker_id", req.WorkerId).
			Str("hostname", req.Hostname).
			Int32("cpu_cores", req.CpuCores).
			Int32("slots", req.MaxConcurrentTasks).
			Int64("memory_bytes", req.TotalMemoryBytes).
			Int64("disk_bytes", req.TotalDiskBytes).
			Str("os", req.Os).
			Str("arch", req.Arch).
			Msg("Worker registered")
	} else {
		// Update existing worker. Preserve active task/lease tracking so a
		// reconnecting worker does not lose tasks it is still executing.
		worker.mu.Lock()
		worker.Hostname = req.Hostname
		worker.CPUCores = req.CpuCores
		worker.MaxConcurrentTasks = req.MaxConcurrentTasks
		worker.Status = WorkerStatusOnline
		worker.setAvailableSlots(req.MaxConcurrentTasks - int32(len(worker.ActiveTaskIDs)))
		if worker.AvailableSlots() < 0 {
			worker.setAvailableSlots(0)
		}
		worker.LastHeartbeat = now
		// Update capability fields
		if req.TotalMemoryBytes > 0 {
			worker.TotalMemoryBytes = req.TotalMemoryBytes
			worker.AvailableMemoryBytes = req.TotalMemoryBytes
		}
		if req.TotalDiskBytes > 0 {
			worker.TotalDiskBytes = req.TotalDiskBytes
			worker.AvailableDiskBytes = req.TotalDiskBytes
		}
		if req.Os != "" {
			worker.OS = req.Os
		}
		if req.Arch != "" {
			worker.Arch = req.Arch
		}
		if len(req.Gpus) > 0 {
			worker.GPUs = req.Gpus
		}
		if len(req.SupportedWorkloadTypes) > 0 {
			worker.SupportedWorkloadTypes = req.SupportedWorkloadTypes
		}
		if len(req.AdapterCapabilities) > 0 {
			worker.AdapterCapabilities = req.AdapterCapabilities
		}
		// Update runtime capabilities (M19+)
		if len(req.RuntimeCapabilities) > 0 {
			worker.RuntimeCapabilities = req.RuntimeCapabilities
		}
		worker.mu.Unlock()

		if err := r.updateWorker(worker); err != nil {
			log.Error().Err(err).Str("worker_id", req.WorkerId).Msg("Failed to update worker")
		}

		log.Info().Str("worker_id", req.WorkerId).Msg("Worker re-registered")
	}

	// Notify scheduler of new worker
	r.server.scheduler.OnWorkerAvailable(worker)
	r.server.RecordActivity("worker", "info", fmt.Sprintf("Worker %s joined the cluster", req.WorkerId))

	return &v1.RegisterWorkerResponse{
		Success:    true,
		Message:    "Registration successful",
		WorkerId:   req.WorkerId,
		Credential: worker.Credential,
	}, nil
}

// Heartbeat processes a worker heartbeat.
func (r *WorkerRegistry) Heartbeat(ctx context.Context, req *v1.HeartbeatRequest) (*v1.HeartbeatResponse, error) {
	r.mu.RLock()
	worker, exists := r.workers[req.WorkerId]
	r.mu.RUnlock()

	if !exists {
		return &v1.HeartbeatResponse{
			Success:      false,
			RetryDelayMs: 1000,
			ServerTime:   time.Now().UnixMilli(),
		}, nil
	}

	worker.mu.Lock()
	worker.LastHeartbeat = time.Now()
	worker.Status = WorkerStatusOnline
	// AvailableSlots is the total capacity reported by the worker.
	// This should already account for actively running tasks.
	// The coordinator's Reservations map tracks leases that have been
	// granted but not yet reported in a heartbeat (in-flight leases).
	worker.setAvailableSlots(req.AvailableSlots)
	worker.CPUUtilization = req.CpuUtilization
	worker.MemoryUtilization = req.MemoryUtilization

	// Update available memory/disk from heartbeat if provided
	if req.AvailableMemoryBytes > 0 {
		worker.AvailableMemoryBytes = req.AvailableMemoryBytes
	}
	if req.AvailableDiskBytes > 0 {
		worker.AvailableDiskBytes = req.AvailableDiskBytes
	}
	// Update GPU info if provided
	if len(req.Gpus) > 0 {
		worker.GPUs = req.Gpus
	}
	// Update adapter capabilities if provided
	if len(req.AdapterCapabilities) > 0 {
		worker.AdapterCapabilities = req.AdapterCapabilities
	}
	// Update runtime capabilities if provided (M19+)
	if len(req.RuntimeCapabilities) > 0 {
		worker.RuntimeCapabilities = req.RuntimeCapabilities
	}

	// Update active tasks and leases
	worker.ActiveTaskIDs = make(map[string]bool, len(req.ActiveTaskIds))
	for _, id := range req.ActiveTaskIds {
		worker.ActiveTaskIDs[id] = true
	}

	worker.ActiveLeaseIDs = make(map[string]bool, len(req.ActiveLeaseIds))
	for _, id := range req.ActiveLeaseIds {
		worker.ActiveLeaseIDs[id] = true
	}
	activeLeases := make(map[string]bool, len(worker.ActiveLeaseIDs))
	for id := range worker.ActiveLeaseIDs {
		activeLeases[id] = true
	}

	// Reconcile reservations with active leases reported by worker.
	// This removes reservations for leases that the worker has confirmed
	// are active (now counted in AvailableSlots), preventing double-counting.
	worker.reconcileReservationsLocked(activeLeases)

	worker.mu.Unlock()

	// Update worker in database
	if err := r.updateWorker(worker); err != nil {
		log.Error().Err(err).Str("worker_id", req.WorkerId).Msg("Failed to update worker heartbeat")
	}

	// Extend the leases for tasks the worker is still executing. Long-running
	// tasks therefore do not lose their lease between heartbeats.
	renewedLeases, renewalErrors := r.server.leaseManager.RenewWorkerLeases(req.WorkerId, activeLeases, r.server.config.LeaseDuration)

	// Check for expired leases
	var rejectedLeases []string
	r.server.leaseManager.CheckWorkerLeases(req.WorkerId, activeLeases, &rejectedLeases)

	// Add renewal errors to rejected leases
	rejectedLeases = append(rejectedLeases, renewalErrors...)

	// Build renewed lease info for response
	var renewedLeaseInfos []*v1.LeaseRenewal
	for _, rl := range renewedLeases {
		renewedLeaseInfos = append(renewedLeaseInfos, &v1.LeaseRenewal{
			LeaseId:      rl.LeaseID,
			NewExpiresAt: rl.NewExpiresAt.UnixMilli(),
		})
	}

	return &v1.HeartbeatResponse{
		Success:          true,
		RejectedLeaseIds: rejectedLeases,
		ServerTime:       time.Now().UnixMilli(),
		RetryDelayMs:     0,
		RenewedLeases:    renewedLeaseInfos,
	}, nil
}

// UnregisterWorker gracefully unregisters a worker.
func (r *WorkerRegistry) UnregisterWorker(ctx context.Context, req *v1.UnregisterWorkerRequest) (*v1.UnregisterWorkerResponse, error) {
	r.mu.Lock()

	worker, exists := r.workers[req.WorkerId]
	if !exists {
		r.mu.Unlock()
		return &v1.UnregisterWorkerResponse{
			Success: false,
			Message: "Worker not found",
		}, nil
	}

	worker.mu.Lock()
	// Mark active tasks as needing recovery
	for _, taskID := range req.GetActiveTaskIds() {
		worker.ActiveTaskIDs[taskID] = true
	}
	for _, leaseID := range req.GetActiveLeaseIds() {
		worker.ActiveLeaseIDs[leaseID] = true
	}
	worker.setAvailableSlots(0)
	activeTaskIDs := req.ActiveTaskIds
	activeLeaseIDs := req.ActiveLeaseIds
	worker.mu.Unlock()

	// Update in database
	if err := r.updateWorker(worker); err != nil {
		log.Error().Err(err).Str("worker_id", req.WorkerId).Msg("Failed to update worker on unregister")
	}

	// Remove from registry BEFORE calling scheduler to avoid lock ordering issues
	delete(r.workers, req.WorkerId)
	r.mu.Unlock()

	// Notify scheduler to handle task recovery (without holding registry lock)
	r.server.scheduler.OnWorkerUnregistered(req.WorkerId, activeTaskIDs, activeLeaseIDs)

	r.server.RecordActivity("worker", "warning", fmt.Sprintf("Worker %s left the cluster", req.WorkerId))
	log.Info().Str("worker_id", req.WorkerId).Msg("Worker unregistered")

	return &v1.UnregisterWorkerResponse{
		Success: true,
		Message: "Unregistered successfully",
	}, nil
}

// GetWorker returns a worker by ID.
func (r *WorkerRegistry) GetWorker(workerID string) (*Worker, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	worker, ok := r.workers[workerID]
	return worker, ok
}

// GetWorkerIDByCredential returns the worker ID for a given credential.
func (r *WorkerRegistry) GetWorkerIDByCredential(credential string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for id, worker := range r.workers {
		worker.mu.RLock()
		if worker.Credential == credential {
			worker.mu.RUnlock()
			return id, true
		}
		worker.mu.RUnlock()
	}
	return "", false
}

// GetAllWorkers returns all workers.
func (r *WorkerRegistry) GetAllWorkers() []*Worker {
	r.mu.RLock()
	defer r.mu.RUnlock()

	workers := make([]*Worker, 0, len(r.workers))
	for _, w := range r.workers {
		workers = append(workers, w)
	}
	return workers
}

// GetOnlineWorkers returns all online workers.
func (r *WorkerRegistry) GetOnlineWorkers() []*Worker {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var workers []*Worker
	for _, w := range r.workers {
		w.mu.RLock()
		if w.Status == WorkerStatusOnline {
			workers = append(workers, w)
		}
		w.mu.RUnlock()
	}
	return workers
}

// GetWorkerStatus returns the status of a worker.
func (r *WorkerRegistry) GetWorkerStatus(workerID string) (WorkerStatus, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	worker, ok := r.workers[workerID]
	if !ok {
		return WorkerStatusOffline, false
	}

	worker.mu.RLock()
	defer worker.mu.RUnlock()
	return worker.Status, true
}

// UpdateWorkerStatus updates a worker's status.
func (r *WorkerRegistry) UpdateWorkerStatus(workerID string, status WorkerStatus) error {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	worker.mu.Lock()
	worker.Status = status
	worker.mu.Unlock()

	return r.updateWorker(worker)
}

// ReserveAnonymous reserves a slot without a specific lease ID.
// Returns a temporary reservation ID that should be converted via ConvertReservation.
func (r *WorkerRegistry) ReserveAnonymous(workerID string) (string, bool) {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return "", false
	}

	return worker.ReserveAnonymous()
}

// ConvertReservation converts an anonymous reservation to a lease-specific one.
func (r *WorkerRegistry) ConvertReservation(workerID, anonID, leaseID string) bool {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return false
	}

	return worker.ConvertReservation(anonID, leaseID)
}

// ReleaseAnonymous releases an anonymous reservation.
func (r *WorkerRegistry) ReleaseAnonymous(workerID, anonID string) {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return
	}

	worker.ReleaseAnonymous(anonID)
}

// ReleaseLease releases a lease-specific reservation.
func (r *WorkerRegistry) ReleaseLease(workerID, leaseID string) {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return
	}

	worker.ReleaseLease(leaseID)
}

func (r *WorkerRegistry) GetAvailableCapacity(workerID string) int32 {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return 0
	}

	worker.mu.RLock()
	defer worker.mu.RUnlock()

	capacity := worker.AvailableSlots() - worker.ReservedSlots()
	if capacity < 0 {
		return 0
	}
	return capacity
}

// ClearReservedSlots clears all reserved slots for a worker (used on unregister).
func (r *WorkerRegistry) ClearReservedSlots(workerID string) {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return
	}

	worker.mu.Lock()
	defer worker.mu.Unlock()

	if worker.Reservations != nil {
		worker.Reservations = make(map[string]bool)
	}
	worker.setReservedCount(0)
}

// ReconcileWorkerReservations reconciles the worker's reservations with the active leases
// reported in the heartbeat. This prevents double-counting when the heartbeat already
// accounts for active tasks in AvailableSlots.
func (r *WorkerRegistry) ReconcileWorkerReservations(workerID string, activeLeaseIDs map[string]bool) {
	r.mu.RLock()
	worker, ok := r.workers[workerID]
	r.mu.RUnlock()

	if !ok {
		return
	}

	worker.ReconcileReservations(activeLeaseIDs)
}

// persistWorker saves a new worker to the database.
func (r *WorkerRegistry) persistWorker(w *Worker) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	runtimeCapsJSON := ""
	if len(w.RuntimeCapabilities) > 0 {
		if data, err := json.Marshal(w.RuntimeCapabilities); err == nil {
			runtimeCapsJSON = string(data)
		}
	}

	_, err := r.server.db.Exec(`
		INSERT OR REPLACE INTO workers (worker_id, hostname, cpu_cores, max_concurrent_tasks, status, last_heartbeat, created_at, total_memory_bytes, total_disk_bytes, os, arch, runtime_capabilities)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, w.ID, w.Hostname, w.CPUCores, w.MaxConcurrentTasks, w.Status, w.LastHeartbeat.UnixMilli(), w.RegisteredAt.UnixMilli(),
		w.TotalMemoryBytes, w.TotalDiskBytes, w.OS, w.Arch, runtimeCapsJSON)

	return err
}

// updateWorker updates an existing worker in the database.
func (r *WorkerRegistry) updateWorker(w *Worker) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	runtimeCapsJSON := ""
	if len(w.RuntimeCapabilities) > 0 {
		if data, err := json.Marshal(w.RuntimeCapabilities); err == nil {
			runtimeCapsJSON = string(data)
		}
	}

	_, err := r.server.db.Exec(`
		UPDATE workers SET hostname=?, cpu_cores=?, max_concurrent_tasks=?, status=?, last_heartbeat=?, total_memory_bytes=?, total_disk_bytes=?, os=?, arch=?, runtime_capabilities=? WHERE worker_id=?
	`, w.Hostname, w.CPUCores, w.MaxConcurrentTasks, w.Status, w.LastHeartbeat.UnixMilli(), w.TotalMemoryBytes, w.TotalDiskBytes, w.OS, w.Arch, runtimeCapsJSON, w.ID)

	return err
}

// LoadWorkers loads workers from the database on startup.
func (r *WorkerRegistry) LoadWorkers() error {
	rows, err := r.server.db.Query(`
		SELECT worker_id, hostname, cpu_cores, max_concurrent_tasks, status, last_heartbeat, created_at, total_memory_bytes, total_disk_bytes, os, arch, runtime_capabilities
		FROM workers
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var w Worker
		var status string
		var lastHeartbeat, createdAt int64
		var totalMemoryBytes, totalDiskBytes int64
		var os, arch string
		var runtimeCapsJSON sql.NullString

		if err := rows.Scan(&w.ID, &w.Hostname, &w.CPUCores, &w.MaxConcurrentTasks, &status, &lastHeartbeat, &createdAt, &totalMemoryBytes, &totalDiskBytes, &os, &arch, &runtimeCapsJSON); err != nil {
			return err
		}

		w.Status = WorkerStatus(status)
		w.LastHeartbeat = time.UnixMilli(lastHeartbeat)
		w.RegisteredAt = time.UnixMilli(createdAt)
		w.ActiveTaskIDs = make(map[string]bool)
		w.ActiveLeaseIDs = make(map[string]bool)
		w.setAvailableSlots(w.MaxConcurrentTasks)
		w.TotalMemoryBytes = totalMemoryBytes
		w.AvailableMemoryBytes = totalMemoryBytes
		w.TotalDiskBytes = totalDiskBytes
		w.AvailableDiskBytes = totalDiskBytes
		w.OS = os
		w.Arch = arch

		// Load runtime capabilities (M19+)
		if runtimeCapsJSON.Valid && runtimeCapsJSON.String != "" {
			var caps []*v1.RuntimeCapability
			if err := json.Unmarshal([]byte(runtimeCapsJSON.String), &caps); err == nil {
				w.RuntimeCapabilities = caps
			}
		}

		// Mark as offline on startup
		w.Status = WorkerStatusOffline

		r.workers[w.ID] = &w
	}

	return rows.Err()
}


