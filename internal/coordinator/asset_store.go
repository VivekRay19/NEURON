package coordinator

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/rs/zerolog/log"
)

// AssetStore manages asset storage and retrieval for the coordinator.
type AssetStore struct {
	root      string
	db        *sql.DB
	mu        sync.Mutex
	maxSize   int64
	server    *Server
}

// AssetRecord represents a stored asset in the database.
// This is a logical asset record that references a physical blob by SHA256.
type AssetRecord struct {
	AssetID         string
	SHA256          string
	SizeBytes       int64
	ContentType     string
	OriginalName    string
	JobID           string
	TaskID          string
	LeaseID         string
	WorkerID        string
	StoragePath     string
	CreatedAt       time.Time
	UploadCompleted bool
}

// BlobRecord represents a physical blob in content-addressed storage.
type BlobRecord struct {
	SHA256      string
	SizeBytes   int64
	StoragePath string
	CreatedAt   time.Time
	RefCount    int
}

// NewAssetStore creates a new asset store.
func NewAssetStore(root string, db *sql.DB, maxSize int64) (*AssetStore, error) {
	if root == "" {
		return nil, errors.New("asset store root is required")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve asset store root: %w", err)
	}
	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create asset store root: %w", err)
	}
	if maxSize <= 0 {
		maxSize = 10 << 30 // 10 GB default
	}

	store := &AssetStore{
		root:    absRoot,
		db:      db,
		maxSize: maxSize,
	}

	if err := store.initDB(); err != nil {
		return nil, err
	}

	return store, nil
}

// initDB creates the assets and blobs tables if they don't exist.
func (s *AssetStore) initDB() error {
	query := `
	CREATE TABLE IF NOT EXISTS blobs (
		sha256 TEXT PRIMARY KEY,
		size_bytes INTEGER NOT NULL,
		storage_path TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		ref_count INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS assets (
		asset_id TEXT PRIMARY KEY,
		sha256 TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		content_type TEXT,
		original_name TEXT,
		job_id TEXT,
		task_id TEXT,
		lease_id TEXT,
		worker_id TEXT,
		storage_path TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		upload_completed INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (sha256) REFERENCES blobs(sha256)
	);
	CREATE INDEX IF NOT EXISTS idx_assets_sha256 ON assets(sha256);
	CREATE INDEX IF NOT EXISTS idx_assets_job_id ON assets(job_id);
	CREATE INDEX IF NOT EXISTS idx_assets_task_id ON assets(task_id);
	CREATE INDEX IF NOT EXISTS idx_assets_blob_ref ON assets(sha256);
	`
	_, err := s.db.Exec(query)
	return err
}

// SetServer sets the server reference for accessing other components.
func (s *AssetStore) SetServer(server *Server) {
	s.server = server
}

// contentAddressedPath returns the content-addressed path for a SHA256.
func (s *AssetStore) contentAddressedPath(sha256 string) string {
	return filepath.Join(s.root, sha256[:2], sha256)
}

// generateAssetID generates a unique asset ID.
// For content-addressed storage, we use a unique ID (UUID-like) for each logical asset.
// The SHA256 is stored separately as a reference to the physical blob.
func (s *AssetStore) generateAssetID(sha256 string) string {
	// Always generate a unique logical asset ID
	return fmt.Sprintf("asset-%d-%s", time.Now().UnixNano(), randomString(16))
}

