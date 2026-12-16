package worker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nexus/api/nexus/v1"
	"github.com/nexus/pkg/adapter"
	"github.com/rs/zerolog/log"
)

// WorkerAssetManager handles asset download/upload for the worker.
type WorkerAssetManager struct {
	coordinatorAddr string
	authToken       string
	tlsConfig       *TLSConfig
	cache           *adapter.AssetCache
	httpClient      *http.Client
}

// TLSConfig holds TLS configuration for asset transfers.
type TLSConfig struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

// NewWorkerAssetManager creates a new asset manager for the worker.
func NewWorkerAssetManager(coordinatorAddr, authToken string, tlsConfig *TLSConfig, cache *adapter.AssetCache) *WorkerAssetManager {
	client := &http.Client{
		Timeout: 30 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}

	// TODO: Configure TLS if needed
	_ = tlsConfig

	return &WorkerAssetManager{
		coordinatorAddr: coordinatorAddr,
		authToken:       authToken,
		cache:           cache,
		httpClient:      client,
	}
}

// DownloadInputAssets downloads all input assets for a task.
// Returns a map of artifact name -> local file path.
func (m *WorkerAssetManager) DownloadInputAssets(ctx context.Context, taskID, jobID string, inputArtifacts []*v1.InputArtifact) (map[string]string, error) {
	return m.downloadInputAssetsProto(ctx, taskID, jobID, inputArtifacts)
}

// downloadInputAssetsProto downloads all input assets for a task using protobuf types.
func (m *WorkerAssetManager) downloadInputAssetsProto(ctx context.Context, taskID, jobID string, inputArtifacts []*v1.InputArtifact) (map[string]string, error) {
	result := make(map[string]string)

	for _, artifact := range inputArtifacts {
		if artifact == nil {
			continue
		}

		name := artifact.Name
		if name == "" {
			name = artifact.Sha256[:16]
		}

		log.Debug().
			Str("task_id", taskID).
			Str("artifact", name).
			Str("sha256", artifact.Sha256).
			Msg("Resolving input artifact")

		// Check cache first
		if m.cache != nil && artifact.Sha256 != "" {
			cachedPath, err := m.cache.CachedPath(artifact.Sha256)
			if err == nil {
				if _, statErr := os.Stat(cachedPath); statErr == nil {
					// Verify checksum
					if err := m.verifyFileSHA256(cachedPath, artifact.Sha256); err == nil {
						log.Debug().Str("task_id", taskID).Str("artifact", name).Msg("Using cached artifact")
						result[name] = cachedPath
						continue
					}
					log.Warn().Str("task_id", taskID).Str("artifact", name).Msg("Cached artifact corrupted, re-downloading")
				}
			}
		}

		// Download from coordinator
		localPath, err := m.downloadAsset(ctx, taskID, jobID, artifact)
		if err != nil {
			if artifact.Required {
				return nil, fmt.Errorf("required artifact %s: %w", name, err)
			}
			log.Warn().
				Str("task_id", taskID).
				Str("artifact", name).
				Err(err).
				Msg("Optional artifact download failed, continuing")
			continue
		}

		result[name] = localPath
	}

	return result, nil
}

// downloadAsset downloads a single asset from the coordinator.
func (m *WorkerAssetManager) downloadAsset(ctx context.Context, taskID, jobID string, artifact *v1.InputArtifact) (string, error) {
	// Build download URL
	url := fmt.Sprintf("%s/api/assets/download/%s", strings.TrimSuffix(m.coordinatorAddr, "/"), artifact.Sha256)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create download request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+m.authToken)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download asset: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("asset not found: %s", artifact.Sha256)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return "", fmt.Errorf("unauthorized to download asset")
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("download failed with status: %s", resp.Status)
	}

	// Verify response checksum
	expectedSHA256 := resp.Header.Get("X-Asset-SHA256")
	if expectedSHA256 != "" && !strings.EqualFold(expectedSHA256, artifact.Sha256) {
		return "", fmt.Errorf("server returned mismatched checksum")
	}

	// Save to cache if available, otherwise temp file
	var localPath string
	if m.cache != nil && artifact.Sha256 != "" {
		cachedPath, err := m.cache.CachedPath(artifact.Sha256)
		if err == nil {
			localPath = cachedPath
			if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
				return "", fmt.Errorf("create cache dir: %w", err)
			}
		}
	}

	if localPath == "" {
		// Use temp file
		tmp, err := os.CreateTemp("", "asset-*")
		if err != nil {
			return "", fmt.Errorf("create temp file: %w", err)
		}
		localPath = tmp.Name()
		tmp.Close()
	}

	// Write file
	outFile, err := os.Create(localPath)
	if err != nil {
		return "", fmt.Errorf("create local file: %w", err)
	}
	defer outFile.Close()

	hasher := sha256.New()
	multiWriter := io.MultiWriter(outFile, hasher)
	_, err = io.Copy(multiWriter, resp.Body)
	if err != nil {
		os.Remove(localPath)
		return "", fmt.Errorf("write asset file: %w", err)
	}

	// Verify checksum
	actualSHA256 := hex.EncodeToString(hasher.Sum(nil))
	if artifact.Sha256 != "" && !strings.EqualFold(actualSHA256, artifact.Sha256) {
		os.Remove(localPath)
		return "", fmt.Errorf("checksum mismatch: expected %s, got %s", artifact.Sha256, actualSHA256)
	}

	// Verify size
	if artifact.SizeBytes > 0 {
		info, err := outFile.Stat()
		if err != nil {
			return "", fmt.Errorf("stat file: %w", err)
		}
		if info.Size() != artifact.SizeBytes {
			os.Remove(localPath)
			return "", fmt.Errorf("size mismatch: expected %d, got %d", artifact.SizeBytes, info.Size())
		}
	}

	// If using cache, the file is already in the right place
	// Otherwise, move to cache
	if m.cache != nil && artifact.Sha256 != "" && !strings.HasPrefix(localPath, m.cache.Root()) {
		cachedPath, err := m.cache.CachedPath(artifact.Sha256)
		if err == nil {
			if err := os.MkdirAll(filepath.Dir(cachedPath), 0o755); err == nil {
				if err := os.Rename(localPath, cachedPath); err == nil {
					localPath = cachedPath
				}
			}
		}
	}

	return localPath, nil
}

