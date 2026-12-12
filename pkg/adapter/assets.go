package adapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// DefaultMaxAssetSize is the default maximum size of a downloadable asset.
const DefaultMaxAssetSize int64 = 512 << 20 // 512 MiB

var sha256Pattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ValidateSHA256 validates a lowercase hexadecimal SHA-256 digest.
func ValidateSHA256(digest string) error {
	if !sha256Pattern.MatchString(digest) {
		return ErrInvalidField("sha256", "must be a lowercase 64-character hex SHA-256 digest")
	}
	return nil
}

// ComputeSHA256 returns the lowercase hex SHA-256 digest of a file.
func ComputeSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyFileSHA256 verifies a file against an expected digest.
func VerifyFileSHA256(path, expected string) error {
	if err := ValidateSHA256(expected); err != nil {
		return err
	}
	actual, err := ComputeSHA256(path)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("asset sha256 mismatch: expected %s, got %s", expected, actual)
	}
	return nil
}

// AssetCache resolves and caches input dependencies by content address.
// Cached files are stored as <root>/<first two hex chars>/<sha256>.
type AssetCache struct {
	root     string
	baseDir  string
	client   *http.Client
	maxBytes int64
}

// AssetCacheOption configures an AssetCache.
type AssetCacheOption func(*AssetCache)

// WithAssetBaseDir sets the directory used to resolve relative dependency paths.
func WithAssetBaseDir(dir string) AssetCacheOption {
	return func(c *AssetCache) {
		c.baseDir = dir
	}
}

// WithAssetHTTPClient sets the HTTP client used to download remote assets.
func WithAssetHTTPClient(client *http.Client) AssetCacheOption {
	return func(c *AssetCache) {
		if client != nil {
			c.client = client
		}
	}
}

// WithMaxAssetSize sets the maximum accepted asset size in bytes.
func WithMaxAssetSize(size int64) AssetCacheOption {
	return func(c *AssetCache) {
		if size > 0 {
			c.maxBytes = size
		}
	}
}

// NewAssetCache creates a content-addressed asset cache rooted at root.
func NewAssetCache(root string, opts ...AssetCacheOption) (*AssetCache, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("asset cache root is required")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve asset cache root: %w", err)
	}
	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create asset cache root: %w", err)
	}
	c := &AssetCache{
		root:     absRoot,
		baseDir:  absRoot,
		maxBytes: DefaultMaxAssetSize,
		client: &http.Client{
			Timeout: 60 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("too many redirects")
				}
				return nil
			},
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.baseDir != "" {
		if absBase, err := filepath.Abs(c.baseDir); err == nil {
			c.baseDir = absBase
		}
	}
	return c, nil
}

// Root returns the absolute cache root.
func (c *AssetCache) Root() string {
	return c.root
}

// CachedPath returns the content-addressed path for a digest.
func (c *AssetCache) CachedPath(digest string) (string, error) {
	if err := ValidateSHA256(digest); err != nil {
		return "", err
	}
	return filepath.Join(c.root, digest[:2], digest), nil
}

// Resolve verifies a dependency and returns its path inside the cache. Local
// paths are resolved relative to the configured base directory; path traversal
// outside that directory is rejected.
func (c *AssetCache) Resolve(ctx context.Context, dep InputDependency) (string, error) {
	if err := dep.Validate(); err != nil {
		return "", err
	}

	// Validate the source location before consulting the cache. A cached file
	// must never make an unsafe path or unsupported URL acceptable.
	var localPath string
	if dep.Path != "" {
		var err error
		localPath, err = safeJoin(c.baseDir, dep.Path)
		if err != nil {
			return "", err
		}
	}
	if dep.URL != "" {
		parsed, err := url.Parse(dep.URL)
		if err != nil {
			return "", fmt.Errorf("invalid asset URL: %w", err)
		}
		switch parsed.Scheme {
		case "http", "https", "file":
		default:
			return "", fmt.Errorf("unsupported asset URL scheme %q", parsed.Scheme)
		}
	}

	target, err := c.CachedPath(dep.SHA256)
	if err != nil {
		return "", err
	}

	if _, statErr := os.Stat(target); statErr == nil {
		if dep.SizeBytes > 0 {
			info, err := os.Stat(target)
			if err != nil {
				return "", err
			}
			if info.Size() != dep.SizeBytes {
				return "", fmt.Errorf("asset size mismatch: expected %d bytes, got %d", dep.SizeBytes, info.Size())
			}
		}
		if err := VerifyFileSHA256(target, dep.SHA256); err != nil {
			return "", fmt.Errorf("cached asset is corrupt: %w", err)
		}
		return target, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", statErr
	}

	var source string
	switch {
	case dep.URL != "":
		var cleanup bool
		source, cleanup, err = c.download(ctx, dep.URL)
		if err != nil {
			return "", err
		}
		if cleanup {
			defer os.Remove(source)
		}
	case dep.Path != "":
		source = localPath
	default:
		return "", ErrInvalidField("input_dependency", "url or path is required")
	}

	if dep.SizeBytes > 0 {
		info, err := os.Stat(source)
		if err != nil {
			return "", err
		}
		if info.Size() != dep.SizeBytes {
			return "", fmt.Errorf("asset size mismatch: expected %d bytes, got %d", dep.SizeBytes, info.Size())
		}
	}
	if err := VerifyFileSHA256(source, dep.SHA256); err != nil {
		return "", err
	}

	if err := c.store(source, target); err != nil {
		return "", err
	}
	return target, nil
}

