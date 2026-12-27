package discovery

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// AppRegistry manages persistent storage of discovered applications
type AppRegistry struct {
	db     *sql.DB
	mu     sync.RWMutex
	dbPath string
}

// NewAppRegistry creates a new application registry
func NewAppRegistry(dbPath string) (*AppRegistry, error) {
	// Resolve relative paths to an absolute location under the per-user
	// application data directory so the database is accessible regardless
	// of the working directory (e.g. when launched by double-clicking
	// from File Explorer, where the working directory is build\bin\).
	if !filepath.IsAbs(dbPath) {
		if runtime.GOOS == "windows" {
			appData := os.Getenv("APPDATA")
			if appData != "" {
				dbPath = filepath.Join(appData, "NEURON", filepath.Base(dbPath))
			} else {
				dbPath = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming", "NEURON", filepath.Base(dbPath))
			}
		}
	}

	// Ensure the parent directory exists
	if dir := filepath.Dir(dbPath); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create data directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	ar := &AppRegistry{
		db:     db,
		dbPath: dbPath,
	}

	if err := ar.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return ar, nil
}

// initSchema creates the necessary database tables
func (ar *AppRegistry) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS applications (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		display_name TEXT,
		category TEXT NOT NULL,
		executable_path TEXT,
		version TEXT,
		publisher TEXT,
		install_path TEXT,
		first_seen INTEGER NOT NULL,
		last_seen INTEGER NOT NULL,
		process_count INTEGER DEFAULT 0,
		total_cpu_percent REAL DEFAULT 0,
		total_memory_percent REAL DEFAULT 0,
		workload_potential TEXT,
		adapter_match_json TEXT,
		metadata_json TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_applications_name ON applications(name);
	CREATE INDEX IF NOT EXISTS idx_applications_category ON applications(category);
	CREATE INDEX IF NOT EXISTS idx_applications_last_seen ON applications(last_seen);

	CREATE TABLE IF NOT EXISTS application_processes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		app_id TEXT NOT NULL,
		pid INTEGER NOT NULL,
		name TEXT,
		exe_path TEXT,
		cpu_percent REAL,
		memory_percent REAL,
		create_time INTEGER,
		status TEXT,
		username TEXT,
		priority INTEGER,
		num_threads INTEGER,
		scan_time INTEGER NOT NULL,
		FOREIGN KEY (app_id) REFERENCES applications(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_app_processes_app_id ON application_processes(app_id);
	CREATE INDEX IF NOT EXISTS idx_app_processes_scan_time ON application_processes(scan_time);
	`

	_, err := ar.db.Exec(schema)
	return err
}

// SaveApplication saves or updates an application
func (ar *AppRegistry) SaveApplication(ctx context.Context, app *DiscoveredApplication) error {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	adapterMatchJSON := "null"
	if app.AdapterMatch != nil {
		data, err := json.Marshal(app.AdapterMatch)
		if err != nil {
			return fmt.Errorf("failed to marshal adapter match: %w", err)
		}
		adapterMatchJSON = string(data)
	}

	metadataJSON := "{}"
	if app.Description != "" || app.IconPath != "" {
		meta := map[string]string{
			"description": app.Description,
			"icon_path":   app.IconPath,
		}
		data, _ := json.Marshal(meta)
		metadataJSON = string(data)
	}

	_, err := ar.db.ExecContext(ctx, `
		INSERT INTO applications (
			id, name, display_name, category, executable_path, version, publisher,
			install_path, first_seen, last_seen, process_count, total_cpu_percent,
			total_memory_percent, workload_potential, adapter_match_json, metadata_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			display_name = excluded.display_name,
			category = excluded.category,
			executable_path = excluded.executable_path,
			version = excluded.version,
			publisher = excluded.publisher,
			install_path = excluded.install_path,
			last_seen = excluded.last_seen,
			process_count = excluded.process_count,
			total_cpu_percent = excluded.total_cpu_percent,
			total_memory_percent = excluded.total_memory_percent,
			workload_potential = excluded.workload_potential,
			adapter_match_json = excluded.adapter_match_json,
			metadata_json = excluded.metadata_json
	`,
		app.ID, app.Name, app.DisplayName, app.Category, app.ExecutablePath,
		app.Version, app.Publisher, app.InstallPath, app.FirstSeen.Unix(),
		app.LastSeen.Unix(), len(app.Processes), 0, 0,
		app.WorkloadPotential, adapterMatchJSON, metadataJSON,
	)

	return err
}

// SaveProcesses saves process snapshots for an application
func (ar *AppRegistry) SaveProcesses(ctx context.Context, appID string, processes []*DiscoveredProcess, scanTime time.Time) error {
	if len(processes) == 0 {
		return nil
	}

	tx, err := ar.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	scanTimeUnix := scanTime.Unix()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO application_processes (
			app_id, pid, name, exe_path, cpu_percent, memory_percent,
			create_time, status, username, priority, num_threads, scan_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, proc := range processes {
		_, err := stmt.ExecContext(ctx,
			appID, proc.PID, proc.Name, proc.ExePath,
			proc.CPUPercent, proc.MemoryPercent,
			proc.CreateTime, proc.Status, proc.Username,
			proc.Priority, proc.NumThreads, scanTimeUnix,
		)
		if err != nil {
			return fmt.Errorf("failed to insert process: %w", err)
		}
	}

	return tx.Commit()
}

// GetApplication retrieves an application by ID
func (ar *AppRegistry) GetApplication(ctx context.Context, id string) (*DiscoveredApplication, error) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	row := ar.db.QueryRowContext(ctx, `
		SELECT id, name, display_name, category, executable_path, version, publisher,
			   install_path, first_seen, last_seen, process_count, total_cpu_percent,
			   total_memory_percent, workload_potential, adapter_match_json, metadata_json
		FROM applications WHERE id = ?
	`, id)

	var app DiscoveredApplication
	var adapterMatchJSON, metadataJSON string
	var firstSeen, lastSeen int64

	err := row.Scan(
		&app.ID, &app.Name, &app.DisplayName, &app.Category,
		&app.ExecutablePath, &app.Version, &app.Publisher,
		&app.InstallPath, &firstSeen, &lastSeen, &app.ProcessCount,
		&app.TotalCPUPercent, &app.TotalMemoryPercent,
		&app.WorkloadPotential, &adapterMatchJSON, &metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	app.FirstSeen = time.Unix(firstSeen, 0)
	app.LastSeen = time.Unix(lastSeen, 0)

	if adapterMatchJSON != "null" && adapterMatchJSON != "" {
		var match AdapterMatch
		if err := json.Unmarshal([]byte(adapterMatchJSON), &match); err == nil {
			app.AdapterMatch = &match
		}
	}

	return &app, nil
}

// GetApplications returns all applications with optional filtering
func (ar *AppRegistry) GetApplications(ctx context.Context, category ApplicationCategory, limit, offset int) ([]*DiscoveredApplication, error) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	query := `
		SELECT id, name, display_name, category, executable_path, version, publisher,
			   install_path, first_seen, last_seen, process_count, total_cpu_percent,
			   total_memory_percent, workload_potential, adapter_match_json, metadata_json
		FROM applications
	`
	args := []any{}

	if category != "" && category != CategoryUnknown {
		query += " WHERE category = ?"
		args = append(args, category)
	}

	query += " ORDER BY last_seen DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	if offset > 0 {
		query += " OFFSET ?"
		args = append(args, offset)
	}

	rows, err := ar.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query applications: %w", err)
	}
	defer rows.Close()

	var apps []*DiscoveredApplication
	for rows.Next() {
		var app DiscoveredApplication
		var adapterMatchJSON, metadataJSON string
		var firstSeen, lastSeen int64

		err := rows.Scan(
			&app.ID, &app.Name, &app.DisplayName, &app.Category,
			&app.ExecutablePath, &app.Version, &app.Publisher,
			&app.InstallPath, &firstSeen, &lastSeen, &app.ProcessCount,
			&app.TotalCPUPercent, &app.TotalMemoryPercent,
			&app.WorkloadPotential, &adapterMatchJSON, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan application: %w", err)
		}

		app.FirstSeen = time.Unix(firstSeen, 0)
		app.LastSeen = time.Unix(lastSeen, 0)

		if adapterMatchJSON != "null" && adapterMatchJSON != "" {
			var match AdapterMatch
			if err := json.Unmarshal([]byte(adapterMatchJSON), &match); err == nil {
				app.AdapterMatch = &match
			}
		}

		apps = append(apps, &app)
	}

	return apps, nil
}

// GetApplicationCount returns the total number of applications
func (ar *AppRegistry) GetApplicationCount(ctx context.Context, category ApplicationCategory) (int, error) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	query := "SELECT COUNT(*) FROM applications"
	args := []any{}

	if category != "" && category != CategoryUnknown {
		query += " WHERE category = ?"
		args = append(args, category)
	}

	var count int
	err := ar.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

// GetApplicationProcesses returns processes for an application
func (ar *AppRegistry) GetApplicationProcesses(ctx context.Context, appID string, limit int) ([]*DiscoveredProcess, error) {
	query := `
		SELECT pid, name, exe_path, cpu_percent, memory_percent,
			   create_time, status, username, priority, num_threads, scan_time
		FROM application_processes
		WHERE app_id = ?
		ORDER BY scan_time DESC
	`
	args := []any{appID}

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := ar.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query processes: %w", err)
	}
	defer rows.Close()

	var processes []*DiscoveredProcess
	for rows.Next() {
		var proc DiscoveredProcess
		var scanTime int64
		err := rows.Scan(
			&proc.PID, &proc.Name, &proc.ExePath,
			&proc.CPUPercent, &proc.MemoryPercent,
			&proc.CreateTime, &proc.Status, &proc.Username,
			&proc.Priority, &proc.NumThreads, &scanTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan process: %w", err)
		}
		proc.CreateTime = scanTime // Use scan time as approximation
		processes = append(processes, &proc)
	}

	return processes, nil
}

// GetApplicationStats returns statistics about discovered applications
func (ar *AppRegistry) GetApplicationStats(ctx context.Context) (map[string]any, error) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	stats := make(map[string]any)

	// Total applications
	var totalApps int
	err := ar.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM applications").Scan(&totalApps)
	if err != nil {
		return nil, err
	}
	stats["total_applications"] = totalApps

	// By category
	rows, err := ar.db.QueryContext(ctx, "SELECT category, COUNT(*) FROM applications GROUP BY category")
	if err == nil {
		defer rows.Close()
		categories := make(map[string]int)
		for rows.Next() {
			var category string
			var count int
			if rows.Scan(&category, &count) == nil {
				categories[category] = count
			}
		}
		stats["by_category"] = categories
	}

	// Applications with adapters
	var withAdapters int
	err = ar.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM applications WHERE adapter_match_json != 'null'`).Scan(&withAdapters)
	if err == nil {
		stats["with_adapters"] = withAdapters
	}

	// Total processes
	var totalProcesses int
	err = ar.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM application_processes").Scan(&totalProcesses)
	if err == nil {
		stats["total_process_records"] = totalProcesses
	}

	// Most recent scan
	var lastScan int64
	err = ar.db.QueryRowContext(ctx, "SELECT MAX(scan_time) FROM application_processes").Scan(&lastScan)
	if err == nil && lastScan > 0 {
		stats["last_scan"] = time.Unix(lastScan, 0).Format(time.RFC3339)
	}

	return stats, nil
}

// CleanupOldProcessRecords removes process records older than maxAge
func (ar *AppRegistry) CleanupOldProcessRecords(ctx context.Context, maxAge time.Duration) error {
	cutoff := time.Now().Add(-maxAge).Unix()
	_, err := ar.db.ExecContext(ctx,
		"DELETE FROM application_processes WHERE scan_time < ?", cutoff)
	return err
}

// Close closes the database connection
func (ar *AppRegistry) Close() error {
	return ar.db.Close()
}