// UploadAsset handles an asset upload from a worker.
// It validates the lease, stores the file, verifies checksum, and registers the asset.
func (s *AssetStore) UploadAsset(ctx context.Context, workerID, taskID, leaseID, name, expectedSHA256, contentType string, expectedSize int64, reader io.Reader) (*AssetRecord, error) {
	// Validate lease
	lease, err := s.server.leaseManager.ValidateLease(leaseID, workerID)
	if err != nil {
		return nil, fmt.Errorf("invalid lease: %w", err)
	}
	if lease.TaskID != taskID {
		return nil, errors.New("task ID mismatch")
	}

	// Get job ID from task
	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	jobID := task.JobID

	// Create temporary file for upload
	tmpFile, err := os.CreateTemp(s.root, ".upload-*")
	if err != nil {
		return nil, fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpPath)
		}
	}()

	// Stream upload with size limit
	limited := io.LimitReader(reader, s.maxSize+1)
	hasher := sha256.New()
	multiWriter := io.MultiWriter(tmpFile, hasher)
	n, err := io.Copy(multiWriter, limited)
	if err != nil {
		return nil, fmt.Errorf("upload failed: %w", err)
	}
	if n > s.maxSize {
		return nil, fmt.Errorf("asset exceeds maximum size of %d bytes", s.maxSize)
	}
	if expectedSize > 0 && n != expectedSize {
		return nil, fmt.Errorf("size mismatch: expected %d, got %d", expectedSize, n)
	}

	if err := tmpFile.Close(); err != nil {
		return nil, fmt.Errorf("close temp file: %w", err)
	}

	// Verify SHA256
	actualSHA256 := hex.EncodeToString(hasher.Sum(nil))
	if expectedSHA256 != "" && !strings.EqualFold(actualSHA256, expectedSHA256) {
		return nil, fmt.Errorf("checksum mismatch: expected %s, got %s", expectedSHA256, actualSHA256)
	}

	// Store blob in content-addressed location
	blobPath := s.contentAddressedPath(actualSHA256)

	if err := os.MkdirAll(filepath.Dir(blobPath), 0o755); err != nil {
		return nil, fmt.Errorf("create storage dir: %w", err)
	}

	// Check if blob already exists
	blobExists := false
	if _, err := os.Stat(blobPath); err == nil {
		// Blob already exists
		blobExists = true
	} else {
		// Move temp to storage
		if err := os.Rename(tmpPath, blobPath); err != nil {
			// If rename fails (cross-device), copy and remove
			if err := copyFile(tmpPath, blobPath); err != nil {
				return nil, fmt.Errorf("store asset: %w", err)
			}
			os.Remove(tmpPath)
		}
	}

	// Insert or update blob record
	if err := s.persistBlob(actualSHA256, n, blobPath, blobExists); err != nil {
		return nil, fmt.Errorf("persist blob: %w", err)
	}

	// Generate logical asset ID
	assetID := s.generateAssetID(actualSHA256)
	storagePath := blobPath

	// Create asset record
	record := &AssetRecord{
		AssetID:         assetID,
		SHA256:          actualSHA256,
		SizeBytes:       n,
		ContentType:     contentType,
		OriginalName:    name,
		JobID:           jobID,
		TaskID:          taskID,
		LeaseID:         leaseID,
		WorkerID:        workerID,
		StoragePath:     storagePath,
		CreatedAt:       time.Now(),
		UploadCompleted: true,
	}

	if err := s.persistAsset(record); err != nil {
		return nil, fmt.Errorf("persist asset: %w", err)
	}

	log.Info().
		Str("asset_id", assetID).
		Str("sha256", actualSHA256).
		Str("task_id", taskID).
		Str("worker_id", workerID).
		Int64("size", n).
		Bool("blob_existed", blobExists).
		Msg("Asset uploaded and registered")

	return record, nil
}

// RegisterAsset registers an asset that was uploaded separately (for multipart uploads).
func (s *AssetStore) RegisterAsset(ctx context.Context, workerID, taskID, leaseID, name, sha256, contentType string, size int64, storagePath string) (*AssetRecord, error) {
	// Validate lease
	lease, err := s.server.leaseManager.ValidateLease(leaseID, workerID)
	if err != nil {
		return nil, fmt.Errorf("invalid lease: %w", err)
	}
	if lease.TaskID != taskID {
		return nil, errors.New("task ID mismatch")
	}

	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	jobID := task.JobID

	// Ensure blob record exists
	if err := s.persistBlob(sha256, size, storagePath, false); err != nil {
		// Blob might already exist, try to increment ref count
		if err := s.persistBlob(sha256, size, storagePath, true); err != nil {
			return nil, fmt.Errorf("persist blob: %w", err)
		}
	}

	assetID := s.generateAssetID(sha256)

	record := &AssetRecord{
		AssetID:         assetID,
		SHA256:          sha256,
		SizeBytes:       size,
		ContentType:     contentType,
		OriginalName:    name,
		JobID:           jobID,
		TaskID:          taskID,
		LeaseID:         leaseID,
		WorkerID:        workerID,
		StoragePath:     storagePath,
		CreatedAt:       time.Now(),
		UploadCompleted: true,
	}

	if err := s.persistAsset(record); err != nil {
		return nil, fmt.Errorf("persist asset: %w", err)
	}

	return record, nil
}