// UploadOutputArtifacts uploads all output artifacts from task execution.
// Returns a slice of OutputArtifactReference for the SubmitResultRequest.
func (m *WorkerAssetManager) UploadOutputArtifacts(ctx context.Context, taskID, leaseID string, outputArtifacts map[string]string) ([]*v1.OutputArtifactReference, error) {
	var references []*v1.OutputArtifactReference

	for name, localPath := range outputArtifacts {
		if localPath == "" {
			continue
		}

		log.Debug().
			Str("task_id", taskID).
			Str("artifact", name).
			Str("path", localPath).
			Msg("Uploading output artifact")

		ref, err := m.uploadAsset(ctx, taskID, leaseID, name, localPath)
		if err != nil {
			return nil, fmt.Errorf("upload artifact %s: %w", name, err)
		}

		references = append(references, ref)
	}

	return references, nil
}

// uploadAsset uploads a single output artifact to the coordinator.
func (m *WorkerAssetManager) uploadAsset(ctx context.Context, taskID, leaseID, name, localPath string) (*v1.OutputArtifactReference, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return nil, fmt.Errorf("open output file: %w", err)
	}
	defer file.Close()

	// Calculate SHA256
	hasher := sha256.New()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", err)
	}
	size := info.Size()

	if _, err := io.Copy(hasher, file); err != nil {
		return nil, fmt.Errorf("hash file: %w", err)
	}
	sha256Sum := hex.EncodeToString(hasher.Sum(nil))

	// Reset file position
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek file: %w", err)
	}

	// Determine content type
	contentType := "application/octet-stream"
	ext := strings.ToLower(filepath.Ext(localPath))
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".mp4":
		contentType = "video/mp4"
	case ".mkv":
		contentType = "video/x-matroska"
	case ".mp3":
		contentType = "audio/mpeg"
	case ".wav":
		contentType = "audio/wav"
	case ".json":
		contentType = "application/json"
	case ".txt", ".log":
		contentType = "text/plain"
	}

	// Upload via multipart form
	url := fmt.Sprintf("%s/api/assets", strings.TrimSuffix(m.coordinatorAddr, "/"))

	// Create multipart request
	// For simplicity, we'll use a simple POST with the file as body
	// In production, use multipart/form-data
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, file)
	if err != nil {
		return nil, fmt.Errorf("create upload request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+m.authToken)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Task-ID", taskID)
	req.Header.Set("X-Lease-ID", leaseID)
	req.Header.Set("X-Artifact-Name", name)
	req.Header.Set("X-Artifact-SHA256", sha256Sum)
	req.Header.Set("X-Artifact-Size", fmt.Sprintf("%d", size))

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload asset: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upload failed with status: %s", resp.Status)
	}

	// Parse response for asset_id
	// For now, use SHA256 as asset_id
	assetID := sha256Sum

	return &v1.OutputArtifactReference{
		AssetId:          assetID,
		Name:             name,
		Sha256:           sha256Sum,
		SizeBytes:        size,
		ContentType:      contentType,
		StorageReference: fmt.Sprintf("asset://%s", assetID),
	}, nil
}

// verifyFileSHA256 verifies a file's SHA256 checksum.
func (m *WorkerAssetManager) verifyFileSHA256(path, expected string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return err
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expected, actual)
	}
	return nil
}