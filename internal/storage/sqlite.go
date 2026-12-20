package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite database connection.
type DB struct {
	*sql.DB
}

// Open creates a new database connection and runs migrations.
func Open(path string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path+"?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL&_wal_autocheckpoint=100")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	wrapped := &DB{DB: db}

	// Run migrations
	if err := wrapped.Migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return wrapped, nil
}

// Migrate runs all database migrations.
func (db *DB) Migrate() error {
	migrations := []string{
		// Workers table
		`CREATE TABLE IF NOT EXISTS workers (
			worker_id TEXT PRIMARY KEY,
			hostname TEXT NOT NULL,
			cpu_cores INTEGER NOT NULL,
			max_concurrent_tasks INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'OFFLINE',
			last_heartbeat INTEGER,
			created_at INTEGER NOT NULL,
			total_memory_bytes INTEGER NOT NULL DEFAULT 0,
			total_disk_bytes INTEGER NOT NULL DEFAULT 0,
			os TEXT,
			arch TEXT
		);`,

		// Jobs table
		`CREATE TABLE IF NOT EXISTS jobs (
			job_id TEXT PRIMARY KEY,
			job_type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			priority INTEGER NOT NULL DEFAULT 0,
			total_tasks INTEGER NOT NULL DEFAULT 0,
			completed_tasks INTEGER NOT NULL DEFAULT 0,
			failed_tasks INTEGER NOT NULL DEFAULT 0,
			configuration_json TEXT,
			result_json TEXT,
			last_error TEXT,
			created_at INTEGER NOT NULL,
			completed_at INTEGER
		);`,

		// Tasks table
		`CREATE TABLE IF NOT EXISTS tasks (
			task_id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL REFERENCES jobs(job_id) ON DELETE CASCADE,
			assigned_worker TEXT REFERENCES workers(worker_id),
			status TEXT NOT NULL DEFAULT 'QUEUED',
			lease_id TEXT,
			lease_expires_at INTEGER,
			attempt INTEGER NOT NULL DEFAULT 0,
			max_attempts INTEGER NOT NULL DEFAULT 3,
			task_type TEXT NOT NULL DEFAULT 'unknown',
			priority INTEGER NOT NULL DEFAULT 0,
			payload_json TEXT NOT NULL,
			result_json TEXT,
			execution_time_ms INTEGER,
			last_error TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,

		// Job artifacts (images, files) kept alongside result metadata.
		`CREATE TABLE IF NOT EXISTS job_artifacts (
			job_id TEXT NOT NULL REFERENCES jobs(job_id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			content_type TEXT NOT NULL,
			data BLOB NOT NULL,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (job_id, name)
		);`,

		// Task attempts table
		`CREATE TABLE IF NOT EXISTS task_attempts (
			attempt_id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL REFERENCES tasks(task_id) ON DELETE CASCADE,
			worker_id TEXT NOT NULL REFERENCES workers(worker_id),
			lease_id TEXT NOT NULL,
			status TEXT NOT NULL,
			error_message TEXT,
			started_at INTEGER NOT NULL,
			completed_at INTEGER
		);`,

		// Migration: Add task_type column if not exists (for existing databases)
		`ALTER TABLE tasks ADD COLUMN task_type TEXT NOT NULL DEFAULT 'unknown';`,

		// Stability migrations for M5: priority and error reporting.
		`ALTER TABLE jobs ADD COLUMN priority INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE jobs ADD COLUMN last_error TEXT;`,
		`ALTER TABLE tasks ADD COLUMN priority INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE tasks ADD COLUMN last_error TEXT;`,

		// M9: Advanced Scheduling - fair-share and priority aging
		`ALTER TABLE jobs ADD COLUMN share_weight INTEGER NOT NULL DEFAULT 1;`,
		`ALTER TABLE jobs ADD COLUMN virtual_runtime INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE jobs ADD COLUMN effective_priority INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE jobs ADD COLUMN last_scheduled_at INTEGER;`,

		// M10: Fault Tolerance - task checkpoints
		`ALTER TABLE tasks ADD COLUMN checkpoint_data BLOB;`,
		`ALTER TABLE tasks ADD COLUMN checkpoint_version INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE tasks ADD COLUMN checkpoint_sequence INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE tasks ADD COLUMN checkpoint_updated_at INTEGER;`,
		// M19: Task metadata (portable task specs, etc.)
		`ALTER TABLE tasks ADD COLUMN metadata_json TEXT;`,
		// M19: Task output artifacts
		`CREATE TABLE IF NOT EXISTS task_artifacts (
			artifact_id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL REFERENCES tasks(task_id) ON DELETE CASCADE,
			job_id TEXT NOT NULL REFERENCES jobs(job_id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			sha256 TEXT NOT NULL,
			size_bytes INTEGER NOT NULL,
			content_type TEXT,
			created_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_task_artifacts_task_id ON task_artifacts(task_id);
		CREATE INDEX IF NOT EXISTS idx_task_artifacts_job_id ON task_artifacts(job_id);
		CREATE INDEX IF NOT EXISTS idx_task_artifacts_sha256 ON task_artifacts(sha256);
		`,

		// M17: Worker capability reporting
		`ALTER TABLE workers ADD COLUMN total_memory_bytes INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE workers ADD COLUMN total_disk_bytes INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE workers ADD COLUMN os TEXT;`,
		`ALTER TABLE workers ADD COLUMN arch TEXT;`,
		// M19: Runtime capabilities
		`ALTER TABLE workers ADD COLUMN runtime_capabilities TEXT;`,

		// M18: Distribution policies
		`CREATE TABLE IF NOT EXISTS distribution_policies (
			application_id TEXT PRIMARY KEY,
			mode TEXT NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT 1,
			require_approval BOOLEAN NOT NULL DEFAULT 0,
			allowed_workload_types TEXT,           -- JSON array
			approved_adapter_ids TEXT,             -- JSON array
			min_compatibility_confidence REAL,
			min_benefit_threshold REAL,
			max_cpu_percent INTEGER,
			max_memory_mb INTEGER,
			max_disk_mb INTEGER,
			max_gpu_count INTEGER,
			max_concurrent_tasks INTEGER,
			max_latency_ms INTEGER,
			min_bandwidth_mbps REAL,
			allowed_worker_ids TEXT,               -- JSON array
			excluded_worker_ids TEXT,              -- JSON array
			local_execution_preference BOOLEAN DEFAULT 0,
			priority INTEGER DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,

		// M18: Distribution settings (global mode, runtime configuration)
		`CREATE TABLE IF NOT EXISTS distribution_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);`,

		// M19: Job ownership tracking
		`ALTER TABLE jobs ADD COLUMN owner_id TEXT;`,

		// Indexes
		`CREATE INDEX IF NOT EXISTS idx_tasks_job_id ON tasks(job_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_assigned_worker ON tasks(assigned_worker);`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_lease_expires ON tasks(lease_expires_at);`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_priority ON tasks(priority);`,
		`CREATE INDEX IF NOT EXISTS idx_workers_status ON workers(status);`,
		`CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);`,
		`CREATE INDEX IF NOT EXISTS idx_jobs_created ON jobs(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_task_attempts_task_id ON task_attempts(task_id);`,
		`CREATE INDEX IF NOT EXISTS idx_recovery_events_job_id ON recovery_events(job_id);`,
		`CREATE INDEX IF NOT EXISTS idx_recovery_events_task_id ON recovery_events(task_id);`,
		`CREATE INDEX IF NOT EXISTS idx_recovery_events_timestamp ON recovery_events(timestamp);`,
		`CREATE INDEX IF NOT EXISTS idx_recovery_events_runtime_id ON recovery_events(runtime_id);`,
		`CREATE INDEX IF NOT EXISTS idx_runtime_telemetry_runtime_id ON runtime_telemetry(runtime_id);`,
		`CREATE INDEX IF NOT EXISTS idx_runtime_telemetry_timestamp ON runtime_telemetry(timestamp);`,
	}

	// M23: Runtime telemetry and recovery events tables.
	m23Migrations := []string{
		// Runtime telemetry table - stores current runtime state
		`CREATE TABLE IF NOT EXISTS runtime_telemetry (
			runtime_id TEXT NOT NULL,
			worker_id TEXT NOT NULL,
			runtime_name TEXT NOT NULL DEFAULT '',
			language TEXT NOT NULL DEFAULT 'unknown',
			runtime_version TEXT NOT NULL DEFAULT '',
			implementation_version TEXT NOT NULL DEFAULT '',
			worker_status TEXT NOT NULL DEFAULT 'unknown',
			runtime_health TEXT NOT NULL DEFAULT 'unknown',
			circuit_breaker_state TEXT NOT NULL DEFAULT 'closed',
			supported_workload_types TEXT NOT NULL DEFAULT '[]',
			last_successful_execution INTEGER,
			last_failure INTEGER,
			recent_execution_count INTEGER NOT NULL DEFAULT 0,
			recent_failure_count INTEGER NOT NULL DEFAULT 0,
			average_execution_ms INTEGER NOT NULL DEFAULT 0,
			timestamp INTEGER NOT NULL,
			PRIMARY KEY (runtime_id, worker_id)
		);`,
		// Recovery events table - stores recovery history
		`CREATE TABLE IF NOT EXISTS recovery_events (
			event_id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			task_id TEXT NOT NULL,
			runtime_id TEXT NOT NULL DEFAULT '',
			worker_id TEXT NOT NULL DEFAULT '',
			timestamp INTEGER NOT NULL,
			event_category TEXT NOT NULL DEFAULT '',
			error_code TEXT,
			recovery_action TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL DEFAULT ''
		);`,
	}

	for _, migration := range m23Migrations {
		if _, err := db.Exec(migration); err != nil {
			if !strings.Contains(err.Error(), "duplicate column") &&
				!strings.Contains(err.Error(), "already exists") &&
				!strings.Contains(err.Error(), "duplicate table") {
				return fmt.Errorf("M23 migration failed: %w", err)
			}
		}
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			// Ignore "duplicate column" errors for ALTER TABLE
			if !strings.Contains(err.Error(), "duplicate column") {
				return fmt.Errorf("migration failed: %w", err)
			}
		}
	}

	return nil
}

// Close closes the database connection.
func (db *DB) Close() error {
	// Force WAL checkpoint before closing to ensure all changes are visible to other connections
	if db.DB != nil {
		db.DB.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	}
	return db.DB.Close()
}

// Now returns the current Unix timestamp in milliseconds.
func Now() int64 {
	return time.Now().UnixMilli()
}

// RuntimeTelemetry represents a snapshot of runtime state for a worker.
type RuntimeTelemetry struct {
	RuntimeID              string `json:"runtime_id"`
	WorkerID               string `json:"worker_id"`
	RuntimeName            string `json:"runtime_name"`
	Language               string `json:"language"`
	RuntimeVersion         string `json:"runtime_version"`
	ImplementationVersion  string `json:"implementation_version"`
	WorkerStatus           string `json:"worker_status"`
	RuntimeHealth          string `json:"runtime_health"`
	CircuitBreakerState    string `json:"circuit_breaker_state"`
	SupportedWorkloadTypes string `json:"supported_workload_types"`
	LastSuccessfulExecution *int64 `json:"last_successful_execution,omitempty"`
	LastFailure            *int64 `json:"last_failure,omitempty"`
	RecentExecutionCount   int    `json:"recent_execution_count"`
	RecentFailureCount     int    `json:"recent_failure_count"`
	AverageExecutionMs     int    `json:"average_execution_ms"`
	Timestamp              int64  `json:"timestamp"`
}

// UpsertRuntimeTelemetry inserts or updates runtime telemetry for a worker.
func (db *DB) UpsertRuntimeTelemetry(t *RuntimeTelemetry) error {
	_, err := db.Exec(`
		INSERT INTO runtime_telemetry (
			runtime_id, worker_id, runtime_name, language, runtime_version,
			implementation_version, worker_status, runtime_health,
			circuit_breaker_state, supported_workload_types,
			last_successful_execution, last_failure,
			recent_execution_count, recent_failure_count,
			average_execution_ms, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(runtime_id, worker_id) DO UPDATE SET
			runtime_name = excluded.runtime_name,
			language = excluded.language,
			runtime_version = excluded.runtime_version,
			implementation_version = excluded.implementation_version,
			worker_status = excluded.worker_status,
			runtime_health = excluded.runtime_health,
			circuit_breaker_state = excluded.circuit_breaker_state,
			supported_workload_types = excluded.supported_workload_types,
			last_successful_execution = excluded.last_successful_execution,
			last_failure = excluded.last_failure,
			recent_execution_count = excluded.recent_execution_count,
			recent_failure_count = excluded.recent_failure_count,
			average_execution_ms = excluded.average_execution_ms,
			timestamp = excluded.timestamp
	`,
		t.RuntimeID, t.WorkerID, t.RuntimeName, t.Language, t.RuntimeVersion,
		t.ImplementationVersion, t.WorkerStatus, t.RuntimeHealth,
		t.CircuitBreakerState, t.SupportedWorkloadTypes,
		t.LastSuccessfulExecution, t.LastFailure,
		t.RecentExecutionCount, t.RecentFailureCount,
		t.AverageExecutionMs, t.Timestamp,
	)
	return err
}

// GetRuntimeTelemetry returns all runtime telemetry records.
func (db *DB) GetRuntimeTelemetry() ([]*RuntimeTelemetry, error) {
	rows, err := db.Query(`
		SELECT runtime_id, worker_id, runtime_name, language, runtime_version,
			implementation_version, worker_status, runtime_health,
			circuit_breaker_state, supported_workload_types,
			last_successful_execution, last_failure,
			recent_execution_count, recent_failure_count,
			average_execution_ms, timestamp
		FROM runtime_telemetry
		ORDER BY timestamp DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*RuntimeTelemetry
	for rows.Next() {
		var t RuntimeTelemetry
		var lastSuccess, lastFailure sql.NullInt64
		err := rows.Scan(
			&t.RuntimeID, &t.WorkerID, &t.RuntimeName, &t.Language, &t.RuntimeVersion,
			&t.ImplementationVersion, &t.WorkerStatus, &t.RuntimeHealth,
			&t.CircuitBreakerState, &t.SupportedWorkloadTypes,
			&lastSuccess, &lastFailure,
			&t.RecentExecutionCount, &t.RecentFailureCount,
			&t.AverageExecutionMs, &t.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		if lastSuccess.Valid {
			t.LastSuccessfulExecution = &lastSuccess.Int64
		}
		if lastFailure.Valid {
			t.LastFailure = &lastFailure.Int64
		}
		result = append(result, &t)
	}
	return result, rows.Err()
}

// RecoveryEvent represents a recorded recovery event.
type RecoveryEvent struct {
	EventID        string `json:"event_id"`
	JobID          string `json:"job_id"`
	TaskID         string `json:"task_id"`
	RuntimeID      string `json:"runtime_id"`
	WorkerID       string `json:"worker_id"`
	Timestamp      int64  `json:"timestamp"`
	EventCategory  string `json:"event_category"`
	ErrorCode      *string `json:"error_code,omitempty"`
	RecoveryAction string `json:"recovery_action"`
	Result         string `json:"result"`
}

// RecordRecoveryEvent inserts a recovery event into the database.
func (db *DB) RecordRecoveryEvent(e *RecoveryEvent) error {
	_, err := db.Exec(`
		INSERT INTO recovery_events (
			event_id, job_id, task_id, runtime_id, worker_id,
			timestamp, event_category, error_code, recovery_action, result
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		e.EventID, e.JobID, e.TaskID, e.RuntimeID, e.WorkerID,
		e.Timestamp, e.EventCategory, e.ErrorCode, e.RecoveryAction, e.Result,
	)
	return err
}

// GetRecoveryEvents returns recovery events, optionally filtered by job_id.
// Results are ordered by timestamp descending and limited by maxEvents.
func (db *DB) GetRecoveryEvents(jobID string, maxEvents int) ([]*RecoveryEvent, error) {
	var rows *sql.Rows
	var err error

	if jobID != "" {
		rows, err = db.Query(`
			SELECT event_id, job_id, task_id, runtime_id, worker_id,
				timestamp, event_category, error_code, recovery_action, result
			FROM recovery_events
			WHERE job_id = ?
			ORDER BY timestamp DESC
			LIMIT ?
		`, jobID, maxEvents)
	} else {
		rows, err = db.Query(`
			SELECT event_id, job_id, task_id, runtime_id, worker_id,
				timestamp, event_category, error_code, recovery_action, result
			FROM recovery_events
			ORDER BY timestamp DESC
			LIMIT ?
		`, maxEvents)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*RecoveryEvent
	for rows.Next() {
		var e RecoveryEvent
		var errorCode sql.NullString
		err := rows.Scan(
			&e.EventID, &e.JobID, &e.TaskID, &e.RuntimeID, &e.WorkerID,
			&e.Timestamp, &e.EventCategory, &errorCode,
			&e.RecoveryAction, &e.Result,
		)
		if err != nil {
			return nil, err
		}
		if errorCode.Valid {
			e.ErrorCode = &errorCode.String
		}
		result = append(result, &e)
	}
	return result, rows.Err()
}

// CleanupOldRecoveryEvents removes recovery events older than the retention period.
func (db *DB) CleanupOldRecoveryEvents(olderThanTimestamp int64) (int64, error) {
	result, err := db.Exec(`
		DELETE FROM recovery_events WHERE timestamp < ?
	`, olderThanTimestamp)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