// StageAsset stages an asset for Host-side ingestion without requiring a task/lease.
// This is used for Host-side input asset ingestion before workload submission.
// The file at storagePath is moved to permanent content-addressed storage.
func (s *AssetStore) StageAsset(ctx context.Context, workerID, name, sha256, contentType string, size int64, storagePath string) (*AssetRecord, error) {
	// Move file to permanent content-addressed storage
	blobPath := s.contentAddressedPath(sha256)

	if err := os.MkdirAll(filepath.Dir(blobPath), 0o755); err != nil {
		return nil, fmt.Errorf("create storage dir: %w", err)
	}

	// Check if blob already exists
	blobExists := false
	if _, err := os.Stat(blobPath); err == nil {
		blobExists = true
		// Remove the uploaded temp file since blob already exists
		os.Remove(storagePath)
	} else {
		// Move temp file to permanent storage
		if err := os.Rename(storagePath, blobPath); err != nil {
			// If rename fails (cross-device), copy and remove
			if err := copyFile(storagePath, blobPath); err != nil {
				return nil, fmt.Errorf("store asset: %w", err)
			}
			os.Remove(storagePath)
		}
	}

	// Insert or update blob record
	if err := s.persistBlob(sha256, size, blobPath, blobExists); err != nil {
		return nil, fmt.Errorf("persist blob: %w", err)
	}

	assetID := s.generateAssetID(sha256)

	record := &AssetRecord{
		AssetID:         assetID,
		SHA256:          sha256,
		SizeBytes:       size,
		ContentType:     contentType,
		OriginalName:    name,
		JobID:           "",     // Will be set when bound to a job
		TaskID:          "",     // Will be set when bound to a task
		LeaseID:         "",     // Will be set when bound to a lease
		WorkerID:        workerID,
		StoragePath:     blobPath,
		CreatedAt:       time.Now(),
		UploadCompleted: true,
	}

	if err := s.persistAsset(record); err != nil {
		return nil, fmt.Errorf("persist asset: %w", err)
	}

	return record, nil
}

// BindAssetToTask binds a staged asset to a task and lease.
func (s *AssetStore) BindAssetToTask(assetID, taskID, leaseID string) error {
	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	jobID := task.JobID

	// Validate lease
	lease, err := s.server.leaseManager.ValidateLease(leaseID, "")
	if err != nil {
		return fmt.Errorf("invalid lease: %w", err)
	}
	if lease.TaskID != taskID {
		return errors.New("lease does not belong to task")
	}

	record, err := s.GetAsset(assetID)
	if err != nil {
		return err
	}

	record.JobID = jobID
	record.TaskID = taskID
	record.LeaseID = leaseID

	return s.persistAsset(record)
}

// BindAssetToJob binds a staged asset to a job (without task/lease).
// This is used for host-staged assets that are associated with a job but not yet bound to a specific task/lease.
func (s *AssetStore) BindAssetToJob(assetID, jobID string) error {
	record, err := s.GetAsset(assetID)
	if err != nil {
		return err
	}

	record.JobID = jobID

	return s.persistAsset(record)
}

// GetAsset retrieves an asset record by ID.
func (s *AssetStore) GetAsset(assetID string) (*AssetRecord, error) {
	query := `
		SELECT asset_id, sha256, size_bytes, content_type, original_name, job_id, task_id, lease_id, worker_id, storage_path, created_at, upload_completed
		FROM assets WHERE asset_id = ?
	`
	row := s.db.QueryRow(query, assetID)
	return s.scanAsset(row)
}