// download fetches an http(s) or file URL. It returns the source path and
// whether the caller owns (and must remove) that path.
func (c *AssetCache) download(ctx context.Context, rawURL string) (string, bool, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", false, fmt.Errorf("invalid asset URL: %w", err)
	}

	switch parsed.Scheme {
	case "file":
		path := parsed.Path
		if parsed.Host != "" && parsed.Host != "localhost" {
			return "", false, fmt.Errorf("file URL host %q is not supported", parsed.Host)
		}
		if path == "" {
			return "", false, errors.New("file URL has no path")
		}
		return path, false, nil
	case "http", "https":
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return "", false, err
		}
		resp, err := c.client.Do(req)
		if err != nil {
			return "", false, fmt.Errorf("download asset: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", false, fmt.Errorf("download asset: unexpected status %s", resp.Status)
		}

		tmp, err := os.CreateTemp(c.root, ".download-*")
		if err != nil {
			return "", false, err
		}
		tmpPath := tmp.Name()
		success := false
		defer func() {
			tmp.Close()
			if !success {
				os.Remove(tmpPath)
			}
		}()

		limited := io.LimitReader(resp.Body, c.maxBytes+1)
		n, err := io.Copy(tmp, limited)
		if err != nil {
			return "", false, fmt.Errorf("download asset: %w", err)
		}
		if n > c.maxBytes {
			return "", false, fmt.Errorf("asset exceeds maximum size of %d bytes", c.maxBytes)
		}
		if err := tmp.Close(); err != nil {
			return "", false, err
		}
		success = true
		return tmpPath, true, nil
	default:
		return "", false, fmt.Errorf("unsupported asset URL scheme %q", parsed.Scheme)
	}
}

// store copies source into the content-addressed cache location.
func (c *AssetCache) store(source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(target); err == nil {
		return nil
	}

	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(target), ".store-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	success := false
	defer func() {
		tmp.Close()
		if !success {
			os.Remove(tmpPath)
		}
	}()

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), in); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	expected := filepath.Base(target)
	if actual := hex.EncodeToString(h.Sum(nil)); actual != expected {
		return fmt.Errorf("asset content changed while importing: expected %s, got %s", expected, actual)
	}
	if err := os.Rename(tmpPath, target); err != nil {
		if _, statErr := os.Stat(target); statErr == nil {
			os.Remove(tmpPath)
			success = true
			return nil
		}
		return err
	}
	success = true
	return nil
}

// safeJoin joins rel to base and rejects absolute paths and traversal outside base.
func safeJoin(base, rel string) (string, error) {
	if base == "" {
		return "", errors.New("asset base directory is not configured")
	}
	if strings.ContainsRune(rel, '\x00') {
		return "", errors.New("asset path contains a NUL byte")
	}
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" {
		return "", fmt.Errorf("asset path must be relative: %s", rel)
	}
	clean := filepath.Clean(rel)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("asset path escapes the base directory: %s", rel)
	}
	joined := filepath.Join(base, clean)
	back, err := filepath.Rel(base, joined)
	if err != nil {
		return "", err
	}
	if back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("asset path escapes the base directory: %s", rel)
	}
	return joined, nil
}
