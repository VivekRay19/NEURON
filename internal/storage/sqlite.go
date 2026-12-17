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