// GetAssetBySHA256 retrieves an asset record by SHA256.
func (s *AssetStore) GetAssetBySHA256(sha256 string) (*AssetRecord, error) {
	query := `
		SELECT asset_id, sha256, size_bytes, content_type, original_name, job_id, task_id, lease_id, worker_id, storage_path, created_at, upload_completed
		FROM assets WHERE sha256 = ?
	`
	row := s.db.QueryRow(query, sha256)
	return s.scanAsset(row)
}

// GetTaskAssets retrieves all assets for a task.
func (s *AssetStore) GetTaskAssets(taskID string) ([]*AssetRecord, error) {
	query := `
		SELECT asset_id, sha256, size_bytes, content_type, original_name, job_id, task_id, lease_id, worker_id, storage_path, created_at, upload_completed
		FROM assets WHERE task_id = ?
	`
	rows, err := s.db.Query(query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*AssetRecord
	for rows.Next() {
		asset, err := s.scanAsset(rows)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, rows.Err()
}

// GetJobAssets retrieves all assets for a job.
func (s *AssetStore) GetJobAssets(jobID string) ([]*AssetRecord, error) {
	query := `
		SELECT asset_id, sha256, size_bytes, content_type, original_name, job_id, task_id, lease_id, worker_id, storage_path, created_at, upload_completed
		FROM assets WHERE job_id = ?
	`
	rows, err := s.db.Query(query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*AssetRecord
	for rows.Next() {
		asset, err := s.scanAsset(rows)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, rows.Err()
}

// GetTaskOutputArtifacts retrieves accepted output artifacts for a task from task_artifacts table.
func (s *AssetStore) GetTaskOutputArtifacts(taskID string) ([]*AssetRecord, error) {
	query := `
		SELECT ta.artifact_id, ta.sha256, ta.size_bytes, ta.content_type, ta.name, ta.task_id, ta.job_id, ta.created_at,
		       a.storage_path, a.upload_completed
		FROM task_artifacts ta
		LEFT JOIN assets a ON a.asset_id = ta.artifact_id
		WHERE ta.task_id = ?
	`
	rows, err := s.db.Query(query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*AssetRecord
	for rows.Next() {
		var asset AssetRecord
		var storagePath sql.NullString
		var uploadCompleted sql.NullBool
		var createdAt int64
		err := rows.Scan(
			&asset.AssetID,
			&asset.SHA256,
			&asset.SizeBytes,
			&asset.ContentType,
			&asset.OriginalName,
			&asset.TaskID,
			&asset.JobID,
			&createdAt,
			&storagePath,
			&uploadCompleted,
		)
		if err != nil {
			return nil, err
		}
		asset.CreatedAt = time.UnixMilli(createdAt)
		if storagePath.Valid {
			asset.StoragePath = storagePath.String
		}
		if uploadCompleted.Valid {
			asset.UploadCompleted = uploadCompleted.Bool
		} else {
			asset.UploadCompleted = true // Assume completed if in task_artifacts
		}
		assets = append(assets, &asset)
	}
	return assets, rows.Err()
}

// GetJobOutputArtifacts retrieves accepted output artifacts for a job from task_artifacts table.
func (s *AssetStore) GetJobOutputArtifacts(jobID string) ([]*AssetRecord, error) {
	query := `
		SELECT ta.artifact_id, ta.sha256, ta.size_bytes, ta.content_type, ta.name, ta.task_id, ta.job_id, ta.created_at,
		       a.storage_path, a.upload_completed
		FROM task_artifacts ta
		LEFT JOIN assets a ON a.asset_id = ta.artifact_id
		WHERE ta.job_id = ?
	`
	rows, err := s.db.Query(query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*AssetRecord
	for rows.Next() {
		var asset AssetRecord
		var storagePath sql.NullString
		var uploadCompleted sql.NullBool
		var createdAt int64
		err := rows.Scan(
			&asset.AssetID,
			&asset.SHA256,
			&asset.SizeBytes,
			&asset.ContentType,
			&asset.OriginalName,
			&asset.TaskID,
			&asset.JobID,
			&createdAt,
			&storagePath,
			&uploadCompleted,
		)
		if err != nil {
			return nil, err
		}
		asset.CreatedAt = time.UnixMilli(createdAt)
		if storagePath.Valid {
			asset.StoragePath = storagePath.String
		}
		if uploadCompleted.Valid {
			asset.UploadCompleted = uploadCompleted.Bool
		} else {
			asset.UploadCompleted = true
		}
		assets = append(assets, &asset)
	}
	return assets, rows.Err()
}

// DownloadAsset streams an asset file to the response writer.
// Accepts either a logical asset ID or a SHA256 hash.
func (s *AssetStore) DownloadAsset(w http.ResponseWriter, assetIDOrSHA256 string) error {
	record, err := s.GetAsset(assetIDOrSHA256)
	if err != nil {
		// If not found by asset ID, try looking up by SHA256
		if errors.Is(err, sql.ErrNoRows) {
			record, err = s.GetAssetBySHA256(assetIDOrSHA256)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					http.NotFound(w, nil)
					return nil
				}
				return err
			}
		} else {
			return err
		}
	}

	if !record.UploadCompleted {
		http.Error(w, "Asset upload not completed", http.StatusPreconditionFailed)
		return nil
	}

	file, err := os.Open(record.StoragePath)
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, nil)
			return nil
		}
		return err
	}
	defer file.Close()

	// Set headers
	w.Header().Set("Content-Type", record.ContentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", record.SizeBytes))
	w.Header().Set("X-Asset-SHA256", record.SHA256)
	w.Header().Set("X-Asset-ID", record.AssetID)

	_, err = io.Copy(w, file)
	return err
}

// VerifyAsset verifies an asset's integrity.
func (s *AssetStore) VerifyAsset(assetID string) error {
	record, err := s.GetAsset(assetID)
	if err != nil {
		return err
	}

	if !record.UploadCompleted {
		return errors.New("asset upload not completed")
	}

	file, err := os.Open(record.StoragePath)
	if err != nil {
		return err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return err
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actual, record.SHA256) {
		return fmt.Errorf("asset corruption detected: expected %s, got %s", record.SHA256, actual)
	}

	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() != record.SizeBytes {
		return fmt.Errorf("asset size mismatch: expected %d, got %d", record.SizeBytes, info.Size())
	}

	return nil
}

// VerifyAssetOwnership verifies that an asset belongs to the specified task and lease.
func (s *AssetStore) VerifyAssetOwnership(assetID, taskID, leaseID string) error {
	record, err := s.GetAsset(assetID)
	if err != nil {
		return err
	}

	if !record.UploadCompleted {
		return errors.New("asset upload not completed")
	}

	if record.TaskID != taskID {
		return fmt.Errorf("asset belongs to task %s, not %s", record.TaskID, taskID)
	}

	if record.LeaseID != leaseID {
		return fmt.Errorf("asset belongs to lease %s, not %s", record.LeaseID, leaseID)
	}

	return nil
}

// PersistTaskOutputArtifact persists an output artifact reference for a completed task.
func (s *AssetStore) PersistTaskOutputArtifact(taskID, jobID string, artifactRef *v1.OutputArtifactReference) error {
	if artifactRef == nil {
		return nil
	}
	// Verify the asset exists and belongs to this task (lease verification done by caller)
	record, err := s.GetAsset(artifactRef.AssetId)
	if err != nil {
		return err
	}
	if !record.UploadCompleted {
		return errors.New("asset upload not completed")
	}
	if record.TaskID != "" && record.TaskID != taskID {
		return fmt.Errorf("asset belongs to task %s, not %s", record.TaskID, taskID)
	}

	// Insert into task_artifacts table
	query := `
		INSERT INTO task_artifacts (artifact_id, task_id, job_id, name, sha256, size_bytes, content_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = s.db.Exec(query,
		artifactRef.AssetId,
		taskID,
		jobID,
		artifactRef.Name,
		artifactRef.Sha256,
		artifactRef.SizeBytes,
		artifactRef.ContentType,
		time.Now().UnixMilli(),
	)
	return err
}
func (s *AssetStore) CleanupOrphanedAssets(maxAge time.Duration) (int, error) {
	cutoff := time.Now().Add(-maxAge)
	query := `
		SELECT asset_id, storage_path FROM assets
		WHERE upload_completed = 0 AND created_at < ?
	`
	rows, err := s.db.Query(query, cutoff.UnixMilli())
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var toDelete []string
	for rows.Next() {
		var assetID, storagePath string
		if err := rows.Scan(&assetID, &storagePath); err != nil {
			return 0, err
		}
		toDelete = append(toDelete, assetID)
		// Try to remove file
		os.Remove(storagePath)
	}

	if len(toDelete) > 0 {
		placeholders := strings.Repeat("?,", len(toDelete))
		placeholders = placeholders[:len(placeholders)-1]
		deleteQuery := fmt.Sprintf("DELETE FROM assets WHERE asset_id IN (%s)", placeholders)
		args := make([]any, len(toDelete))
		for i, id := range toDelete {
			args[i] = id
		}
		_, err = s.db.Exec(deleteQuery, args...)
		if err != nil {
			return 0, err
		}
	}

	return len(toDelete), nil
}

// persistBlob saves a blob record to the database.
func (s *AssetStore) persistBlob(sha256 string, size int64, storagePath string, exists bool) error {
	if exists {
		// Increment ref count
		query := `UPDATE blobs SET ref_count = ref_count + 1 WHERE sha256 = ?`
		_, err := s.db.Exec(query, sha256)
		return err
	}
	// Insert new blob
	query := `
		INSERT INTO blobs (sha256, size_bytes, storage_path, created_at, ref_count)
		VALUES (?, ?, ?, ?, 1)
	`
	_, err := s.db.Exec(query, sha256, size, storagePath, time.Now().UnixMilli())
	return err
}

// persistAsset saves an asset record to the database.
// Uses UPSERT (INSERT OR REPLACE) to handle both new assets and updates to existing assets.
func (s *AssetStore) persistAsset(record *AssetRecord) error {
	query := `
		INSERT INTO assets (asset_id, sha256, size_bytes, content_type, original_name, job_id, task_id, lease_id, worker_id, storage_path, created_at, upload_completed)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(asset_id) DO UPDATE SET
			sha256 = excluded.sha256,
			size_bytes = excluded.size_bytes,
			content_type = excluded.content_type,
			original_name = excluded.original_name,
			job_id = excluded.job_id,
			task_id = excluded.task_id,
			lease_id = excluded.lease_id,
			worker_id = excluded.worker_id,
			storage_path = excluded.storage_path,
			created_at = excluded.created_at,
			upload_completed = excluded.upload_completed
	`
	_, err := s.db.Exec(query,
		record.AssetID,
		record.SHA256,
		record.SizeBytes,
		record.ContentType,
		record.OriginalName,
		record.JobID,
		record.TaskID,
		record.LeaseID,
		record.WorkerID,
		record.StoragePath,
		record.CreatedAt.UnixMilli(),
		boolToInt(record.UploadCompleted),
	)
	return err
}

// scanAsset scans an asset record from a row.
func (s *AssetStore) scanAsset(scanner interface{ Scan(...any) error }) (*AssetRecord, error) {
	var record AssetRecord
	var createdAt int64
	var uploadCompleted int
	err := scanner.Scan(
		&record.AssetID,
		&record.SHA256,
		&record.SizeBytes,
		&record.ContentType,
		&record.OriginalName,
		&record.JobID,
		&record.TaskID,
		&record.LeaseID,
		&record.WorkerID,
		&record.StoragePath,
		&createdAt,
		&uploadCompleted,
	)
	if err != nil {
		return nil, err
	}
	record.CreatedAt = time.UnixMilli(createdAt)
	record.UploadCompleted = uploadCompleted == 1
	return &record, nil
}

// copyFile copies a file from src to dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}
	return out.Close()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

