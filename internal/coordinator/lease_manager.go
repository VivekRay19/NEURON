package coordinator

import (
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Lease represents a task lease.
type Lease struct {
	LeaseID   string
	TaskID    string
	JobID     string
	WorkerID  string
	ExpiresAt time.Time
	Attempt   int
	TaskType  string
	Payload   []byte
	CreatedAt time.Time
}

// LeaseManager manages task leases.
type LeaseManager struct {
	leases       map[string]*Lease
	workerLeases map[string]map[string]bool // workerID -> leaseIDs
	mu           sync.RWMutex
	server       *Server
}

// NewLeaseManager creates a new lease manager.
func NewLeaseManager(server *Server) *LeaseManager {
	return &LeaseManager{
		leases:       make(map[string]*Lease),
		workerLeases: make(map[string]map[string]bool),
		server:       server,
	}
}

// CreateLease creates a new lease for a task. Returns nil if persistence fails.
func (m *LeaseManager) CreateLease(taskID, jobID, workerID, taskType string, payload []byte, attempt int, leaseDuration time.Duration) *Lease {
	now := time.Now()
	lease := &Lease{
		LeaseID:   generateLeaseID(),
		TaskID:    taskID,
		JobID:     jobID,
		WorkerID:  workerID,
		ExpiresAt: now.Add(leaseDuration),
		Attempt:   attempt,
		TaskType:  taskType,
		Payload:   payload,
		CreatedAt: now,
	}

	m.mu.Lock()
	m.leases[lease.LeaseID] = lease
	if m.workerLeases[workerID] == nil {
		m.workerLeases[workerID] = make(map[string]bool)
	}
	m.workerLeases[workerID][lease.LeaseID] = true
	m.mu.Unlock()

	// Persist lease to database - fail if persistence fails
	if err := m.persistLease(lease); err != nil {
		log.Error().Err(err).Str("lease_id", lease.LeaseID).Str("task_id", taskID).Msg("Failed to persist lease, rolling back")
		m.mu.Lock()
		delete(m.leases, lease.LeaseID)
		if m.workerLeases[workerID] != nil {
			delete(m.workerLeases[workerID], lease.LeaseID)
		}
		m.mu.Unlock()
		return nil
	}

	log.Debug().
		Str("lease_id", lease.LeaseID).
		Str("task_id", taskID).
		Str("worker_id", workerID).
		Msg("Lease created and persisted")

	return lease
}

// GetLease returns a copy of a lease by ID.
func (m *LeaseManager) GetLease(leaseID string) (*Lease, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	lease, ok := m.leases[leaseID]
	if !ok {
		return nil, false
	}
	return copyLease(lease), true
}

// GetLeaseByTask returns the active lease for a task, if any.
func (m *LeaseManager) GetLeaseByTask(taskID string) (*Lease, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, lease := range m.leases {
		if lease.TaskID == taskID && time.Now().Before(lease.ExpiresAt) {
			return copyLease(lease), true
		}
	}
	return nil, false
}

// ValidateLease checks if a lease is valid for the given worker.
func (m *LeaseManager) ValidateLease(leaseID, workerID string) (*Lease, error) {
	m.mu.RLock()
	lease, ok := m.leases[leaseID]
	if !ok {
		m.mu.RUnlock()
		return nil, fmt.Errorf("lease not found: %s", leaseID)
	}
	snapshot := copyLease(lease)
	m.mu.RUnlock()

	lease = snapshot

	if lease.WorkerID != workerID {
		return nil, fmt.Errorf("lease belongs to different worker")
	}

	if time.Now().After(lease.ExpiresAt) {
		return nil, fmt.Errorf("lease expired")
	}

	return lease, nil
}

// RenewLease renews a lease for the given duration.
func (m *LeaseManager) RenewLease(leaseID string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lease, ok := m.leases[leaseID]
	if !ok {
		return fmt.Errorf("lease not found: %s", leaseID)
	}

	// Don't renew expired leases
	if time.Now().After(lease.ExpiresAt) {
		return fmt.Errorf("lease expired: %s", leaseID)
	}

	lease.ExpiresAt = time.Now().Add(duration)

	// Update in database
	return m.updateLeaseExpiration(lease)
}

// ReleaseLease releases a lease (on successful completion or explicit release).
func (m *LeaseManager) ReleaseLease(leaseID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	lease, ok := m.leases[leaseID]
	if !ok {
		return
	}

	delete(m.leases, leaseID)
	if m.workerLeases[lease.WorkerID] != nil {
		delete(m.workerLeases[lease.WorkerID], leaseID)
	}

	// Update task status in database
	m.releaseLeaseInDB(lease)
}

// CheckWorkerLeases checks all leases for a worker and returns expired ones.
func (m *LeaseManager) CheckWorkerLeases(workerID string, activeLeaseIDs map[string]bool, rejectedLeases *[]string) {
	m.mu.RLock()
	workerLeases := m.workerLeases[workerID]
	m.mu.RUnlock()

	if workerLeases == nil {
		return
	}

	now := time.Now()
	for leaseID := range workerLeases {
		// If lease is not in active leases from heartbeat, it might be expired
		if !activeLeaseIDs[leaseID] {
			m.mu.RLock()
			lease := m.leases[leaseID]
			m.mu.RUnlock()

			if lease != nil && now.After(lease.ExpiresAt) {
				*rejectedLeases = append(*rejectedLeases, leaseID)
				log.Warn().
					Str("lease_id", leaseID).
					Str("worker_id", workerID).
					Msg("Lease expired, will be rejected")
			}
		}
	}
}

// GetWorkerLeases returns all active lease IDs for a worker.
func (m *LeaseManager) GetWorkerLeases(workerID string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	workerLeases := m.workerLeases[workerID]
	if workerLeases == nil {
		return nil
	}

	leases := make([]string, 0, len(workerLeases))
	for leaseID := range workerLeases {
		leases = append(leases, leaseID)
	}
	return leases
}

// GetLeasesForWorker returns all active leases for a worker with full lease details.
func (m *LeaseManager) GetLeasesForWorker(workerID string) []*Lease {
	m.mu.RLock()
	defer m.mu.RUnlock()

	workerLeases := m.workerLeases[workerID]
	if workerLeases == nil {
		return nil
	}

	now := time.Now()
	var leases []*Lease
	for leaseID := range workerLeases {
		lease, ok := m.leases[leaseID]
		if !ok {
			continue
		}
		// Only return active (non-expired) leases
		if now.Before(lease.ExpiresAt) {
			leases = append(leases, copyLease(lease))
		}
	}
	return leases
}

// GetExpiredLeases returns all expired leases.
func (m *LeaseManager) GetExpiredLeases() []*Lease {
	m.mu.RLock()
	defer m.mu.RUnlock()

	now := time.Now()
	var expired []*Lease
	for _, lease := range m.leases {
		if now.After(lease.ExpiresAt) {
			expired = append(expired, copyLease(lease))
		}
	}
	return expired
}

// ExpireWorkerLeases immediately removes every lease owned by a worker and
// marks the corresponding tasks as queued. It is used when a worker is declared
// offline so tasks do not have to wait for the full lease timeout.
func (m *LeaseManager) ExpireWorkerLeases(workerID string) []*Lease {
	m.mu.Lock()
	defer m.mu.Unlock()

	var expired []*Lease
	for leaseID := range m.workerLeases[workerID] {
		lease, ok := m.leases[leaseID]
		if !ok {
			continue
		}
		expired = append(expired, copyLease(lease))
		delete(m.leases, leaseID)
		delete(m.workerLeases[workerID], leaseID)
		_ = m.expireLeaseInDB(lease)
	}
	if len(m.workerLeases[workerID]) == 0 {
		delete(m.workerLeases, workerID)
	}
	return expired
}

// RenewedLeaseInfo holds information about a renewed lease.
type RenewedLeaseInfo struct {
	LeaseID      string
	NewExpiresAt time.Time
}

// RenewWorkerLeases extends the leases a worker reported in its heartbeat.
// Returns renewed lease info and any errors.
func (m *LeaseManager) RenewWorkerLeases(workerID string, activeLeaseIDs map[string]bool, duration time.Duration) ([]RenewedLeaseInfo, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	var renewed []RenewedLeaseInfo
	var errors []string

	for leaseID := range activeLeaseIDs {
		lease, ok := m.leases[leaseID]
		if !ok || lease.WorkerID != workerID {
			continue
		}

		// Don't renew expired leases
		if now.After(lease.ExpiresAt) {
			errors = append(errors, leaseID)
			continue
		}

		lease.ExpiresAt = now.Add(duration)
		if err := m.updateLeaseExpiration(lease); err != nil {
			log.Error().Err(err).Str("lease_id", leaseID).Msg("Failed to persist lease renewal")
			errors = append(errors, leaseID)
			continue
		}

		renewed = append(renewed, RenewedLeaseInfo{
			LeaseID:      leaseID,
			NewExpiresAt: lease.ExpiresAt,
		})
	}

	return renewed, errors
}

// copyLease returns a deep-enough copy for safe reads outside the lock.
func copyLease(lease *Lease) *Lease {
	if lease == nil {
		return nil
	}
	clone := *lease
	if lease.Payload != nil {
		clone.Payload = append([]byte(nil), lease.Payload...)
	}
	return &clone
}

// RecoverExpiredLeases recovers all expired leases by requeueing their tasks.
func (m *LeaseManager) RecoverExpiredLeases() []*Lease {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	var expired []*Lease
	for leaseID, lease := range m.leases {
		if now.After(lease.ExpiresAt) {
			log.Warn().
				Str("lease_id", lease.LeaseID).
				Str("task_id", lease.TaskID).
				Str("worker_id", lease.WorkerID).
				Msg("Recovered expired lease, requeueing task")
			expired = append(expired, lease)
			delete(m.leases, leaseID)
			if m.workerLeases[lease.WorkerID] != nil {
				delete(m.workerLeases[lease.WorkerID], leaseID)
			}
			// Mark lease as expired in database
			m.expireLeaseInDB(lease)
		}
	}
	return expired
}

// LoadLeases loads active leases from the database on startup.
func (m *LeaseManager) LoadLeases() error {
	rows, err := m.server.db.Query(`
		SELECT t.task_id, t.job_id, t.assigned_worker, t.lease_id, t.lease_expires_at, t.attempt, t.task_type, t.payload_json, t.created_at
		FROM tasks t
		WHERE t.status = 'LEASED' AND t.lease_id IS NOT NULL
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	// Repairing expired leases requires writing to the same single-connection
	// SQLite database, so updates are deferred until the result set is closed.
	var expired []*Lease

	for rows.Next() {
		var lease Lease
		var leaseExpiresAt int64
		var createdAt int64
		var workerID, leaseID, taskType, payloadJSON string

		if err := rows.Scan(&lease.TaskID, &lease.JobID, &workerID, &leaseID, &leaseExpiresAt, &lease.Attempt, &taskType, &payloadJSON, &createdAt); err != nil {
			return err
		}

		lease.LeaseID = leaseID
		lease.WorkerID = workerID
		lease.ExpiresAt = time.UnixMilli(leaseExpiresAt)
		lease.TaskType = taskType
		lease.Payload = []byte(payloadJSON)
		lease.CreatedAt = time.UnixMilli(createdAt)

		// Check if lease is already expired
		if time.Now().After(lease.ExpiresAt) {
			log.Info().
				Str("lease_id", lease.LeaseID).
				Str("task_id", lease.TaskID).
				Msg("Found expired lease on startup, will recover")
			expired = append(expired, &lease)
			continue
		}

		m.leases[lease.LeaseID] = &lease
		if m.workerLeases[lease.WorkerID] == nil {
			m.workerLeases[lease.WorkerID] = make(map[string]bool)
		}
		m.workerLeases[lease.WorkerID][lease.LeaseID] = true
	}

	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	for _, lease := range expired {
		_ = m.expireLeaseInDB(lease)
	}

	return nil
}

// persistLease saves a new lease to the database.
func (m *LeaseManager) persistLease(lease *Lease) error {
	_, err := m.server.db.Exec(`
		UPDATE tasks SET lease_id=?, lease_expires_at=?, status='LEASED', attempt=?, updated_at=? WHERE task_id=?
	`, lease.LeaseID, lease.ExpiresAt.UnixMilli(), lease.Attempt, time.Now().UnixMilli(), lease.TaskID)
	return err
}

// updateLeaseExpiration updates the lease expiration in the database.
func (m *LeaseManager) updateLeaseExpiration(lease *Lease) error {
	_, err := m.server.db.Exec(`
		UPDATE tasks SET lease_expires_at=?, updated_at=? WHERE lease_id=?
	`, lease.ExpiresAt.UnixMilli(), time.Now().UnixMilli(), lease.LeaseID)
	return err
}

// releaseLeaseInDB marks a lease as released in the database.
func (m *LeaseManager) releaseLeaseInDB(lease *Lease) error {
	_, err := m.server.db.Exec(`
		UPDATE tasks SET lease_id=NULL, lease_expires_at=NULL, updated_at=? WHERE lease_id=?
	`, time.Now().UnixMilli(), lease.LeaseID)
	return err
}

// expireLeaseInDB clears the lease columns. The task's status is decided by
// TaskQueue.RequeueTask, which knows whether retries remain. Leaving the status
// untouched avoids stranding tasks that have exhausted their attempts.
func (m *LeaseManager) expireLeaseInDB(lease *Lease) error {
	_, err := m.server.db.Exec(`
		UPDATE tasks SET lease_id=NULL, lease_expires_at=NULL, updated_at=? WHERE lease_id=?
	`, time.Now().UnixMilli(), lease.LeaseID)
	return err
}

// generateLeaseID generates a unique lease ID.
func generateLeaseID() string {
	return fmt.Sprintf("lease-%d-%s", time.Now().UnixNano(), randomString(8))
}
